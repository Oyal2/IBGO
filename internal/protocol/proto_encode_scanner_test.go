package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/scanner"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the SCANNER /
// FUNDAMENTAL DATA / PnL-family requests (tier 210). Framed as
// struct.pack('!I', 4+len(body)) + struct.pack('!I', msgId+200) + body,
// exactly like the orders/accounts/news goldens.
//
// Capture harness (scratchpad): golden_capture_scanner_proto.py — calls
// client_utils.createScannerParametersRequestProto /
// createScannerSubscriptionRequestProto / createCancelScannerSubscriptionProto
// / createFundamentalsDataRequestProto / createCancelFundamentalsDataProto /
// createPnLRequestProto / createCancelPnLProto / createPnLSingleRequestProto
// / createCancelPnLSingleProto directly (pure serializers, no FakeConn
// needed) and serializes with the default (non-deterministic) marshaler,
// matching what sendMsgProtoBuf does on the wire.
func TestGoldenProto_Scanner(t *testing.T) {
	fullSub := scanner.Subscription{
		NumberOfRows:             50,
		Instrument:               "STK",
		LocationCode:             "STK.US.MAJOR",
		ScanCode:                 "TOP_PERC_GAIN",
		AbovePrice:               5.0,
		BelowPrice:               500.0,
		AboveVolume:              1000000,
		MarketCapAbove:           1000000.0,
		MarketCapBelow:           500000000.0,
		MoodyRatingAbove:         "A",
		MoodyRatingBelow:         "AAA",
		SPRatingAbove:            "A",
		SPRatingBelow:            "AAA",
		MaturityDateAbove:        "20250101",
		MaturityDateBelow:        "20301231",
		CouponRateAbove:          1.5,
		CouponRateBelow:          5.5,
		ExcludeConvertible:       true,
		AverageOptionVolumeAbove: 500,
		ScannerSettingPairs:      "Annual,true",
		StockTypeFilter:          "ALL",
	}

	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqScannerParameters",
			golden: "00000004000000e0",
			got: func() ([]byte, error) {
				return EncodeReqScannerParametersProto()
			},
		},
		{
			name: "reqScannerSubscription_minimal",
			golden: "00000035000000de083d122d08ffffffffffffffffff01120353544b1a0c53544b2e5553" +
				"2e4d414a4f52220d544f505f504552435f4741494e",
			got: func() ([]byte, error) {
				sub := scanner.Subscription{
					Instrument:   "STK",
					LocationCode: "STK.US.MAJOR",
					ScanCode:     "TOP_PERC_GAIN",
				}
				return EncodeReqScannerSubscriptionProto(61, sub)
			},
		},
		{
			name: "reqScannerSubscription_full",
			golden: "000000a8000000de083e129f010832120353544b1a0c53544b2e55532e4d414a4f5222" +
				"0d544f505f504552435f4741494e290000000000001440310000000000407f4038c0843d41" +
				"0000000080842e41490000000065cdbd415201415a034141416201416a03414141720832303" +
				"235303130317a0832303330313233318101000000000000f83f89010000000000001640900" +
				"1019801f403a2010b416e6e75616c2c74727565aa0103414c4c",
			got: func() ([]byte, error) {
				return EncodeReqScannerSubscriptionProto(62, fullSub)
			},
		},
		{
			name:   "cancelScannerSubscription",
			golden: "00000006000000df083d",
			got: func() ([]byte, error) {
				return EncodeCancelScannerSubscriptionProto(61)
			},
		},
		{
			name: "reqFundamentalData",
			golden: "00000042000000fc08f503122908fe9a1012044141504c1a0353544b4205534d4152544a" +
				"064e415344415152035553445a044141504c1a0e5265706f7274536e617073686f74",
			got: func() ([]byte, error) {
				con := contract.Contract{
					ConID: 265598, Symbol: "AAPL", SecType: "STK", Exchange: "SMART",
					PrimaryExchange: "NASDAQ", Currency: "USD", LocalSymbol: "AAPL",
				}
				return EncodeReqFundamentalDataProto(501, con, "ReportSnapshot")
			},
		},
		{
			name:   "cancelFundamentalData",
			golden: "00000007000000fd08f503",
			got: func() ([]byte, error) {
				return EncodeCancelFundamentalDataProto(501)
			},
		},
		{
			name:   "reqPnL",
			golden: "0000001000000124081112084455313233343536",
			got: func() ([]byte, error) {
				return EncodeReqPnLProto(17, "DU123456", "")
			},
		},
		{
			name:   "reqPnL_model",
			golden: "00000018000001240812120844553132333435361a066d6f64656c31",
			got: func() ([]byte, error) {
				return EncodeReqPnLProto(18, "DU123456", "model1")
			},
		},
		{
			name:   "cancelPnL",
			golden: "00000006000001250811",
			got: func() ([]byte, error) {
				return EncodeCancelPnLProto(17)
			},
		},
		{
			name:   "reqPnLSingle",
			golden: "000000130000012608131208445531323334353620fa40",
			got: func() ([]byte, error) {
				return EncodeReqPnLSingleProto(19, "DU123456", "", 8314)
			},
		},
		{
			name:   "cancelPnLSingle",
			golden: "00000006000001270813",
			got: func() ([]byte, error) {
				return EncodeCancelPnLSingleProto(19)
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
