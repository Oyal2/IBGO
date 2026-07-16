package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) at a negotiated
// serverVersion of 201 (MIN_SERVER_VER_PROTOBUF). Each hex string is the
// complete framed message the official client writes via
// sendMsgProtoBuf(OUT.REQ_EXECUTIONS + PROTOBUF_MSG_ID, ...): a 4-byte
// big-endian length prefix, a 4-byte big-endian (msgId+200) = 207, then the
// serialized ExecutionRequest protobuf. IBGO's proto encoder must be
// byte-identical.
//
// Capture harness (scratchpad): createExecutionRequestProto(reqId, filter)
// .SerializeToString(), framed as struct.pack('!I', 4+len) + pack('!I', 207).
//
// Protobuf serialization is deterministic in tag order for both the Python
// and Go runtimes (no map fields here), so byte parity holds directly — no
// semantic-equality fallback was needed.
func TestGoldenProto_ReqExecutions(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			// c.reqExecutions(1, ExecutionFilter()) — empty filter still
			// emits clientId=0 (isValidIntValue(0) is true), so the body is
			// reqId=1, executionFilter{clientId=0}.
			name:   "reqExecutions_201_empty",
			golden: "0000000a000000cf080112020800",
			got: func() ([]byte, error) {
				return EncodeReqExecutionsProto(1, 0, "", "", "", "", "", "", 0, nil)
			},
		},
		{
			// Populated filter: clientId=5, acctCode=DU123,
			// time=20250101-09:30:00, symbol=AAPL, secType=STK,
			// exchange=SMART, side=BUY, lastNDays=5,
			// specificDates=[20250101,20250102].
			name:   "reqExecutions_201_full",
			golden: "00000047000000cf0801123f0805120544553132331a1132303235303130312d30393a33303a303022044141504c2a0353544b3205534d4152543a0342555940054a08f5fbd309f6fbd309",
			got: func() ([]byte, error) {
				return EncodeReqExecutionsProto(1, 5, "DU123", "20250101-09:30:00",
					"AAPL", "STK", "SMART", "BUY", 5, []int{20250101, 20250102})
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
