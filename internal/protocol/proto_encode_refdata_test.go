package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the reference-data
// family (tier 212, MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_2). Framed as
// struct.pack('!I', 4+len(body)) + struct.pack('!I', msgId+200) + body.
//
// Capture harness (scratchpad): golden_capture_refdata_proto.py — calls
// client_utils.createSecDefOptParamsRequestProto /
// createSoftDollarTiersRequestProto / createFamilyCodesRequestProto /
// createMatchingSymbolsRequestProto / createSmartComponentsRequestProto /
// createMarketRuleRequestProto / createUserInfoRequestProto directly.
func TestGoldenProto_Refdata(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqSecDefOptParams",
			golden: "0000001500000116082812044141504c220353544b28fe9a10",
			got: func() ([]byte, error) {
				return EncodeReqSecDefOptParamsProto(40, "AAPL", "", "STK", 265598)
			},
		},
		{
			name:   "reqSecDefOptParams_fut",
			golden: "00000016000001160829120245531a03434d4522034655542800",
			got: func() ([]byte, error) {
				return EncodeReqSecDefOptParamsProto(41, "ES", "CME", "FUT", 0)
			},
		},
		{
			name:   "reqSoftDollarTiers",
			golden: "00000006000001170832",
			got:    func() ([]byte, error) { return EncodeReqSoftDollarTiersProto(50) },
		},
		{
			name:   "reqFamilyCodes",
			golden: "0000000400000118",
			got:    func() ([]byte, error) { return EncodeReqFamilyCodesProto() },
		},
		{
			name:   "reqMatchingSymbols",
			golden: "0000000b00000119083c1203414150",
			got:    func() ([]byte, error) { return EncodeReqMatchingSymbolsProto(60, "AAP") },
		},
		{
			name:   "reqSmartComponents",
			golden: "0000000a0000011b084612026136",
			got:    func() ([]byte, error) { return EncodeReqSmartComponentsProto(70, "a6") },
		},
		{
			name:   "reqMarketRule",
			golden: "0000000600000123081a",
			got:    func() ([]byte, error) { return EncodeReqMarketRuleProto(26) },
		},
		{
			name:   "reqUserInfo",
			golden: "00000006000001300850",
			got:    func() ([]byte, error) { return EncodeReqUserInfoProto(80) },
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
