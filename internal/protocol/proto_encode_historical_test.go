package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the HISTORICAL-DATA
// family requests. Framed as struct.pack('!I', 4+len(body)) +
// struct.pack('!I', msgId+200) + body, exactly like the tier-201/203/204/205
// goldens.
//
// Capture harness (scratchpad): golden_capture_historical_proto.py — calls
// client_utils.createHistoricalDataRequestProto /
// createCancelHistoricalDataProto / createRealTimeBarsRequestProto /
// createCancelRealTimeBarsProto / createHeadTimestampRequestProto /
// createCancelHeadTimestampProto / createHistogramDataRequestProto /
// createCancelHistogramDataProto / createHistoricalTicksRequestProto /
// createTickByTickRequestProto / createCancelTickByTickProto directly (pure
// serializers, no FakeConn needed) and serializes with the default
// (non-deterministic) marshaler, matching what sendMsgProtoBuf does on the
// wire. None of these requests populate their optional TagValueList->map
// field (chartOptions/realTimeBarsOptions/miscOptions), so map key ordering
// never enters into byte parity here — plain proto.Marshal suffices.
func TestGoldenProto_Historical(t *testing.T) {
	aapl := contract.Contract{ConID: 265598, Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"}

	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqHistoricalData_noKeepUpToDate",
			golden: "00000061000000dc0801122308fe9a1012044141504c1a0353544b4205534d4152544a064e415344415152035553441a1c32303235303730312031323a30303a30302055532f4561737465726e220531206d696e2a0331204430013a065452414445534001",
			got: func() ([]byte, error) {
				c := contract.Contract{ConID: 265598, Symbol: "AAPL", SecType: "STK", Exchange: "SMART", PrimaryExchange: "NASDAQ", Currency: "USD"}
				return EncodeReqHistoricalDataProto(1, c, "20250701 12:00:00 US/Eastern", "1 D", "1 min", "TRADES", true, 1, false)
			},
		},
		{
			name:   "reqHistoricalData_keepUpToDate",
			golden: "0000003f000000dc0802121c080012034555521a04434153484208494445414c50524f5203555344220635206d696e732a033120573a084d4944504f494e5440024801",
			got: func() ([]byte, error) {
				c := contract.Contract{Symbol: "EUR", SecType: "CASH", Exchange: "IDEALPRO", Currency: "USD"}
				return EncodeReqHistoricalDataProto(2, c, "", "1 W", "5 mins", "MIDPOINT", false, 2, true)
			},
		},
		{
			name:   "cancelHistoricalData",
			golden: "00000006000000e10801",
			got: func() ([]byte, error) {
				return EncodeCancelHistoricalDataProto(1)
			},
		},
		{
			name:   "reqRealTimeBars",
			golden: "0000002f000000fa0803121b08fe9a1012044141504c1a0353544b4205534d4152545203555344180522065452414445532801",
			got: func() ([]byte, error) {
				return EncodeReqRealTimeBarsProto(3, aapl, 5, "TRADES", true)
			},
		},
		{
			name:   "cancelRealTimeBars",
			golden: "00000006000000fb0803",
			got: func() ([]byte, error) {
				return EncodeCancelRealTimeBarsProto(3)
			},
		},
		{
			name:   "reqHeadTimestamp",
			golden: "0000002f0000011f0804121b08fe9a1012044141504c1a0353544b4205534d4152545203555344180122065452414445532801",
			got: func() ([]byte, error) {
				return EncodeReqHeadTimestampProto(4, aapl, "TRADES", true, 1)
			},
		},
		{
			name:   "cancelHeadTimestamp",
			golden: "00000006000001220804",
			got: func() ([]byte, error) {
				return EncodeCancelHeadTimestampProto(4)
			},
		},
		{
			name:   "reqHistogramData",
			golden: "0000002d000001200805121b08fe9a1012044141504c1a0353544b4205534d415254520355534418012206332064617973",
			got: func() ([]byte, error) {
				return EncodeReqHistogramDataProto(5, aapl, true, "3 days")
			},
		},
		{
			name:   "cancelHistogramData",
			golden: "00000006000001210805",
			got: func() ([]byte, error) {
				return EncodeCancelHistogramDataProto(5)
			},
		},
		{
			name:   "reqHistoricalTicks_trades",
			golden: "0000004d000001280806121b08fe9a1012044141504c1a0353544b4205534d41525452035553441a1c32303235303730312030393a33303a30302055532f4561737465726e286432065452414445533801",
			got: func() ([]byte, error) {
				return EncodeReqHistoricalTicksProto(6, aapl, "20250701 09:30:00 US/Eastern", "", 100, "TRADES", true, false)
			},
		},
		{
			name:   "reqHistoricalTicks_bidask_ignoreSize",
			golden: "0000004f000001280807121b08fe9a1012044141504c1a0353544b4205534d4152545203555344221c32303235303730312031363a30303a30302055532f4561737465726e28f40332074249445f41534b4001",
			got: func() ([]byte, error) {
				return EncodeReqHistoricalTicksProto(7, aapl, "", "20250701 16:00:00 US/Eastern", 500, "BID_ASK", false, true)
			},
		},
		{
			name:   "reqTickByTickData_Last",
			golden: "0000002b000001290808121b08fe9a1012044141504c1a0353544b4205534d41525452035553441a044c6173742000",
			got: func() ([]byte, error) {
				return EncodeReqTickByTickDataProto(8, aapl, "Last", 0, false)
			},
		},
		{
			name:   "reqTickByTickData_AllLast",
			golden: "00000030000001290809121b08fe9a1012044141504c1a0353544b4205534d41525452035553441a07416c6c4c61737420052801",
			got: func() ([]byte, error) {
				return EncodeReqTickByTickDataProto(9, aapl, "AllLast", 5, true)
			},
		},
		{
			name:   "reqTickByTickData_BidAsk",
			golden: "0000002f00000129080a121b08fe9a1012044141504c1a0353544b4205534d41525452035553441a0642696441736b20002801",
			got: func() ([]byte, error) {
				return EncodeReqTickByTickDataProto(10, aapl, "BidAsk", 0, true)
			},
		},
		{
			name:   "reqTickByTickData_MidPoint",
			golden: "0000002f00000129080b121b08fe9a1012044141504c1a0353544b4205534d41525452035553441a084d6964506f696e742000",
			got: func() ([]byte, error) {
				return EncodeReqTickByTickDataProto(11, aapl, "MidPoint", 0, false)
			},
		},
		{
			name:   "cancelTickByTickData",
			golden: "000000060000012a0808",
			got: func() ([]byte, error) {
				return EncodeCancelTickByTickDataProto(8)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, err := hex.DecodeString(tc.golden)
			if err != nil {
				t.Fatalf("bad golden hex: %v", err)
			}
			got, err := tc.got()
			if err != nil {
				t.Fatalf("encode error: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("proto wire bytes differ from official client:\n want %x\n  got %x", want, got)
			}
		})
	}
}
