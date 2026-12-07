package evmd

import (
	"context"
	"fmt"

	"github.com/cosmos/evm/evmd/upgrades"
	"github.com/cosmos/evm/evmd/upgrades/v0_7_5_1"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// networkUpgrades lists the upgrades of the live networks, oldest first. See the
// upgrades package for what each one does and the code policy.
var networkUpgrades = []upgrades.Upgrade{
	v0_7_5_1.Upgrade,
}

// NetworkUpgradeNames returns the plan names of the live networks' upgrades,
// oldest first.
func NetworkUpgradeNames() []string {
	names := make([]string, 0, len(networkUpgrades))
	for _, u := range networkUpgrades {
		names = append(names, u.Name)
	}
	return names
}

// registerNetworkUpgrades registers the handlers of the live networks' upgrades
// and, when the node restarts at an upgrade height, the matching store loader.
func (app EVMD) registerNetworkUpgrades() {
	for _, u := range networkUpgrades {
		app.UpgradeKeeper.SetUpgradeHandler(u.Name, app.networkUpgradeHandler(u))
	}

	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(err)
	}
	if app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		return
	}
	for _, u := range networkUpgrades {
		if u.Name == upgradeInfo.Name {
			storeUpgrades := u.StoreUpgrades
			app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &storeUpgrades))
		}
	}
}

func (app EVMD) networkUpgradeHandler(u upgrades.Upgrade) upgradetypes.UpgradeHandler {
	return func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		sdkCtx := sdk.UnwrapSDKContext(ctx)
		for _, name := range u.RemovedModules {
			delete(fromVM, name)
		}
		sdkCtx.Logger().Info("running module migrations", "upgrade", u.Name, "removed_modules", u.RemovedModules)
		toVM, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
		if err != nil {
			return nil, err
		}
		keepers := upgrades.Keepers{
			AccountKeeper: app.AccountKeeper,
			BankKeeper:    app.BankKeeper,
			StakingKeeper: app.StakingKeeper,

			ProtocolPoolKeeper: app.ProtocolPoolKeeper,
		}
		for _, migrate := range u.PostMigrations {
			if err := migrate(sdkCtx, keepers); err != nil {
				return nil, fmt.Errorf("upgrade %s: %w", u.Name, err)
			}
		}
		return toVM, nil
	}
}
