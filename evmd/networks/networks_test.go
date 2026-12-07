package networks

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProfilesAreDistinct(t *testing.T) {
	require.ElementsMatch(t, []string{Mainnet.ChainID, Testnet.ChainID, Devnet.ChainID}, KnownChainIDs())

	evmIDs := map[uint64]string{}
	for _, p := range []Profile{Mainnet, Testnet, Devnet} {
		other, dup := evmIDs[p.EVMChainID]
		require.False(t, dup, "%s and %s share EVM chain ID %d", p.Name, other, p.EVMChainID)
		evmIDs[p.EVMChainID] = p.Name
	}
}

func TestProfilesAreCoherent(t *testing.T) {
	for _, p := range []Profile{Mainnet, Testnet, Devnet} {
		t.Run(p.Name, func(t *testing.T) {
			g := p.Genesis
			denom := p.Denom()

			require.NoError(t, p.Coin.Validate())
			// Any table of units is valid as long as the base unit has exponent 0 and
			// the display unit 18, the decimals Cosmos EVM requires.
			exponents := map[string]uint32{}
			for _, u := range p.Coin.DenomUnits {
				exponents[u.Denom] = u.Exponent
			}
			require.Contains(t, exponents, p.Coin.Base)
			require.Zero(t, exponents[p.Coin.Base])
			require.Contains(t, exponents, p.Coin.Display)
			require.EqualValues(t, 18, exponents[p.Coin.Display], "Cosmos EVM requires 18 decimals")

			// Every denomination in the profile is the native token.
			require.Equal(t, denom, g.Staking.BondDenom)
			require.Equal(t, denom, g.Mint.MintDenom)
			require.Equal(t, denom, g.EVM.EvmDenom)
			require.Equal(t, denom, g.EVM.ExtendedDenomOptions.ExtendedDenom)
			require.Equal(t, denom, g.Gov.MinDeposit[0].Denom)
			require.Equal(t, denom, g.Gov.ExpeditedMinDeposit[0].Denom)
			require.Equal(t, []string{denom}, g.ProtocolPool.EnabledDistributionDenoms)

			require.NoError(t, g.Auth.Validate())
			require.NoError(t, g.Bank.Validate())
			require.NoError(t, g.Staking.Validate())
			require.NoError(t, g.Mint.Validate())
			require.NoError(t, g.Distribution.ValidateBasic())
			require.NoError(t, g.ProtocolPool.Validate())
			require.NoError(t, g.Slashing.Validate())
			require.NoError(t, g.Gov.ValidateBasic())
			require.NoError(t, g.FeeMarket.Validate())
			require.NoError(t, g.EVM.Validate())
			require.NoError(t, g.Consensus.ValidateBasic())
		})
	}
}

func TestValidateEVMChainID(t *testing.T) {
	require.NoError(t, ValidateEVMChainID(Mainnet.ChainID, 421018))
	require.NoError(t, ValidateEVMChainID(Testnet.ChainID, 421018001))
	require.NoError(t, ValidateEVMChainID(Devnet.ChainID, 421018999))

	// upstream default when app.toml has no evm-chain-id
	require.ErrorContains(t, ValidateEVMChainID(Mainnet.ChainID, 262144), "expected 421018")
	require.Error(t, ValidateEVMChainID(Testnet.ChainID, 421018))
	require.Error(t, ValidateEVMChainID(Mainnet.ChainID, 0))

	// chains that are not Infinite Drive networks are not checked
	require.NoError(t, ValidateEVMChainID("cosmos_262144-1", 262144))
	require.NoError(t, ValidateEVMChainID("", 0))
}
