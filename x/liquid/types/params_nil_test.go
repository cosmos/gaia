package types_test

import (
	"testing"

	"cosmossdk.io/math"
	"github.com/cosmos/gaia/v29/x/liquid/types"
	"github.com/stretchr/testify/require"
)

func TestParamsValidateNilDecimals(t *testing.T) {
	t.Run("nil global liquid staking cap", func(t *testing.T) {
		p := types.Params{
			ValidatorLiquidStakingCap: math.LegacyOneDec(),
		}
		require.ErrorContains(t, p.Validate(), "global liquid staking cap cannot be nil")
	})

	t.Run("nil validator liquid staking cap", func(t *testing.T) {
		p := types.Params{
			GlobalLiquidStakingCap: math.LegacyOneDec(),
		}
		require.ErrorContains(t, p.Validate(), "validator liquid staking cap cannot be nil")
	})
}
