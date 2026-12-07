// networkupgrades prints the plan names of the network upgrades defined in the
// application, oldest first, one per line. Scripts use it to find the upgrade to
// test without repeating its name.
package main

import (
	"fmt"

	"github.com/cosmos/evm/evmd"
)

func main() {
	for _, name := range evmd.NetworkUpgradeNames() {
		fmt.Println(name)
	}
}
