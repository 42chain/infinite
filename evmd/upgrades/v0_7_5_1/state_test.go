package v0_7_5_1_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/evm/evmd/upgrades/upgradetest"
	"github.com/cosmos/evm/evmd/upgrades/v0_7_5_1"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	protocolpooltypes "github.com/cosmos/cosmos-sdk/x/protocolpool/types"
)

// TestNetworkUpgradeOnState applies the upgrade to the real state of mainnet or
// testnet (scripts/upgradetest/test-upgrade-on-state.sh). Expected values are
// written out here as the specification.
func TestNetworkUpgradeOnState(t *testing.T) {
	upgradetest.RunOnState(t, v0_7_5_1.Upgrade,
		removedModules,
		everyModuleAtItsConsensusVersion,
		genesisVestingAllocationLocked,
		communityPoolInProtocolPool,
	)
}

var removedModules = upgradetest.Check{
	Name: "removed modules",
	Before: func(t *testing.T, f *upgradetest.Fork) func(*testing.T, *upgradetest.Fork) {
		t.Helper()
		stores, err := f.Stores()
		require.NoError(t, err)
		require.Subset(t, stores, []string{"hyperlane", "warp"}, "the network still has the Hyperlane stores")
		return func(t *testing.T, f *upgradetest.Fork) {
			t.Helper()
			stores, err := f.Stores()
			require.NoError(t, err)
			require.False(t, slices.Contains(stores, "hyperlane") || slices.Contains(stores, "warp"))
		}
	},
}

var everyModuleAtItsConsensusVersion = upgradetest.Check{
	Name: "every module at its consensus version",
	Before: func(*testing.T, *upgradetest.Fork) func(*testing.T, *upgradetest.Fork) {
		return func(t *testing.T, f *upgradetest.Fork) {
			t.Helper()
			vm, err := f.VersionMap()
			require.NoError(t, err)
			for name, m := range f.App.ModuleManager.Modules {
				if hasVersion, ok := m.(module.HasConsensusVersion); ok {
					require.Equal(t, hasVersion.ConsensusVersion(), vm[name], "module %s", name)
				}
			}
		}
	},
}

var genesisVestingAllocationLocked = upgradetest.Check{
	Name: "genesis vesting allocation locked",
	Before: func(t *testing.T, f *upgradetest.Fork) func(*testing.T, *upgradetest.Fork) {
		t.Helper()
		multisigs := map[string]struct{ address, denom string }{
			"infinite_421018-1":    {"infinite10fhk6nsvuw4mhfdtv6zux754n8mz2z39ynqqf7", "drop"},
			"infinite_421018001-1": {"infinite1tg5y0a2pyks7negsd7erc5enywf80ycu8vekw5", "tdrop"},
		}
		m, ok := multisigs[f.ChainID]
		if !ok {
			t.Skipf("%s has no genesis vesting multisig", f.ChainID)
		}
		allocation := math.NewIntWithDecimal(100_000_000, 18)
		addr, err := sdk.AccAddressFromBech32(m.address)
		require.NoError(t, err)
		ctx := f.Context()
		account := f.App.AccountKeeper.GetAccount(ctx, addr)
		require.NotNil(t, account)
		before := f.App.BankKeeper.GetAllBalances(ctx, addr)
		t.Logf("%s: %T, balance %s, spendable %s", m.address, account, before, f.App.BankKeeper.SpendableCoins(ctx, addr))

		return func(t *testing.T, f *upgradetest.Fork) {
			t.Helper()
			ctx := f.Context()
			locked, ok := f.App.AccountKeeper.GetAccount(ctx, addr).(*vestingtypes.PermanentLockedAccount)
			require.True(t, ok, "the multisig is a PermanentLockedAccount")
			require.Equal(t, sdk.NewCoins(sdk.NewCoin(m.denom, allocation)), locked.OriginalVesting)
			require.Equal(t, account.GetAccountNumber(), locked.GetAccountNumber())
			require.Equal(t, account.GetSequence(), locked.GetSequence())
			require.Equal(t, account.GetPubKey(), locked.GetPubKey())

			balance := f.App.BankKeeper.GetAllBalances(ctx, addr)
			require.Equal(t, before, balance, "the upgrade does not move funds")
			spendable := sdk.NewCoins()
			if excess := balance.AmountOf(m.denom).Sub(allocation); excess.IsPositive() {
				spendable = sdk.NewCoins(sdk.NewCoin(m.denom, excess))
			}
			require.Equal(t, spendable, f.App.BankKeeper.SpendableCoins(ctx, addr), "only funds above the allocation are spendable")
			t.Logf("locked %s, spendable %s", locked.OriginalVesting, spendable)
		}
	},
}

var communityPoolInProtocolPool = upgradetest.Check{
	Name: "community pool moved to x/protocolpool",
	Before: func(t *testing.T, f *upgradetest.Fork) func(*testing.T, *upgradetest.Fork) {
		t.Helper()
		denoms := map[string]string{"infinite_421018-1": "drop", "infinite_421018001-1": "tdrop"}
		denom, ok := denoms[f.ChainID]
		if !ok {
			t.Skipf("no expected denom for %s", f.ChainID)
		}
		stores, err := f.Stores()
		require.NoError(t, err)
		require.NotContains(t, stores, protocolpooltypes.StoreKey)
		ctx := f.Context()
		feePool, err := f.App.DistrKeeper.FeePool.Get(ctx)
		require.NoError(t, err)
		poolBefore := feePool.CommunityPool.AmountOf(denom).TruncateInt()
		t.Logf("x/distribution community pool before: %s", feePool.CommunityPool)

		return func(t *testing.T, f *upgradetest.Fork) {
			t.Helper()
			ctx := f.Context()
			params, err := f.App.ProtocolPoolKeeper.Params.Get(ctx)
			require.NoError(t, err)
			require.Equal(t, []string{denom}, params.EnabledDistributionDenoms, "the escrow moves the network's denom")

			require.Equal(t, authtypes.NewModuleAddress(govtypes.ModuleName).String(), f.App.ProtocolPoolKeeper.GetAuthority(), "only governance can spend")

			feePool, err := f.App.DistrKeeper.FeePool.Get(ctx)
			require.NoError(t, err)
			require.True(t, feePool.CommunityPool.AmountOf(denom).LT(math.LegacyOneDec()), "x/distribution keeps less than one unit: %s", feePool.CommunityPool)

			escrow := f.App.BankKeeper.GetBalance(ctx, f.App.AccountKeeper.GetModuleAddress(protocolpooltypes.ProtocolPoolEscrowAccount), denom)
			require.True(t, escrow.IsZero(), "nothing stays in the escrow: %s", escrow)

			pool := f.App.BankKeeper.GetBalance(ctx, f.App.AccountKeeper.GetModuleAddress(protocolpooltypes.ModuleName), denom)
			require.True(t, pool.Amount.GTE(poolBefore), "x/protocolpool holds at least the previous pool: %s < %s", pool.Amount, poolBefore)
			t.Logf("x/protocolpool community pool after 3 blocks: %s (before %s%s)", pool, poolBefore, denom)
		}
	},
}
