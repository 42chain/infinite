package v0_7_5_1

import (
	"github.com/cosmos/evm/evmd/upgrades"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// enableCommunityPoolDistribution completes the move of the community pool to
// x/protocolpool, added by this upgrade.
//
// From the upgrade block on, x/distribution sends the community pool, the
// existing balance included, to the x/protocolpool escrow every block. The
// escrow pays the continuous funds approved by governance and passes the rest
// to the x/protocolpool module account. It only moves the denoms listed in
// EnabledDistributionDenoms, whose default is the SDK's default bond denom and
// not the network's: anything else would stay in the escrow. The network's bond
// denom is read from its state.
//
// With the pool in x/protocolpool, the x/distribution community pool messages
// and query are disabled, and so are the methods of the distribution precompile
// that use them: fundCommunityPool and communityPool revert.
func enableCommunityPoolDistribution(ctx sdk.Context, k upgrades.Keepers) error {
	bondDenom, err := k.StakingKeeper.BondDenom(ctx)
	if err != nil {
		return err
	}
	params, err := k.ProtocolPoolKeeper.Params.Get(ctx)
	if err != nil {
		return err
	}
	params.EnabledDistributionDenoms = []string{bondDenom}
	if err := params.Validate(); err != nil {
		return err
	}
	return k.ProtocolPoolKeeper.Params.Set(ctx, params)
}
