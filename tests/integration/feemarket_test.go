package integration

import (
	"testing"

	feemarkettypes "github.com/skip-mev/feemarket/x/feemarket/types"
	"github.com/stretchr/testify/suite"

	ibctesting "github.com/cosmos/ibc-go/v10/testing"

	"cosmossdk.io/math"

	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"

	"github.com/cosmos/gaia/v29/ante"
	gaiaApp "github.com/cosmos/gaia/v29/app"
)

const (
	LargeMsgNumber = 1000
	LargeFeeAmount = 1000000000
	LargeGasLimit  = simtestutil.DefaultGenTxGas * 10
)

type FeeMarketTestSuite struct {
	suite.Suite
	coordinator *ibctesting.Coordinator
	chain       *ibctesting.TestChain
	app         *gaiaApp.GaiaApp
}

func TestFeeMarketTestSuite(t *testing.T) {
	feemarketSuite := &FeeMarketTestSuite{}
	suite.Run(t, feemarketSuite)
}

func (suite *FeeMarketTestSuite) SetupTest() {
	ante.UseFeeMarketDecorator = true
	ibctesting.DefaultTestingAppInit = GaiaAppIniter
	suite.coordinator = ibctesting.NewCoordinator(suite.T(), 1)
	OverrideSendMsgs(suite.coordinator.Chains, sdk.NewInt64Coin(sdk.DefaultBondDenom, LargeFeeAmount), LargeGasLimit)

	chain, ok := suite.coordinator.Chains[ibctesting.GetChainID(1)]
	suite.Require().True(ok, "chain not found")
	suite.chain = chain
	suite.chain.ProposedHeader.ProposerAddress = sdk.ConsAddress(suite.chain.Vals.Validators[0].Address)

	app, ok := chain.App.(*gaiaApp.GaiaApp)
	suite.Require().True(ok, "expected App to be GaiaApp")
	suite.app = app
}

func (suite *FeeMarketTestSuite) TestBaseFeeAdjustment() {
	// BaseFee is initially set to DefaultMinBaseGasPrice
	ctx := suite.chain.GetContext()

	baseFee, err := suite.app.FeeMarketKeeper.GetBaseGasPrice(ctx)
	suite.Require().NoError(err)
	suite.Require().Equal(feemarkettypes.DefaultMinBaseGasPrice, baseFee)

	// BaseFee can not be lower than DefaultMinBaseGasPrice, even after N empty blocks
	suite.coordinator.CommitNBlocks(suite.chain, 10)

	ctx = suite.chain.GetContext()
	baseFee, err = suite.app.FeeMarketKeeper.GetBaseGasPrice(ctx)
	suite.Require().NoError(err)
	suite.Require().Equal(feemarkettypes.DefaultMinBaseGasPrice, baseFee)

	// Send a large transaction to consume a lot of gas
	sender := suite.chain.SenderAccounts[0].SenderAccount.GetAddress()
	receiver := suite.chain.SenderAccounts[1].SenderAccount.GetAddress()
	amount := sdk.NewCoins(sdk.NewCoin("stake", math.NewInt(10)))

	msgs := make([]sdk.Msg, LargeMsgNumber)
	for i := 0; i < LargeMsgNumber; i++ {
		bankSendMsg := banktypes.NewMsgSend(sender, receiver, amount)
		msgs[i] = bankSendMsg
	}

	_, err = suite.chain.SendMsgs(msgs...)
	suite.Require().NoError(err)

	// Check that BaseFee has increased due to the large gas usage
	ctx = suite.chain.GetContext()
	baseFee, err = suite.app.FeeMarketKeeper.GetBaseGasPrice(ctx)
	suite.Require().NoError(err)
	suite.Require().True(baseFee.GT(feemarkettypes.DefaultMinBaseGasPrice))

	// BaseFee should drop to DefaultMinBaseGasPrice after N empty blocks
	suite.coordinator.CommitNBlocks(suite.chain, 10)

	ctx = suite.chain.GetContext()
	baseFee, err = suite.app.FeeMarketKeeper.GetBaseGasPrice(ctx)
	suite.Require().NoError(err)
	suite.Require().Equal(feemarkettypes.DefaultMinBaseGasPrice, baseFee)
}

// Without the check in x/feemarket, the chain halts after these messages, as EndBlock divides by zero.
func (suite *FeeMarketTestSuite) TestRefusesParamsThatHaltTheChain() {
	before, err := suite.app.FeeMarketKeeper.GetParams(suite.chain.GetContext())
	suite.Require().NoError(err)
	suite.Require().True(before.Enabled)

	noWindow, noUtilization, valid := before, before, before
	noWindow.Window = 0
	noUtilization.MaxBlockUtilization = 0
	valid.Window = before.Window + 1

	for _, tc := range []struct {
		name   string
		params feemarkettypes.Params
		err    string
	}{
		{"zero window", noWindow, "window cannot be zero"},
		{"zero max block utilization", noUtilization, "max block utilization cannot be zero"},
		{"valid", valid, ""},
	} {
		suite.Run(tc.name, func() {
			// as for a passed proposal
			msg := &feemarkettypes.MsgParams{
				Authority: authtypes.NewModuleAddress(govtypes.ModuleName).String(),
				Params:    tc.params,
			}
			ctx := suite.chain.GetContext()
			_, err := suite.app.MsgServiceRouter().Handler(msg)(ctx, msg)

			expected := before
			if tc.err == "" {
				suite.Require().NoError(err)
				expected = tc.params
			} else {
				suite.Require().ErrorContains(err, tc.err)
			}

			suite.Require().NotPanics(func() { suite.coordinator.CommitNBlocks(suite.chain, 2) })
			after, err := suite.app.FeeMarketKeeper.GetParams(suite.chain.GetContext())
			suite.Require().NoError(err)
			suite.Require().Equal(expected, after)
		})
	}
}
