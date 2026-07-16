package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the CONTRACT-DATA
// tier (205), mirroring the shapes used in the orders-tier golden battery
// (proto_encode_orders_test.go). Framed as struct.pack('!I', 4+len(body)) +
// struct.pack('!I', msgId+200) + body, exactly like the tier-201/203/204
// goldens.
//
// Capture harness (scratchpad): golden_capture_contractdata_proto.py —
// calls client_utils.createContractDataRequestProto directly (a pure
// serializer, no FakeConn needed) and serializes with the default
// (non-deterministic) marshaler, matching what sendMsgProtoBuf does on the
// wire.
func TestGoldenProto_ContractData(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqContractDetails_simple_stock",
			golden: "00000021000000d108011219080012044141504c1a0353544b4205534d4152545203555344",
			got: func() ([]byte, error) {
				return EncodeReqContractDetailsProto(1,
					contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"})
			},
		},
		{
			name:   "reqContractDetails_by_conid",
			golden: "00000013000000d10802120b08fe9a104205534d415254",
			got: func() ([]byte, error) {
				return EncodeReqContractDetailsProto(2,
					contract.Contract{ConID: 265598, Exchange: "SMART"})
			},
		},
		{
			name:   "reqContractDetails_option",
			golden: "00000046000000d10807123e080012044141504c1a034f5054220832303235303632302900000000000069403201433900000000000059404205534d415254520355534462044141504c",
			got: func() ([]byte, error) {
				return EncodeReqContractDetailsProto(7,
					contract.Contract{
						Symbol: "AAPL", SecType: "OPT", Exchange: "SMART", Currency: "USD",
						LastTradeDateOrContractMonth: "20250620", Strike: 200.0, Right: "C",
						Multiplier: "100", TradingClass: "AAPL",
					})
			},
		},
		{
			name:   "reqContractDetails_full",
			golden: "00000052000000d1082a124a08b960120349424d1a0353544b4205534d4152544a044e59534552035553445a0349424d620349424d6a044953494e720c55533435393230303130313482010749535355455231900101",
			got: func() ([]byte, error) {
				return EncodeReqContractDetailsProto(42,
					contract.Contract{
						ConID: 12345, Symbol: "IBM", SecType: "STK", Exchange: "SMART",
						PrimaryExchange: "NYSE", Currency: "USD", LocalSymbol: "IBM",
						TradingClass: "IBM", IncludeExpired: true, SecIDType: "ISIN",
						SecID: "US4592001014", IssuerID: "ISSUER1",
					})
			},
		},
		{
			// reqId == UNSET_INTEGER (math.MaxInt32): isValidIntValue is
			// false, so reqId is omitted from the wire entirely.
			name:   "reqContractDetails_no_reqid",
			golden: "0000001f000000d11219080012044d5346541a0353544b4205534d4152545203555344",
			got: func() ([]byte, error) {
				return EncodeReqContractDetailsProto(2147483647,
					contract.Contract{Symbol: "MSFT", SecType: "STK", Exchange: "SMART", Currency: "USD"})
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
