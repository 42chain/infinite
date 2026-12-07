// Package upgrades defines the on-chain upgrades of the live networks (mainnet
// and testnet). Each upgrade lives in its own package (v0_7_5_1, ...) and is
// listed in evmd/network_upgrades.go, which registers it with the application.
//
// Code policy: keep the next upgrade and the last applied one, whose handler
// must stay registered until the next upgrade is applied (the SDK refuses to
// start a binary that lacks it). Older upgrades are removed; their code stays in
// the release tags and their history (name, height, proposal) is kept in the
// network registry repository.
package upgrades

import (
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	protocolpoolkeeper "github.com/cosmos/cosmos-sdk/x/protocolpool/keeper"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
)

// Upgrade is an on-chain upgrade, applied at the height approved by governance.
type Upgrade struct {
	// Name is the upgrade plan name. It matches the release tag.
	Name string
	// StoreUpgrades are the KV stores added, renamed or deleted at the upgrade
	// height.
	StoreUpgrades storetypes.StoreUpgrades
	// RemovedModules are dropped from the module version map before running
	// module migrations.
	RemovedModules []string
	// PostMigrations run after module migrations, in order.
	PostMigrations []Migration
}

// Migration is a state change run by an upgrade.
type Migration func(ctx sdk.Context, k Keepers) error

// Keepers are the application keepers available to migrations.
type Keepers struct {
	AccountKeeper authkeeper.AccountKeeper
	BankKeeper    bankkeeper.Keeper
	StakingKeeper *stakingkeeper.Keeper
	// ProtocolPoolKeeper manages the community pool (x/protocolpool).
	ProtocolPoolKeeper protocolpoolkeeper.Keeper
}
