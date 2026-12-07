// Package networkupgrade tests a network upgrade end to end with real binaries:
// a multi-validator chain runs the binary the network runs today, governance
// approves the upgrade, the chain halts at the upgrade height, the nodes restart
// with the new binary, and the chain keeps producing blocks and processing
// Cosmos and EVM transactions.
//
// It complements evmd/upgrades/upgradetest, which applies the upgrade to real network
// state but without consensus or processes.
package networkupgrade

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/creachadair/tomledit"
	"github.com/creachadair/tomledit/parser"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	systest "github.com/cosmos/cosmos-sdk/tools/systemtests"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/address"
	"github.com/cosmos/cosmos-sdk/types/bech32"
)

// Environment, set by scripts/upgradetest/test-upgrade-system.sh. The test is
// skipped when they are not set, so it does not run with the upstream suite.
const (
	// EnvFromBinary is the path of the binary the network runs before the upgrade.
	EnvFromBinary = "UPGRADE_FROM_BINARY"
	// EnvUpgrade is the network upgrade plan name.
	EnvUpgrade = "UPGRADE_NAME"
	// EnvEVMChainID is the EVM chain ID of the chain under test.
	EnvEVMChainID = "UPGRADE_EVM_CHAIN_ID"
)

const (
	upgradeHeight = 25
	votingPeriod  = 15 * time.Second
	fees          = "1000000000000000000" // in the EVM denom, more than enough
)

// Run executes the end-to-end upgrade test.
func Run(t *testing.T) {
	fromBinary, upgrade, evmChainIDStr := os.Getenv(EnvFromBinary), os.Getenv(EnvUpgrade), os.Getenv(EnvEVMChainID)
	if fromBinary == "" || upgrade == "" || evmChainIDStr == "" {
		t.Skipf("%s, %s and %s must be set", EnvFromBinary, EnvUpgrade, EnvEVMChainID)
	}
	evmChainID, err := strconv.ParseUint(evmChainIDStr, 10, 64)
	require.NoError(t, err)

	sut := systest.Sut
	sut.StopChain()
	newBinary := sut.ExecBinary()
	newInitializer := sut.TestnetInitializer()

	// The chain as it runs today, created by the previous binary.
	sut.SetExecBinary(fromBinary)
	sut.SetTestnetInitializer(systest.InitializerWithBinary(fromBinary, sut))
	sut.SetupChain("--node-daemon-home=" + filepath.Base(newBinary))
	sut.ModifyGenesisJSON(t,
		systest.SetGovVotingPeriod(t, votingPeriod),
		systest.SetGovExpeditedVotingPeriod(t, votingPeriod/2),
	)
	genesis := sut.ReadGenesisJSON(t)
	chainID := gjson.Get(genesis, "chain_id").String()
	evmDenom := gjson.Get(genesis, "app_state.evm.params.evm_denom").String()
	minDeposit := gjson.Get(genesis, "app_state.gov.params.min_deposit.0")
	require.NotEmpty(t, evmDenom)
	nodeArgs := []string{
		"--chain-id=" + chainID,
		"--evm.evm-chain-id=" + evmChainIDStr,
		"--minimum-gas-prices=0" + evmDenom,
	}
	setAppMempool(t, sut)
	sut.StartChain(t, append(nodeArgs, fmt.Sprintf("--halt-height=%d", upgradeHeight+1))...)

	// Governance approves the upgrade.
	cli := systest.NewCLIWrapper(t, sut, systest.Verbose)
	feeArg := "--fees=" + fees + evmDenom
	govAddr := sdk.AccAddress(address.Module("gov")).String()
	proposal := fmt.Sprintf(`{
 "messages": [{
  "@type": "/cosmos.upgrade.v1beta1.MsgSoftwareUpgrade",
  "authority": %q,
  "plan": {"name": %q, "height": "%d"}
 }],
 "metadata": "upgrade test",
 "deposit": "%s%s",
 "title": "%s",
 "summary": "end-to-end upgrade test"
}`, govAddr, upgrade, upgradeHeight, minDeposit.Get("amount").String(), minDeposit.Get("denom").String(), upgrade)
	rsp := cli.SubmitGovProposal(proposal, feeArg, "--from=node0")
	systest.RequireTxSuccess(t, rsp)
	raw := cli.CustomQuery("q", "gov", "proposals", "--depositor", cli.GetKeyAddr("node0"))
	ids := gjson.Get(raw, "proposals.#.id").Array()
	require.NotEmpty(t, ids, raw)
	proposalID := ids[len(ids)-1].String()
	for i := range sut.NodesCount() {
		rsp := cli.Run("tx", "gov", "vote", proposalID, "yes", feeArg, "--from", cli.GetKeyAddr(fmt.Sprintf("node%d", i)))
		systest.RequireTxSuccess(t, rsp)
	}

	sut.AwaitBlockHeight(t, upgradeHeight-1, 90*time.Second)
	raw = cli.CustomQuery("q", "gov", "proposal", proposalID)
	require.Equal(t, "PROPOSAL_STATUS_PASSED", gjson.Get(raw, "proposal.status").String(), raw)

	// The previous binary halts at the upgrade height; nodes restart with the new one.
	t.Log("waiting for the chain to halt at the upgrade height")
	sut.AwaitUpgradeInfo(t)
	sut.StopChain()
	sut.SetExecBinary(newBinary)
	sut.SetTestnetInitializer(newInitializer)
	setAppMempool(t, sut)
	sut.StartChain(t, nodeArgs...)
	sut.AwaitNBlocks(t, 2)
	require.Greater(t, sut.CurrentHeight(), int64(upgradeHeight))

	cli = systest.NewCLIWrapper(t, sut, systest.Verbose)
	t.Run("upgrade applied at the approved height", func(t *testing.T) {
		raw := cli.CustomQuery("q", "upgrade", "applied", upgrade)
		require.Equal(t, int64(upgradeHeight), gjson.Get(raw, "height").Int(), raw)
	})

	t.Run("Cosmos transaction", func(t *testing.T) {
		from, to := cli.GetKeyAddr("node0"), cli.GetKeyAddr("node1")
		before := cli.QueryBalance(to, evmDenom)
		rsp := cli.Run("tx", "bank", "send", from, to, "1"+evmDenom, feeArg, "--from=node0")
		systest.RequireTxSuccess(t, rsp)
		require.Equal(t, before+1, cli.QueryBalance(to, evmDenom))
	})

	t.Run("EVM transaction", func(t *testing.T) {
		sendEVMTransfer(t, cli, evmChainID)
	})

	sut.AwaitNBlocks(t, 2)
}

// sendEVMTransfer sends 1 token (10^18 base units) from node0 to node1 through
// node0's JSON-RPC and checks chain ID, receipt and balances.
func sendEVMTransfer(t *testing.T, cli *systest.CLIWrapper, evmChainID uint64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client, err := ethclient.DialContext(ctx, jsonRPCURL(t))
	require.NoError(t, err)
	defer client.Close()

	chainID, err := client.ChainID(ctx)
	require.NoError(t, err)
	require.Equal(t, evmChainID, chainID.Uint64())

	keyHex := strings.TrimSpace(cli.RunCommandWithArgs("keys", "unsafe-export-eth-key", "node0"))
	key, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	require.NoError(t, err, "export node0 key: %s", keyHex)
	from := crypto.PubkeyToAddress(key.PublicKey)
	to := hexAddress(t, cli.GetKeyAddr("node1"))

	value := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	before, err := client.BalanceAt(ctx, to, nil)
	require.NoError(t, err)
	nonce, err := client.PendingNonceAt(ctx, from)
	require.NoError(t, err)
	gasPrice, err := client.SuggestGasPrice(ctx)
	require.NoError(t, err)

	tx, err := ethtypes.SignTx(
		ethtypes.NewTx(&ethtypes.LegacyTx{Nonce: nonce, To: &to, Value: value, Gas: 21000, GasPrice: new(big.Int).Mul(gasPrice, big.NewInt(2))}),
		ethtypes.NewEIP155Signer(chainID), key,
	)
	require.NoError(t, err)
	require.NoError(t, client.SendTransaction(ctx, tx))

	var receipt *ethtypes.Receipt
	for receipt == nil {
		receipt, _ = client.TransactionReceipt(ctx, tx.Hash())
		if receipt == nil {
			select {
			case <-ctx.Done():
				t.Fatalf("EVM transaction %s not mined", tx.Hash())
			case <-time.After(time.Second):
			}
		}
	}
	require.Equal(t, ethtypes.ReceiptStatusSuccessful, receipt.Status)

	after, err := client.BalanceAt(ctx, to, nil)
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Add(before, value), after)
}

// jsonRPCURL returns the JSON-RPC address of node0 from its app.toml.
func jsonRPCURL(t *testing.T) string {
	t.Helper()
	doc := readToml(t, filepath.Join(systest.Sut.NodeDir(0), "config", "app.toml"))
	entry := doc.First("json-rpc", "address")
	require.NotNil(t, entry, "json-rpc.address in app.toml")
	addr := strings.Trim(entry.Value.String(), `"`)
	addr = strings.Replace(addr, "0.0.0.0", "127.0.0.1", 1)
	return "http://" + addr
}

// hexAddress converts a Bech32 account address to its EVM address.
func hexAddress(t *testing.T, bech32Addr string) common.Address {
	t.Helper()
	_, bz, err := bech32.DecodeAndConvert(bech32Addr)
	require.NoError(t, err)
	return common.BytesToAddress(bz)
}

// setAppMempool sets CometBFT's mempool type to "app", which the EVM mempool requires.
func setAppMempool(t *testing.T, sut *systest.SystemUnderTest) {
	t.Helper()
	for i := range sut.NodesCount() {
		path := filepath.Join(sut.NodeDir(i), "config", "config.toml")
		doc := readToml(t, path)
		entry := doc.First("mempool", "type")
		require.NotNil(t, entry, "mempool.type in %s", path)
		entry.Value = parser.MustValue(`"app"`)
		f, err := os.Create(path)
		require.NoError(t, err)
		require.NoError(t, tomledit.Format(f, doc))
		require.NoError(t, f.Close())
	}
}

func readToml(t *testing.T, path string) *tomledit.Document {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()
	doc, err := tomledit.Parse(f)
	require.NoError(t, err)
	return doc
}
