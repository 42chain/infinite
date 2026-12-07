package v0_7_5_1_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/evm/evmd/upgrades/upgradetest"
	"github.com/cosmos/evm/evmd/upgrades/v0_7_5_1"

	"github.com/cosmos/cosmos-sdk/types/module"
)

// TestNetworkUpgradeOnState applies the upgrade to the real state of mainnet or
// testnet (scripts/upgradetest/test-upgrade-on-state.sh). Expected values are
// written out here as the specification.
func TestNetworkUpgradeOnState(t *testing.T) {
	upgradetest.RunOnState(t, v0_7_5_1.Upgrade,
		removedModules,
		everyModuleAtItsConsensusVersion,
	)
}

var removedModules = upgradetest.Check{
	Name: "removed modules",
	Before: func(t *testing.T, f *upgradetest.Fork) func(*testing.T, *upgradetest.Fork) {
		stores, err := f.Stores()
		require.NoError(t, err)
		require.Subset(t, stores, []string{"hyperlane", "warp"}, "the network still has the Hyperlane stores")
		return func(t *testing.T, f *upgradetest.Fork) {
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
