// Package v0_7_5_1 is the upgrade that moves mainnet and testnet from infinited
// v0.3.1 to v0.7.5-1, the first release built on upstream cosmos/evm.
package v0_7_5_1

import (
	"github.com/cosmos/evm/evmd/upgrades"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

// Name is the upgrade plan name.
const Name = "v0.7.5-1"

// Upgrade removes the hyperlane, warp and infinitebank modules of v0.3.x, and
// permanently locks the genesis vesting allocation of each network's multisig
// (genesis_vesting_lock.go).
//
// None of the removed modules was used on mainnet or testnet: no balances in
// their module accounts, no Hyperlane mailbox on mainnet, and no governance
// proposal carrying their messages. infinitebank had no store.
var Upgrade = upgrades.Upgrade{
	Name: Name,
	StoreUpgrades: storetypes.StoreUpgrades{
		Deleted: []string{"hyperlane", "warp"},
	},
	RemovedModules: []string{
		"hyperlane",    // Hyperlane core (github.com/bcp-innovations/hyperlane-cosmos)
		"warp",         // Hyperlane warp
		"infinitebank", // MsgSetDenomMetadata extension
	},
	PostMigrations: []upgrades.Migration{
		lockGenesisVestingAllocation,
	},
}
