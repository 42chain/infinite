package networks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/gogoproto/proto"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
)

// The conformance tests check the live-network profiles against snapshots of the
// networks' on-chain state (networks/testdata/<network>, captured with
// `infinited q ... -o json` at the height recorded in _source.json).
//
// A failure means the profile no longer describes the live network. Either the
// network changed (governance) and the snapshot and profile must be refreshed
// together, or the profile was changed by mistake.

// knownDeviations lists on-chain values the profiles intentionally do not copy.
// Keys are "<network>/<file>:<json path>".
var knownDeviations = map[string]string{
	// testnet stores extended_denom "drop" instead of "tdrop". Cosmos EVM ignores
	// extended_denom_options when the EVM denom has 18 decimals, so the value has no
	// effect; the profile keeps it coherent with the testnet denom.
	"testnet/evm.json:params.extended_denom_options.extended_denom": "tdrop",
}

func TestLiveProfilesMatchOnChainSnapshots(t *testing.T) {
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())

	for _, p := range []Profile{Mainnet, Testnet} {
		t.Run(p.Name, func(t *testing.T) {
			dir := filepath.Join("testdata", p.Name)

			var source struct {
				ChainID string `json:"chain_id"`
			}
			readJSON(t, filepath.Join(dir, "_source.json"), &source)
			require.Equal(t, p.ChainID, source.ChainID, "snapshot belongs to another chain")

			g := p.Genesis
			params := map[string]proto.Message{
				"auth.json":         &g.Auth,
				"bank.json":         &g.Bank,
				"staking.json":      &g.Staking,
				"mint.json":         &g.Mint,
				"distribution.json": &g.Distribution,
				"slashing.json":     &g.Slashing,
				"gov.json":          &g.Gov,
				"feemarket.json":    &g.FeeMarket,
				"evm.json":          &g.EVM,
				"erc20.json":        &g.ERC20,
			}
			for file, want := range params {
				t.Run(file, func(t *testing.T) {
					var snapshot map[string]any
					readJSON(t, filepath.Join(dir, file), &snapshot)
					compareJSON(t, p.Name+"/"+file+":params", snapshot["params"], protoJSON(t, cdc, want))
				})
			}

			t.Run("mint_inflation.json", func(t *testing.T) {
				var snapshot struct {
					Inflation string `json:"inflation"`
				}
				readJSON(t, filepath.Join(dir, "mint_inflation.json"), &snapshot)
				require.Equal(t, snapshot.Inflation, g.MintInflation.String())
			})

			t.Run("bank_denoms_metadata.json", func(t *testing.T) {
				var snapshot struct {
					Metadatas []map[string]any `json:"metadatas"`
				}
				readJSON(t, filepath.Join(dir, "bank_denoms_metadata.json"), &snapshot)
				var onChain any
				for _, m := range snapshot.Metadatas {
					if m["base"] == p.Denom() {
						onChain = m
					}
				}
				require.NotNil(t, onChain, "no on-chain metadata for %s", p.Denom())
				compareJSON(t, p.Name+"/bank_denoms_metadata.json", onChain, protoJSON(t, cdc, &p.Coin))
			})

			t.Run("consensus.json", func(t *testing.T) {
				var snapshot struct {
					Params struct {
						Block struct {
							MaxBytes string `json:"max_bytes"`
							MaxGas   string `json:"max_gas"`
						} `json:"block"`
						Evidence struct {
							MaxAgeNumBlocks string `json:"max_age_num_blocks"`
							MaxAgeDuration  string `json:"max_age_duration"`
							MaxBytes        string `json:"max_bytes"`
						} `json:"evidence"`
						Validator struct {
							PubKeyTypes []string `json:"pub_key_types"`
						} `json:"validator"`
					} `json:"params"`
				}
				readJSON(t, filepath.Join(dir, "consensus.json"), &snapshot)
				c := g.Consensus
				s := snapshot.Params
				require.Equal(t, s.Block.MaxBytes, strconv.FormatInt(c.Block.MaxBytes, 10))
				require.Equal(t, s.Block.MaxGas, strconv.FormatInt(c.Block.MaxGas, 10))
				require.Equal(t, s.Evidence.MaxAgeNumBlocks, strconv.FormatInt(c.Evidence.MaxAgeNumBlocks, 10))
				require.Equal(t, s.Evidence.MaxAgeDuration, c.Evidence.MaxAgeDuration.String())
				require.Equal(t, s.Evidence.MaxBytes, strconv.FormatInt(c.Evidence.MaxBytes, 10))
				require.Equal(t, s.Validator.PubKeyTypes, c.Validator.PubKeyTypes)
			})

			t.Run("erc20_token_pairs.json", func(t *testing.T) {
				var snapshot struct {
					TokenPairs []struct {
						Erc20Address  string `json:"erc20_address"`
						Denom         string `json:"denom"`
						Enabled       bool   `json:"enabled"`
						ContractOwner string `json:"contract_owner"`
					} `json:"token_pairs"`
				}
				readJSON(t, filepath.Join(dir, "erc20_token_pairs.json"), &snapshot)
				found := false
				for _, tp := range snapshot.TokenPairs {
					if tp.Erc20Address == NativeTokenERC20Address {
						found = true
						require.Equal(t, p.Denom(), tp.Denom)
						require.True(t, tp.Enabled)
						require.Equal(t, "OWNER_MODULE", tp.ContractOwner)
					}
				}
				require.Equal(t, found, g.ERC20NativeTokenPair, "native token pair presence differs from chain")
			})

			t.Run("preinstalls", func(t *testing.T) {
				var snapshot struct {
					Proposals []struct {
						Status   string `json:"status"`
						Messages []struct {
							Value struct {
								Preinstalls []struct {
									Name    string `json:"name"`
									Address string `json:"address"`
									Code    string `json:"code"`
								} `json:"preinstalls"`
							} `json:"value"`
						} `json:"messages"`
					} `json:"proposals"`
				}
				readJSON(t, filepath.Join(dir, "gov_proposals.json"), &snapshot)
				// hex is compared without 0x prefix and case: upstream writes some codes
				// with common.Bytes2Hex (no prefix), the chain returns them prefixed.
				hex := func(s string) string { return strings.TrimPrefix(strings.ToLower(s), "0x") }
				type entry struct{ name, address, code string }
				var onChain []entry
				for _, prop := range snapshot.Proposals {
					if prop.Status != "PROPOSAL_STATUS_PASSED" {
						continue
					}
					for _, m := range prop.Messages {
						for _, pi := range m.Value.Preinstalls {
							onChain = append(onChain, entry{pi.Name, hex(pi.Address), hex(pi.Code)})
						}
					}
				}
				require.Len(t, g.Preinstalls, len(onChain))
				for i, pi := range g.Preinstalls {
					want := onChain[i]
					require.Equal(t, want.name, pi.Name, "preinstall %d", i)
					require.Equal(t, want.address, hex(pi.Address), "preinstall %s address", pi.Name)
					require.True(t, want.code == hex(pi.Code), "preinstall %s code differs from chain (len %d on chain, %d here)", pi.Name, len(want.code), len(hex(pi.Code)))
				}
			})
		})
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	bz, err := os.ReadFile(path)
	require.NoError(t, err)
	dec := json.NewDecoder(strings.NewReader(string(bz)))
	dec.UseNumber()
	require.NoError(t, dec.Decode(v), path)
}

func protoJSON(t *testing.T, cdc codec.JSONCodec, msg proto.Message) any {
	t.Helper()
	bz, err := cdc.MarshalJSON(msg)
	require.NoError(t, err)
	var v any
	dec := json.NewDecoder(strings.NewReader(string(bz)))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&v))
	return v
}

// compareJSON compares the snapshot with the profile after normalizing the
// formatting differences between the CLI output and proto JSON: numbers vs numeric
// strings, Go vs proto duration strings, and omitted zero values.
func compareJSON(t *testing.T, path string, snapshot, ours any) {
	t.Helper()
	want := normalize(path, applyDeviations(path, snapshot))
	got := normalize(path, ours)
	require.Equal(t, want, got, "%s differs from the on-chain snapshot", path)
}

func applyDeviations(prefix string, v any) any {
	for key, value := range knownDeviations {
		if !strings.HasPrefix(key, strings.SplitN(prefix, ":", 2)[0]+":") {
			continue
		}
		path := strings.SplitN(key, ":", 2)[1]
		basePath := ""
		if parts := strings.SplitN(prefix, ":", 2); len(parts) == 2 {
			basePath = parts[1]
		}
		if !strings.HasPrefix(path, basePath+".") {
			continue
		}
		setPath(v, strings.Split(strings.TrimPrefix(path, basePath+"."), "."), value)
	}
	return v
}

func setPath(v any, path []string, value any) {
	m, ok := v.(map[string]any)
	if !ok || len(path) == 0 {
		return
	}
	if len(path) == 1 {
		m[path[0]] = value
		return
	}
	setPath(m[path[0]], path[1:], value)
}

func normalize(path string, v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			n := normalize(path+"."+k, val)
			if !isZero(n) {
				out[k] = n
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalize(fmt.Sprintf("%s[%d]", path, i), val)
		}
		return out
	case json.Number:
		return x.String()
	case string:
		if d, err := time.ParseDuration(x); err == nil && strings.ContainsAny(x, "hms") {
			return d.String()
		}
		return x
	default:
		return x
	}
}

func isZero(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == "" || x == "0"
	case bool:
		return !x
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}
