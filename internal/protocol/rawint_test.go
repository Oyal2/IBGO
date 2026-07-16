package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// TestReframeRawInt_GoldenReqCurrentTime pins ReframeRawInt against an
// official capture: ibapi 10.45.1 EClient.reqCurrentTime() at
// serverVersion 201 (MIN_SERVER_VER_PROTOBUF), where the msgId becomes a
// raw 4-byte big-endian prefix while the field body stays legacy-encoded.
//
// Captured via a FakeConn harness over the official python client:
//
//	00000006 00000031 3100
//	 └len=6   └msgId=49 └"1\0" (version field)
func TestReframeRawInt_GoldenReqCurrentTime(t *testing.T) {
	want, err := hex.DecodeString("00000006000000313100")
	if err != nil {
		t.Fatalf("bad golden hex: %v", err)
	}

	got, err := ReframeRawInt(EncodeReqCurrentTime())
	if err != nil {
		t.Fatalf("ReframeRawInt error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("ReframeRawInt(EncodeReqCurrentTime())\n got:  %x\n want: %x", got, want)
	}
}

func TestReframeRawInt_Malformed(t *testing.T) {
	cases := []struct {
		name  string
		input []byte
	}{
		{"too short", []byte{0, 0}},
		{"length mismatch", []byte{0, 0, 0, 9, '4', '9', 0}},
		{"no NUL after msgId", []byte{0, 0, 0, 2, '4', '9'}},
		{"non-numeric msgId", []byte{0, 0, 0, 3, 'x', 'y', 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ReframeRawInt(tc.input); err == nil {
				t.Errorf("expected error for %q", tc.name)
			}
		})
	}
}

// TestFrameProto verifies the make_msg_proto byte layout by hand:
// [4-byte length][4-byte big-endian (msgId + 200)][protoBytes].
// FrameProto takes the RAW (non-offset) msgId and applies +200 itself.
func TestFrameProto(t *testing.T) {
	protoBytes := []byte{0x08, 0x01, 0x12, 0x03, 0x61, 0x62, 0x63} // arbitrary proto bytes

	got := FrameProto(MsgReqExecutions, protoBytes) // raw msgId 7 → wire 207

	want := []byte{
		0x00, 0x00, 0x00, 0x0b, // length = 4 + 7 = 11
		0x00, 0x00, 0x00, 0xcf, // msgId 7 + 200 = 207 = 0xcf
		0x08, 0x01, 0x12, 0x03, 0x61, 0x62, 0x63,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("FrameProto\n got:  %x\n want: %x", got, want)
	}
}

func TestFrameProto_EmptyBody(t *testing.T) {
	got := FrameProto(MsgReqGlobalCancel, nil) // raw 58 → wire 258 = 0x102
	want := []byte{
		0x00, 0x00, 0x00, 0x04,
		0x00, 0x00, 0x01, 0x02,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("FrameProto empty body\n got:  %x\n want: %x", got, want)
	}
}

func TestExtractMsgID_Legacy(t *testing.T) {
	// "49\x001\x00" — ascii msgId 49, then version field "1".
	payload := []byte{'4', '9', 0, '1', 0}
	id, body := ExtractMsgID(payload, false)
	if id != 49 {
		t.Errorf("msgId = %d, want 49", id)
	}
	if !bytes.Equal(body, []byte{'1', 0}) {
		t.Errorf("body = %x, want 3100", body)
	}
}

func TestExtractMsgID_RawInt(t *testing.T) {
	payload := []byte{0, 0, 0, 49, '1', 0}
	id, body := ExtractMsgID(payload, true)
	if id != 49 {
		t.Errorf("msgId = %d, want 49", id)
	}
	if !bytes.Equal(body, []byte{'1', 0}) {
		t.Errorf("body = %x, want 3100", body)
	}
}

func TestExtractMsgID_RawIntProtobufFlagged(t *testing.T) {
	// msgId 249 (= 49 + 200) with a raw protobuf body.
	payload := []byte{0, 0, 0, 249, 0x08, 0x01}
	id, body := ExtractMsgID(payload, true)
	if id != 249 {
		t.Errorf("msgId = %d, want 249", id)
	}
	if !bytes.Equal(body, []byte{0x08, 0x01}) {
		t.Errorf("body = %x, want 0801", body)
	}
}

func TestExtractMsgID_Malformed(t *testing.T) {
	// Raw-int payload shorter than 4 bytes.
	if id, body := ExtractMsgID([]byte{1, 2}, true); id != 0 || !bytes.Equal(body, []byte{1, 2}) {
		t.Errorf("short raw-int: id=%d body=%x", id, body)
	}
	// Legacy payload with no NUL.
	if id, body := ExtractMsgID([]byte("49"), false); id != 0 || !bytes.Equal(body, []byte("49")) {
		t.Errorf("legacy no NUL: id=%d body=%x", id, body)
	}
	// Legacy payload with non-numeric msgId.
	if id, _ := ExtractMsgID([]byte{'x', 0}, false); id != 0 {
		t.Errorf("legacy non-numeric: id=%d, want 0", id)
	}
}

// TestReframeRawInt_RoundTripsThroughExtract confirms the encode-side
// reframing and the decode-side extraction agree on the wire layout.
func TestReframeRawInt_RoundTripsThroughExtract(t *testing.T) {
	framed, err := ReframeRawInt(EncodeReqCurrentTime())
	if err != nil {
		t.Fatalf("ReframeRawInt error: %v", err)
	}
	// Strip the length prefix as the transport does.
	id, body := ExtractMsgID(framed[4:], true)
	if id != MsgReqCurrentTime {
		t.Errorf("msgId = %d, want %d", id, MsgReqCurrentTime)
	}
	if !bytes.Equal(body, []byte{'1', 0}) {
		t.Errorf("body = %x, want 3100", body)
	}
}
