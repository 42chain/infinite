package networks

import (
	"encoding/json"
	"fmt"

	cmttypes "github.com/cometbft/cometbft/types"

	erc20types "github.com/cosmos/evm/x/erc20/types"
	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	evmtypes "github.com/cosmos/evm/x/vm/types"

	"github.com/cosmos/cosmos-sdk/codec"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	protocolpooltypes "github.com/cosmos/cosmos-sdk/x/protocolpool/types"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// ApplyToAppState writes the profile's network parameters into a genesis app state that was
// produced by the modules' DefaultGenesis. Entries that are not part of the
// state (accounts, balances, validators, ...) are left untouched.
func (p Profile) ApplyToAppState(cdc codec.JSONCodec, appState map[string]json.RawMessage) error {
	g := p.Genesis

	var authGen authtypes.GenesisState
	if err := update(cdc, appState, authtypes.ModuleName, &authGen, func() { authGen.Params = g.Auth }); err != nil {
		return err
	}

	var bankGen banktypes.GenesisState
	if err := update(cdc, appState, banktypes.ModuleName, &bankGen, func() {
		bankGen.Params = g.Bank
		bankGen.DenomMetadata = upsertMetadata(bankGen.DenomMetadata, p.Coin)
	}); err != nil {
		return err
	}

	var stakingGen stakingtypes.GenesisState
	if err := update(cdc, appState, stakingtypes.ModuleName, &stakingGen, func() { stakingGen.Params = g.Staking }); err != nil {
		return err
	}

	var mintGen minttypes.GenesisState
	if err := update(cdc, appState, minttypes.ModuleName, &mintGen, func() {
		mintGen.Params = g.Mint
		mintGen.Minter.Inflation = g.MintInflation
	}); err != nil {
		return err
	}

	var distrGen distrtypes.GenesisState
	if err := update(cdc, appState, distrtypes.ModuleName, &distrGen, func() { distrGen.Params = g.Distribution }); err != nil {
		return err
	}

	var protocolPoolGen protocolpooltypes.GenesisState
	if err := update(cdc, appState, protocolpooltypes.ModuleName, &protocolPoolGen, func() { protocolPoolGen.Params = g.ProtocolPool }); err != nil {
		return err
	}

	var slashingGen slashingtypes.GenesisState
	if err := update(cdc, appState, slashingtypes.ModuleName, &slashingGen, func() { slashingGen.Params = g.Slashing }); err != nil {
		return err
	}

	var govGen govv1.GenesisState
	if err := update(cdc, appState, govtypes.ModuleName, &govGen, func() {
		params := g.Gov
		govGen.Params = &params
	}); err != nil {
		return err
	}

	var feeMarketGen feemarkettypes.GenesisState
	if err := update(cdc, appState, feemarkettypes.ModuleName, &feeMarketGen, func() { feeMarketGen.Params = g.FeeMarket }); err != nil {
		return err
	}

	var evmGen evmtypes.GenesisState
	if err := update(cdc, appState, evmtypes.ModuleName, &evmGen, func() {
		evmGen.Params = g.EVM
		evmGen.Preinstalls = append([]evmtypes.Preinstall(nil), g.Preinstalls...)
	}); err != nil {
		return err
	}

	var erc20Gen erc20types.GenesisState
	if err := update(cdc, appState, erc20types.ModuleName, &erc20Gen, func() {
		erc20Gen.Params = g.ERC20
		erc20Gen.TokenPairs = nil
		erc20Gen.NativePrecompiles = nil
		if g.ERC20NativeTokenPair {
			erc20Gen.TokenPairs = []erc20types.TokenPair{{
				Erc20Address:  NativeTokenERC20Address,
				Denom:         p.Denom(),
				Enabled:       true,
				ContractOwner: erc20types.OWNER_MODULE,
			}}
			erc20Gen.NativePrecompiles = []string{NativeTokenERC20Address}
		}
	}); err != nil {
		return err
	}

	return nil
}

// ApplyToConsensus writes the profile's consensus parameters, keeping any field
// the profile does not set (version, ABCI and feature parameters).
func (p Profile) ApplyToConsensus(cg *genutiltypes.ConsensusGenesis) {
	if cg.Params == nil {
		cg.Params = cmttypes.DefaultConsensusParams()
	}
	cg.Params.Block = p.Genesis.Consensus.Block
	cg.Params.Evidence = p.Genesis.Consensus.Evidence
	cg.Params.Validator = p.Genesis.Consensus.Validator
}

// ApplyToGenesisFile rewrites a genesis file in place with the profile's network parameters.
// The file's chain ID must be the profile's chain ID.
func (p Profile) ApplyToGenesisFile(cdc codec.JSONCodec, genFile string) error {
	appGenesis, err := genutiltypes.AppGenesisFromFile(genFile)
	if err != nil {
		return err
	}
	if appGenesis.ChainID != p.ChainID {
		return fmt.Errorf("genesis chain ID %q does not match profile %s (%s)", appGenesis.ChainID, p.Name, p.ChainID)
	}

	var appState map[string]json.RawMessage
	if err := json.Unmarshal(appGenesis.AppState, &appState); err != nil {
		return fmt.Errorf("failed to unmarshal app state: %w", err)
	}
	if err := p.ApplyToAppState(cdc, appState); err != nil {
		return err
	}
	if appGenesis.AppState, err = json.MarshalIndent(appState, "", " "); err != nil {
		return err
	}

	if appGenesis.Consensus == nil {
		appGenesis.Consensus = &genutiltypes.ConsensusGenesis{}
	}
	p.ApplyToConsensus(appGenesis.Consensus)

	if err := appGenesis.ValidateAndComplete(); err != nil {
		return err
	}
	return appGenesis.SaveAs(genFile)
}

// update unmarshals a module's genesis, applies fn and marshals it back. The module
// must be present in the app state.
func update(cdc codec.JSONCodec, appState map[string]json.RawMessage, module string, state codec.ProtoMarshaler, fn func()) error {
	raw, ok := appState[module]
	if !ok {
		return fmt.Errorf("genesis app state has no %q module", module)
	}
	if err := cdc.UnmarshalJSON(raw, state); err != nil {
		return fmt.Errorf("failed to unmarshal %s genesis: %w", module, err)
	}
	fn()
	bz, err := cdc.MarshalJSON(state)
	if err != nil {
		return fmt.Errorf("failed to marshal %s genesis: %w", module, err)
	}
	appState[module] = bz
	return nil
}

// upsertMetadata replaces the metadata with the same base denom, or appends it.
func upsertMetadata(metadata []banktypes.Metadata, m banktypes.Metadata) []banktypes.Metadata {
	for i := range metadata {
		if metadata[i].Base == m.Base {
			metadata[i] = m
			return metadata
		}
	}
	return append(metadata, m)
}
