package integration

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	ratelimittypes "github.com/cosmos/ibc-apps/modules/rate-limiting/v10/types"
	transfertypes "github.com/cosmos/ibc-go/v10/modules/apps/transfer/types"
	clienttypes "github.com/cosmos/ibc-go/v10/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v10/modules/core/04-channel/types"
	ibctesting "github.com/cosmos/ibc-go/v10/testing"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/cosmos/gaia/v29/ante"
	gaiaApp "github.com/cosmos/gaia/v29/app"
)

// ForwardRateLimitTestSuite checks that the packets which the packet-forward
// middleware sends go through the middlewares of the transfer stack. Tokens go
// from chain A through the hub to chain B.
type ForwardRateLimitTestSuite struct {
	suite.Suite

	hub     *ibctesting.TestChain
	hubApp  *gaiaApp.GaiaApp
	fromA   *ibctesting.Path
	toB     *ibctesting.Path
	voucher string

	useFeeMarketDecorator bool
}

func TestForwardRateLimitTestSuite(t *testing.T) {
	suite.Run(t, new(ForwardRateLimitTestSuite))
}

func (s *ForwardRateLimitTestSuite) SetupSuite() {
	s.useFeeMarketDecorator = ante.UseFeeMarketDecorator
}

func (s *ForwardRateLimitTestSuite) TearDownSuite() {
	ante.UseFeeMarketDecorator = s.useFeeMarketDecorator
}

func (s *ForwardRateLimitTestSuite) SetupTest() {
	// The feemarket ante decorator rejects the zero-fee txs sent by ibctesting.
	ante.UseFeeMarketDecorator = false

	ibctesting.DefaultTestingAppInit = GaiaAppIniter
	coordinator := ibctesting.NewCoordinator(s.T(), 3)
	chainA := coordinator.GetChain(ibctesting.GetChainID(1))
	s.hub = coordinator.GetChain(ibctesting.GetChainID(2))
	chainB := coordinator.GetChain(ibctesting.GetChainID(3))

	hubApp, ok := s.hub.App.(*gaiaApp.GaiaApp)
	s.Require().True(ok, "expected App to be GaiaApp")
	s.hubApp = hubApp

	s.fromA = ibctesting.NewTransferPath(chainA, s.hub)
	s.fromA.Setup()
	s.toB = ibctesting.NewTransferPath(s.hub, chainB)
	s.toB.Setup()

	received := s.fromA.EndpointB
	s.voucher = transfertypes.NewDenom(
		sdk.DefaultBondDenom,
		transfertypes.NewHop(received.ChannelConfig.PortID, received.ChannelID),
	).IBCDenom()

	// At most 100 may leave the hub for chain B.
	s.hubApp.RatelimitKeeper.SetRateLimit(s.hub.GetContext(), ratelimittypes.RateLimit{
		Path: &ratelimittypes.Path{
			Denom:             s.voucher,
			ChannelOrClientId: s.toB.EndpointA.ChannelID,
		},
		Quota: &ratelimittypes.Quota{
			MaxPercentSend: math.NewInt(10),
			MaxPercentRecv: math.NewInt(10),
			DurationHours:  24,
		},
		Flow: &ratelimittypes.Flow{
			Inflow:       math.ZeroInt(),
			Outflow:      math.ZeroInt(),
			ChannelValue: math.NewInt(1000),
		},
	})
}

// forward sends tokens from chain A to the hub, with a memo to forward them to
// chain B. It returns the packets that the hub sent.
func (s *ForwardRateLimitTestSuite) forward(amount int64) []channeltypes.Packet {
	s.T().Helper()
	source := s.fromA.EndpointA
	receiver := s.toB.EndpointB.Chain.SenderAccount.GetAddress().String()
	memo := fmt.Sprintf(`{"forward":{"receiver":%q,"port":%q,"channel":%q}}`,
		receiver, s.toB.EndpointA.ChannelConfig.PortID, s.toB.EndpointA.ChannelID)
	msg := transfertypes.NewMsgTransfer(
		source.ChannelConfig.PortID,
		source.ChannelID,
		sdk.NewInt64Coin(sdk.DefaultBondDenom, amount),
		source.Chain.SenderAccount.GetAddress().String(),
		s.hub.SenderAccount.GetAddress().String(),
		clienttypes.ZeroHeight(),
		source.Chain.GetTimeoutTimestamp(),
		memo,
	)
	res, err := source.Chain.SendMsgs(msg)
	s.Require().NoError(err)
	packet, err := ibctesting.ParseV1PacketFromEvents(res.Events)
	s.Require().NoError(err)

	s.Require().NoError(s.fromA.EndpointB.UpdateClient())
	res, err = s.fromA.EndpointB.RecvPacketWithResult(packet)
	s.Require().NoError(err)
	sent, err := ibctesting.ParseIBCV1Packets(channeltypes.EventTypeSendPacket, res.Events)
	if err != nil {
		// The hub refused to forward the tokens: it acknowledges the packet with
		// an error, which returns them to chain A.
		bz, err := ibctesting.ParseAckFromEvents(res.Events)
		s.Require().NoError(err)
		var ack channeltypes.Acknowledgement
		s.Require().NoError(transfertypes.ModuleCdc.UnmarshalJSON(bz, &ack))
		s.Require().False(ack.Success())
	}
	return sent
}

func (s *ForwardRateLimitTestSuite) outflow() int64 {
	limit, found := s.hubApp.RatelimitKeeper.GetRateLimit(s.hub.GetContext(), s.voucher, s.toB.EndpointA.ChannelID)
	s.Require().True(found)
	return limit.Flow.Outflow.Int64()
}

func (s *ForwardRateLimitTestSuite) TestForwardedPacketsCountTowardsQuota() {
	s.Require().Len(s.forward(60), 1)
	s.Require().Equal(int64(60), s.outflow())

	s.Require().Empty(s.forward(41), "forwarded more than the quota")
	s.Require().Equal(int64(60), s.outflow())

	s.Require().Len(s.forward(40), 1)
	s.Require().Equal(int64(100), s.outflow())
}

// The rate limit module takes a packet off the quota when it was not received.
// It only does so for packets that it counted.
func (s *ForwardRateLimitTestSuite) TestForwardedPacketRefusedByReceiverIsNotCounted() {
	chainB := s.toB.EndpointB.Chain
	app, ok := chainB.App.(*gaiaApp.GaiaApp)
	s.Require().True(ok, "expected App to be GaiaApp")
	app.TransferKeeper.SetParams(chainB.GetContext(), transfertypes.NewParams(true, false))

	packets := s.forward(60)
	s.Require().Len(packets, 1)
	s.Require().Equal(int64(60), s.outflow())

	s.Require().NoError(s.toB.RelayPacket(packets[0]))
	s.Require().Equal(int64(0), s.outflow())
}
