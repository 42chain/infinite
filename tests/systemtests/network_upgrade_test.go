//go:build system_test

package systemtests

import (
	"testing"

	"github.com/cosmos/evm/tests/systemtests/networkupgrade"
)

// TestNetworkUpgrade runs a network upgrade end to end. It is skipped unless
// scripts/upgradetest/test-upgrade-system.sh provides the binaries.
func TestNetworkUpgrade(t *testing.T) {
	networkupgrade.Run(t)
}
