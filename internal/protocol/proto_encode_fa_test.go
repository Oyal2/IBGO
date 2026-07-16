package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the FA/exercise/calc
// family (tier 211, MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_1). Framed as
// struct.pack('!I', 4+len(body)) + struct.pack('!I', msgId+200) + body.
//
// Capture harness (scratchpad): golden_capture_fa_proto.py — calls
// client_utils.createFARequestProto / createFAReplaceProto /
// createExerciseOptionsRequestProto /
// createCalculateImpliedVolatilityRequestProto /
// createCancelCalculateImpliedVolatilityProto /
// createCalculateOptionPriceRequestProto /
// createCancelCalculateOptionPriceProto directly.
func TestGoldenProto_FA(t *testing.T) {
	exOptContract1 := contract.Contract{
		ConID: 265598, Symbol: "AAPL", SecType: "OPT",
		LastTradeDateOrContractMonth: "20250620", Strike: 150.0, Right: "C",
		Multiplier: "100", Exchange: "SMART", Currency: "USD",
		LocalSymbol: "AAPL  250620C00150000", TradingClass: "AAPL",
	}
	exOptContract2 := contract.Contract{
		ConID: 265599, Symbol: "TSLA", SecType: "OPT",
		LastTradeDateOrContractMonth: "20250718", Strike: 250.0, Right: "P",
		Multiplier: "100", Exchange: "SMART", Currency: "USD",
		LocalSymbol: "TSLA  250718P00250000", TradingClass: "TSLA",
	}
	calcContract := contract.Contract{
		ConID: 265598, Symbol: "AAPL", SecType: "OPT",
		LastTradeDateOrContractMonth: "20250620", Strike: 150.0, Right: "C",
		Multiplier: "100", Exchange: "SMART", PrimaryExchange: "NASDAQ",
		Currency: "USD", LocalSymbol: "AAPL  250620C00150000", TradingClass: "AAPL",
	}

	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqFA_groups",
			golden: "00000006000000da0801",
			got:    func() ([]byte, error) { return EncodeReqFAProto(1) },
		},
		{
			name:   "reqFA_aliases",
			golden: "00000006000000da0803",
			got:    func() ([]byte, error) { return EncodeReqFAProto(3) },
		},
		{
			name:   "replaceFA",
			golden: "0000001b000000db080510011a113c786d6c3e67726f7570733c2f786d6c3e",
			got:    func() ([]byte, error) { return EncodeReplaceFAProto(5, 1, "<xml>groups</xml>") },
		},
		{
			name:   "replaceFA_empty_xml",
			golden: "00000008000000db08061003",
			got:    func() ([]byte, error) { return EncodeReplaceFAProto(6, 3, "") },
		},
		{
			name:   "exerciseOptions_min",
			golden: "0000006c000000dd080a125708fe9a1012044141504c1a034f505422083230323530363230290000000000c062403201433900000000000059404205534d41525452035553445a154141504c202032353036323043303031353030303062044141504c180120052a0755313233343536",
			got: func() ([]byte, error) {
				return EncodeExerciseOptionsProto(10, exOptContract1, 1, 5, "U123456", false, "", "", false)
			},
		},
		{
			name:   "exerciseOptions_full",
			golden: "0000008a000000dd080b125708ff9a10120454534c411a034f505422083230323530373138290000000000406f403201503900000000000059404205534d41525452035553445a1554534c412020323530373138503030323530303030620454534c41180220032a075536353433323130013a1132303235303130312d31303a30303a3030420543555354314801",
			got: func() ([]byte, error) {
				return EncodeExerciseOptionsProto(11, exOptContract2, 2, 3, "U654321", true, "20250101-10:00:00", "CUST1", true)
			},
		},
		{
			name:   "calcImpliedVolat",
			golden: "00000079000000fe0814125f08fe9a1012044141504c1a034f505422083230323530363230290000000000c062403201433900000000000059404205534d4152544a064e415344415152035553445a154141504c202032353036323043303031353030303062044141504c190000000000001640210000000000c86240",
			got: func() ([]byte, error) {
				return EncodeReqCalcImpliedVolatilityProto(20, calcContract, 5.5, 150.25)
			},
		},
		{
			name:   "calcImpliedVolat_zero",
			golden: "00000079000000fe0815125f08fe9a1012044141504c1a034f505422083230323530363230290000000000c062403201433900000000000059404205534d4152544a064e415344415152035553445a154141504c202032353036323043303031353030303062044141504c190000000000000000210000000000000000",
			got: func() ([]byte, error) {
				return EncodeReqCalcImpliedVolatilityProto(21, calcContract, 0.0, 0.0)
			},
		},
		{
			name:   "cancelCalcImpliedVolat",
			golden: "00000006000001000814",
			got:    func() ([]byte, error) { return EncodeCancelCalcImpliedVolatilityProto(20) },
		},
		{
			name:   "calcOptionPrice",
			golden: "00000079000000ff081e125f08fe9a1012044141504c1a034f505422083230323530363230290000000000c062403201433900000000000059404205534d4152544a064e415344415152035553445a154141504c202032353036323043303031353030303062044141504c19666666666666d63f210000000000c86240",
			got: func() ([]byte, error) {
				return EncodeReqCalcOptionPriceProto(30, calcContract, 0.35, 150.25)
			},
		},
		{
			name:   "cancelCalcOptionPrice",
			golden: "0000000600000101081e",
			got:    func() ([]byte, error) { return EncodeCancelCalcOptionPriceProto(30) },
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
