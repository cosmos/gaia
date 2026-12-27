package feemarket_test

import (
	"context"
	"testing"

	feemarkettypes "github.com/skip-mev/feemarket/x/feemarket/types"
	"github.com/stretchr/testify/require"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	gaiafeemarket "github.com/cosmos/gaia/v29/x/feemarket"
)

// mockMsgServer counts the messages that reach the feemarket module
type mockMsgServer struct {
	calls int
}

func (m *mockMsgServer) Params(context.Context, *feemarkettypes.MsgParams) (*feemarkettypes.MsgParamsResponse, error) {
	m.calls++
	return &feemarkettypes.MsgParamsResponse{}, nil
}

func TestMsgServerWrapper(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*feemarkettypes.Params)
		err    string
	}{
		"default":                    {func(*feemarkettypes.Params) {}, ""},
		"zero window":                {func(p *feemarkettypes.Params) { p.Window = 0 }, "window cannot be zero"},
		"zero max block utilization": {func(p *feemarkettypes.Params) { p.MaxBlockUtilization = 0 }, "max block utilization cannot be zero"},
		"zeros while disabled": {func(p *feemarkettypes.Params) {
			p.Enabled = false
			p.Window = 0
			p.MaxBlockUtilization = 0
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			mock := &mockMsgServer{}
			params := feemarkettypes.DefaultParams()
			tc.change(&params)

			_, err := gaiafeemarket.NewMsgServerWrapper(mock).Params(context.Background(), &feemarkettypes.MsgParams{Params: params})
			if tc.err == "" {
				require.NoError(t, err)
				require.Equal(t, 1, mock.calls)
				return
			}
			require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
			require.ErrorContains(t, err, tc.err)
			require.Zero(t, mock.calls)
		})
	}
}
