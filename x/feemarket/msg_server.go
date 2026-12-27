package feemarket

import (
	"context"

	feemarkettypes "github.com/skip-mev/feemarket/x/feemarket/types"

	"cosmossdk.io/errors"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

// MsgServerWrapper wraps the feemarket MsgServer
type MsgServerWrapper struct {
	feemarkettypes.MsgServer
}

// NewMsgServerWrapper creates a new MsgServer wrapper
func NewMsgServerWrapper(server feemarkettypes.MsgServer) MsgServerWrapper {
	return MsgServerWrapper{MsgServer: server}
}

// Params refuses parameters that would make the module's EndBlock divide by
// zero. They do no harm while the fee market is disabled.
func (s MsgServerWrapper) Params(goCtx context.Context, msg *feemarkettypes.MsgParams) (*feemarkettypes.MsgParamsResponse, error) {
	if msg.Params.Enabled {
		if msg.Params.Window == 0 {
			return nil, errors.Wrap(sdkerrors.ErrInvalidRequest, "window cannot be zero if the fee market is enabled")
		}
		if msg.Params.MaxBlockUtilization == 0 {
			return nil, errors.Wrap(sdkerrors.ErrInvalidRequest, "max block utilization cannot be zero if the fee market is enabled")
		}
	}

	// Forward to the original implementation
	return s.MsgServer.Params(goCtx, msg)
}
