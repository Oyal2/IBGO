package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the MARKET-DATA-family
// requests (tier 206). Framed as struct.pack('!I', 4+len(body)) +
// struct.pack('!I', msgId+200) + body, exactly like the tier-201/203/204
// goldens.
//
// Capture harness (scratchpad): golden_capture_marketdata_proto.py — calls
// client_utils.createMarketDataRequestProto / createMarketDepthRequestProto
// / createMarketDataTypeRequestProto / createCancelMarketDataProto /
// createCancelMarketDepthProto directly (pure serializers, no FakeConn
// needed) and serializes with the default (non-deterministic) marshaler,
// matching what sendMsgProtoBuf does on the wire.
func TestGoldenProto_MarketData(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqMktData_basic",
			golden: "00000021000000c908011219080012044141504c1a0353544b4205534d4152545203555344",
			got: func() ([]byte, error) {
				return EncodeReqMarketDataProto(1, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "", "", false, false)
			},
		},
		{
			name:   "reqMktData_generic_snapshot",
			golden: "00000038000000c90807122308fe9a1012044141504c1a0353544b4205534d4152544a064e415344415152035553441a073233332c32333620012801",
			got: func() ([]byte, error) {
				return EncodeReqMarketDataProto(7, 265598, "AAPL", "STK", "", 0, "", "", "SMART", "NASDAQ", "USD", "", "", "233,236", true, true)
			},
		},
		{
			name:   "reqMktData_full_contract",
			golden: "00000068000000c9082a1255080012044141504c1a034f505422083230323530363230290000000000c062403201433900000000000059404205534d41525452035553445a154141504c202032353036323043303031353030303062044141504c1a096d646f66662c323932",
			got: func() ([]byte, error) {
				return EncodeReqMarketDataProto(42, 0, "AAPL", "OPT", "20250620", 150.0, "C", "100", "SMART", "", "USD", "AAPL  250620C00150000", "AAPL", "mdoff,292", false, false)
			},
		},
		{
			name:   "cancelMktData",
			golden: "00000006000000ca0807",
			got: func() ([]byte, error) {
				return EncodeCancelMarketDataProto(7)
			},
		},
		{
			name:   "reqMktDepth_basic",
			golden: "00000024000000d2080a121a080012044141504c1a0353544b42064e415344415152035553441805",
			got: func() ([]byte, error) {
				return EncodeReqMktDepthProto(10, 0, "AAPL", "STK", "", 0, "", "", "NASDAQ", "", "USD", "", "", 5, false)
			},
		},
		{
			name:   "reqMktDepth_smart",
			golden: "0000002f000000d2080b122308fe9a1012044141504c1a0353544b4205534d4152544a064e4153444151520355534418142001",
			got: func() ([]byte, error) {
				return EncodeReqMktDepthProto(11, 265598, "AAPL", "STK", "", 0, "", "", "SMART", "NASDAQ", "USD", "", "", 20, true)
			},
		},
		{
			name:   "cancelMktDepth_notSmart",
			golden: "00000006000000d3080a",
			got: func() ([]byte, error) {
				return EncodeCancelMktDepthProto(10, false)
			},
		},
		{
			name:   "cancelMktDepth_smart",
			golden: "00000008000000d3080b1001",
			got: func() ([]byte, error) {
				return EncodeCancelMktDepthProto(11, true)
			},
		},
		{
			name:   "reqMarketDataType_live",
			golden: "00000006000001030801",
			got: func() ([]byte, error) {
				return EncodeReqMarketDataTypeProto(1)
			},
		},
		{
			name:   "reqMarketDataType_delayed",
			golden: "00000006000001030803",
			got: func() ([]byte, error) {
				return EncodeReqMarketDataTypeProto(3)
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
				t.Errorf("byte mismatch:\n got:  %x\n want: %x", got, want)
			}
		})
	}
}
