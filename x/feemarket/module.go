// Package feemarket provides a custom wrapper around the feemarket module
// that checks new parameters at the MsgServer level. The module stores
// them unchecked, and some of them make its EndBlock panic, which halts
// the chain.
package feemarket

import (
	"github.com/skip-mev/feemarket/x/feemarket"
	feemarketkeeper "github.com/skip-mev/feemarket/x/feemarket/keeper"
	feemarkettypes "github.com/skip-mev/feemarket/x/feemarket/types"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/types/module"
)

// AppModule wraps the feemarket module to intercept RegisterServices
type AppModule struct {
	feemarket.AppModule
	keeper *feemarketkeeper.Keeper
}

// NewAppModule creates a new AppModule object that wraps the feemarket module
// with additional validation of the parameters.
func NewAppModule(cdc codec.Codec, keeper *feemarketkeeper.Keeper) AppModule {
	return AppModule{
		AppModule: feemarket.NewAppModule(cdc, *keeper),
		keeper:    keeper,
	}
}

// RegisterServices overrides the feemarket module's RegisterServices to register our custom MsgServer
func (am AppModule) RegisterServices(cfg module.Configurator) {
	feemarkettypes.RegisterQueryServer(cfg.QueryServer(), feemarketkeeper.NewQueryServer(*am.keeper))
	feemarkettypes.RegisterMsgServer(cfg.MsgServer(), NewMsgServerWrapper(feemarketkeeper.NewMsgServer(am.keeper)))
}
