package networks

import (
	"time"

	cmttypes "github.com/cometbft/cometbft/types"

	erc20types "github.com/cosmos/evm/x/erc20/types"
	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	evmtypes "github.com/cosmos/evm/x/vm/types"

	sdkmath "cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	protocolpooltypes "github.com/cosmos/cosmos-sdk/x/protocolpool/types"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// Profile is everything a new Infinite Drive network needs at genesis, plus the
// chain IDs a node of that network must run with.
//
// Mainnet and testnet values mirror the live networks' current on-chain state
// (see networks/testdata and conformance_test.go). Values already changed on-chain
// by governance are reflected here, so a new network starts where the live one is.
type Profile struct {
	// Name is a short label: mainnet, testnet or devnet.
	Name string
	// ChainID is the Cosmos chain ID.
	ChainID string
	// EVMChainID is the EIP-155 chain ID.
	EVMChainID uint64
	// Coin is the bank metadata of the native token. Cosmos EVM derives the EVM
	// denom, display denom and decimals from it at genesis.
	Coin banktypes.Metadata
	// Genesis holds the module parameters and genesis entries of the network.
	Genesis GenesisParams
}

// Denom is the base denomination of the native token.
func (p Profile) Denom() string { return p.Coin.Base }

// GenesisParams are the genesis values a profile sets on top of the modules'
// defaults.
type GenesisParams struct {
	Auth          authtypes.Params
	Bank          banktypes.Params
	Staking       stakingtypes.Params
	Mint          minttypes.Params
	MintInflation sdkmath.LegacyDec
	Distribution  distrtypes.Params
	ProtocolPool  protocolpooltypes.Params
	Slashing      slashingtypes.Params
	Gov           govv1.Params
	FeeMarket     feemarkettypes.Params
	EVM           evmtypes.Params
	Preinstalls   []evmtypes.Preinstall
	ERC20         erc20types.Params
	// ERC20NativeTokenPair registers the native token as an ERC-20 at
	// NativeTokenERC20Address.
	ERC20NativeTokenPair bool
	Consensus            cmttypes.ConsensusParams
}

// NativeTokenERC20Address is the ERC-20 address of the native token pair.
const NativeTokenERC20Address = "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE"

// activeStaticPrecompiles mirrors the live networks. Besides upstream's
// evmtypes.AvailableStaticPrecompiles (0x400, 0x800-0x807) it lists 0x100, where
// go-ethereum's Osaka P256VERIFY precompile is always available since cosmos/evm
// v0.7.5, and the Ethereum precompiles 0x01-0x0a and 0x808-0x80c, which have no
// implementation in cosmos/evm v0.7: listing them only marks those addresses as
// precompiles (warm access). Kept to match on-chain state; candidates for a
// governance cleanup.
var activeStaticPrecompiles = []string{
	"0x0000000000000000000000000000000000000001",
	"0x0000000000000000000000000000000000000002",
	"0x0000000000000000000000000000000000000003",
	"0x0000000000000000000000000000000000000004",
	"0x0000000000000000000000000000000000000005",
	"0x0000000000000000000000000000000000000006",
	"0x0000000000000000000000000000000000000007",
	"0x0000000000000000000000000000000000000008",
	"0x0000000000000000000000000000000000000009",
	"0x000000000000000000000000000000000000000a",
	"0x0000000000000000000000000000000000000100",
	evmtypes.Bech32PrecompileAddress,
	evmtypes.StakingPrecompileAddress,
	evmtypes.DistributionPrecompileAddress,
	evmtypes.ICS20PrecompileAddress,
	evmtypes.VestingPrecompileAddress,
	evmtypes.BankPrecompileAddress,
	evmtypes.GovPrecompileAddress,
	evmtypes.SlashingPrecompileAddress,
	evmtypes.ICS02PrecompileAddress,
	"0x0000000000000000000000000000000000000808",
	"0x0000000000000000000000000000000000000809",
	"0x000000000000000000000000000000000000080a",
	"0x000000000000000000000000000000000000080b",
	"0x000000000000000000000000000000000000080c",
}

func dec(s string) sdkmath.LegacyDec { return sdkmath.LegacyMustNewDecFromStr(s) }

func dur(d time.Duration) *time.Duration { return &d }

// tokens returns n whole tokens in base units (18 decimals).
func tokens(n int64) sdkmath.Int {
	return sdkmath.NewInt(n).Mul(sdkmath.NewIntWithDecimal(1, 18))
}

// The native coin of each network, as the bank module describes it: base denom,
// its units (each with an exponent and optional aliases), display unit, name and
// symbol. Cosmos EVM uses the base denom and the exponent of the display unit
// (18 decimals). Several networks can share one coin.

// mainnetCoin is the native coin of mainnet, also used by devnet.
var mainnetCoin = banktypes.Metadata{
	Description: "Improbability Token (42) — Fuel for the Infinite Improbability Drive. Each cup is the tea that runs the drive. The drive runs on tea. Properly prepared.",
	DenomUnits: []*banktypes.DenomUnit{
		{Denom: "drop", Exponent: 0},
		{Denom: "Improbability", Exponent: 18, Aliases: []string{"improbability"}},
	},
	Base:    "drop",
	Display: "Improbability",
	Name:    "Improbability",
	Symbol:  "42",
}

// testnetCoin is the native coin of testnet.
var testnetCoin = banktypes.Metadata{
	Description: "TestImprobability Token — Project 42 Testnet: Sovereign, Perpetual, DAO-Governed",
	DenomUnits: []*banktypes.DenomUnit{
		{Denom: "tdrop", Exponent: 0},
		{Denom: "TestImprobability", Exponent: 18, Aliases: []string{"improbability"}},
	},
	Base:    "tdrop",
	Display: "TestImprobability",
	Name:    "TestImprobability",
	Symbol:  "TEST42",
}

// liveNetworkGenesis returns the parameters shared by the live networks, in the
// given denom. Values are mainnet's current on-chain state.
func liveNetworkGenesis(denom string) GenesisParams {
	return GenesisParams{
		Auth: authtypes.Params{
			MaxMemoCharacters:      256,
			TxSigLimit:             10,
			TxSizeCostPerByte:      10,
			SigVerifyCostED25519:   590,
			SigVerifyCostSecp256k1: 1000,
		},
		Bank: banktypes.Params{DefaultSendEnabled: true},
		Staking: stakingtypes.Params{
			UnbondingTime:     21 * 24 * time.Hour,
			MaxValidators:     100,
			MaxEntries:        7,
			HistoricalEntries: 10000,
			BondDenom:         denom,
			MinCommissionRate: dec("0"),
		},
		Mint: minttypes.Params{
			MintDenom:           denom,
			InflationRateChange: dec("0.002"),
			InflationMax:        dec("0.005"),
			InflationMin:        dec("0.001"),
			GoalBonded:          dec("0.67"),
			BlocksPerYear:       6311520,
			MaxSupply:           sdkmath.ZeroInt(),
		},
		MintInflation: dec("0.005"),
		Distribution: distrtypes.Params{
			CommunityTax:        dec("0.02"),
			BaseProposerReward:  dec("0.01"),
			BonusProposerReward: dec("0.04"),
			WithdrawAddrEnabled: true,
		},
		// The community pool lives in x/protocolpool; it streams and keeps the
		// native denom.
		ProtocolPool: protocolpooltypes.Params{
			EnabledDistributionDenoms: []string{denom},
			DistributionFrequency:     1,
		},
		Slashing: slashingtypes.Params{
			SignedBlocksWindow:      10000,
			MinSignedPerWindow:      dec("0.05"),
			DowntimeJailDuration:    10 * time.Minute,
			SlashFractionDoubleSign: dec("0.05"),
			SlashFractionDowntime:   dec("0.0001"),
		},
		Gov: govv1.Params{
			MinDeposit:             sdk.NewCoins(sdk.NewCoin(denom, tokens(1))),
			MaxDepositPeriod:       dur(48 * time.Hour),
			VotingPeriod:           dur(48 * time.Hour),
			Quorum:                 dec("0.334").String(),
			Threshold:              dec("0.5").String(),
			VetoThreshold:          dec("0.334").String(),
			MinInitialDepositRatio: dec("0").String(),
			ProposalCancelRatio:    dec("0.5").String(),
			ExpeditedVotingPeriod:  dur(24 * time.Hour),
			ExpeditedThreshold:     dec("0.667").String(),
			ExpeditedMinDeposit:    sdk.NewCoins(sdk.NewCoin(denom, tokens(5))),
			BurnVoteVeto:           true,
			MinDepositRatio:        dec("0.01").String(),
		},
		FeeMarket: feemarkettypes.Params{
			NoBaseFee:                false,
			BaseFeeChangeDenominator: 8,
			ElasticityMultiplier:     2,
			EnableHeight:             0,
			BaseFee:                  dec("5000000000"),
			MinGasPrice:              dec("5000000000"),
			MinGasMultiplier:         dec("0.5"),
		},
		EVM: evmtypes.Params{
			EvmDenom:    denom,
			ExtraEIPs:   []int64{},
			EVMChannels: []string{},
			AccessControl: evmtypes.AccessControl{
				Create: evmtypes.AccessControlType{AccessType: evmtypes.AccessTypePermissionless, AccessControlList: []string{}},
				Call:   evmtypes.AccessControlType{AccessType: evmtypes.AccessTypePermissionless, AccessControlList: []string{}},
			},
			ActiveStaticPrecompiles: append([]string(nil), activeStaticPrecompiles...),
			HistoryServeWindow:      8192,
			ExtendedDenomOptions:    &evmtypes.ExtendedDenomOptions{ExtendedDenom: denom},
		},
		Preinstalls: append(append([]evmtypes.Preinstall(nil), evmtypes.DefaultPreinstalls...), extraPreinstalls...),
		ERC20: erc20types.Params{
			EnableErc20:                true,
			PermissionlessRegistration: true,
		},
		ERC20NativeTokenPair: true,
		Consensus: cmttypes.ConsensusParams{
			Block: cmttypes.BlockParams{MaxBytes: 22020096, MaxGas: 10000000},
			Evidence: cmttypes.EvidenceParams{
				MaxAgeNumBlocks: 100000,
				MaxAgeDuration:  48 * time.Hour,
				MaxBytes:        1048576,
			},
			Validator: cmttypes.ValidatorParams{PubKeyTypes: []string{cmttypes.ABCIPubKeyTypeEd25519}},
		},
	}
}

// Mainnet is the Infinite Drive main network.
var Mainnet = register(Profile{
	Name:       "mainnet",
	ChainID:    "infinite_421018-1",
	EVMChainID: 421018,
	Coin:       mainnetCoin,
	Genesis:    liveNetworkGenesis(mainnetCoin.Base),
})

// Testnet is the public test network.
var Testnet = register(func() Profile {
	g := liveNetworkGenesis(testnetCoin.Base)
	g.Staking.UnbondingTime = 24 * time.Hour
	return Profile{
		Name:       "testnet",
		ChainID:    "infinite_421018001-1",
		EVMChainID: 421018001,
		Coin:       testnetCoin,
		Genesis:    g,
	}
}())

// Devnet is for local and CI networks. It uses mainnet's token and parameters with
// short governance and unbonding periods, and its own chain IDs so that nothing
// signed on a devnet can be replayed on a live network.
var Devnet = register(func() Profile {
	g := liveNetworkGenesis(mainnetCoin.Base)
	g.Staking.UnbondingTime = time.Hour
	g.Gov.MaxDepositPeriod = dur(5 * time.Minute)
	g.Gov.VotingPeriod = dur(5 * time.Minute)
	g.Gov.ExpeditedVotingPeriod = dur(2 * time.Minute)
	return Profile{
		Name:       "devnet",
		ChainID:    "infinite_421018999-1",
		EVMChainID: 421018999,
		Coin:       mainnetCoin,
		Genesis:    g,
	}
}())
