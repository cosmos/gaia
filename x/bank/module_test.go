package bank_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/cosmos/gaia/v29/app/helpers"
	gaiabank "github.com/cosmos/gaia/v29/x/bank"
)

// Without a migration for each version, an upgrade that raises the version of
// x/bank fails, and the chain halts.
func TestRegistersMigrations(t *testing.T) {
	app := helpers.Setup(t)
	msgRouter := baseapp.NewMsgServiceRouter()
	msgRouter.SetInterfaceRegistry(app.InterfaceRegistry())
	cfg := module.NewConfigurator(app.AppCodec(), msgRouter, baseapp.NewGRPCQueryRouter())

	am := gaiabank.NewAppModule(app.AppCodec(), app.BankKeeper, app.AccountKeeper, nil)
	am.RegisterServices(cfg)

	require.Greater(t, am.ConsensusVersion(), uint64(1))
	for version := uint64(1); version < am.ConsensusVersion(); version++ {
		// Only a second migration for the same version is refused.
		err := cfg.RegisterMigration(banktypes.ModuleName, version, func(sdk.Context) error { return nil })
		require.ErrorContains(t, err, "already exists", "no migration from version %d", version)
	}
}
