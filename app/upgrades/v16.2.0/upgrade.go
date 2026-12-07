package v16_2_0

import (
	"context"

	upgradetypes "cosmossdk.io/x/upgrade/types"
	"github.com/cosmos/cosmos-sdk/types/module"

	"github.com/persistenceOne/persistenceCore/v16/app/upgrades"
)

var Upgrade = upgrades.Upgrade{
	UpgradeName: "v16.2.0",
	CreateUpgradeHandler: func(upgrades.UpgradeHandlerArgs) upgradetypes.UpgradeHandler {
		return func(_ context.Context, _ upgradetypes.Plan, versions module.VersionMap) (module.VersionMap, error) {
			// The patched Wasm runtime changes execution rules without a store migration.
			return versions, nil
		}
	},
}
