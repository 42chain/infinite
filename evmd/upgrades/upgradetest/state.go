package upgradetest

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/evm/evmd/upgrades"
)

// Environment of RunOnState, set by scripts/upgradetest/test-upgrade-on-state.sh.
const (
	// EnvStateDir is a node home with the state of a live network, restored by
	// the binary the network runs. Without it the test is skipped.
	EnvStateDir = "UPGRADETEST_STATE_DIR"
	// EnvUpgrade, when set, selects the upgrade to test; tests of other
	// upgrades are skipped.
	EnvUpgrade = "UPGRADETEST_UPGRADE"
)

// Check verifies one aspect of an upgrade. Before runs on the state before the
// upgrade and returns the verification to run after it, which may be nil.
type Check struct {
	Name   string
	Before func(t *testing.T, f *Fork) (after func(t *testing.T, f *Fork))
}

// RunOnState applies upgrade u to real network state the way validators do,
// executes the upgrade block and two more, and runs the generic checks (upgrade
// applied, stores match the declared store upgrades, total supply) plus the
// given checks of u.
func RunOnState(t *testing.T, u upgrades.Upgrade, checks ...Check) {
	t.Helper()
	stateDir := os.Getenv(EnvStateDir)
	if stateDir == "" {
		t.Skipf("%s is not set", EnvStateDir)
	}
	if selected := os.Getenv(EnvUpgrade); selected != "" && selected != u.Name {
		t.Skipf("%s selects %s", EnvUpgrade, selected)
	}

	f, err := Open(Options{StateDir: stateDir, Upgrade: u.Name})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, f.Close()) })
	upgradeHeight := f.Height() + 1
	t.Logf("%s: applying %s at height %d", f.ChainID, u.Name, upgradeHeight)

	afters := make([]func(t *testing.T, f *Fork), len(checks))
	for i, c := range checks {
		t.Run("before/"+c.Name, func(t *testing.T) { afters[i] = c.Before(t, f) })
	}
	storesBefore, err := f.Stores()
	require.NoError(t, err)

	for range 3 {
		require.NoError(t, f.NextBlock())
	}

	t.Run("upgrade applied", func(t *testing.T) {
		name, height, err := f.App.UpgradeKeeper.GetLastCompletedUpgrade(f.Context())
		require.NoError(t, err)
		require.Equal(t, u.Name, name)
		require.Equal(t, upgradeHeight, height)
	})
	t.Run("stores match the declared store upgrades", func(t *testing.T) {
		expected := slices.DeleteFunc(slices.Clone(storesBefore), func(s string) bool {
			return slices.Contains(u.StoreUpgrades.Deleted, s)
		})
		expected = append(expected, u.StoreUpgrades.Added...)
		for _, r := range u.StoreUpgrades.Renamed {
			expected = slices.DeleteFunc(expected, func(s string) bool { return s == r.OldKey })
			expected = append(expected, r.NewKey)
		}
		slices.Sort(expected)
		storesAfter, err := f.Stores()
		require.NoError(t, err)
		require.Equal(t, expected, storesAfter)
	})
	t.Run("total supply equals the sum of balances", func(t *testing.T) {
		require.NoError(t, f.CheckSupply())
	})
	for i, c := range checks {
		if afters[i] != nil {
			t.Run(c.Name, func(t *testing.T) { afters[i](t, f) })
		}
	}
}
