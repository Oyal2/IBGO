package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the
// session/handshake/display-group family (tier 213,
// MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_3). Framed as
// struct.pack('!I', 4+len(body)) + struct.pack('!I', msgId+200) + body.
//
// Capture harness (scratchpad): golden_capture_session_proto.py — calls
// client_utils.createIdsRequestProto / createCurrentTimeRequestProto /
// createCurrentTimeInMillisRequestProto / createStartApiRequestProto /
// createSetServerLogLevelRequestProto / createVerifyRequestProto /
// createVerifyMessageRequestProto / createQueryDisplayGroupsRequestProto /
// createSubscribeToGroupEventsRequestProto /
// createUpdateDisplayGroupRequestProto /
// createUnsubscribeFromGroupEventsRequestProto /
// createMarketDepthExchangesRequestProto directly.
//
// startApi_zero (clientId=0) proves isValidIntValue(0) == true: the golden
// carries an explicit clientId=0 field (0800), not an absent one — 0 is a
// real client ID, matching EncodeStartApiProto's isValidIntValue gate.
func TestGoldenProto_Session(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqIds",
			golden: "00000006000000d00801",
			got:    func() ([]byte, error) { return EncodeReqIDsProto(1) },
		},
		{
			name:   "reqCurrentTime",
			golden: "00000004000000f9",
			got:    func() ([]byte, error) { return EncodeReqCurrentTimeProto() },
		},
		{
			name:   "reqCurrentTimeInMillis",
			golden: "0000000400000131",
			got:    func() ([]byte, error) { return EncodeReqCurrentTimeInMillisProto() },
		},
		{
			name:   "startApi",
			golden: "0000000e0000010f08051206636170737472",
			got:    func() ([]byte, error) { return EncodeStartApiProto(5, "capstr") },
		},
		{
			name:   "startApi_zero",
			golden: "000000060000010f0800",
			got:    func() ([]byte, error) { return EncodeStartApiProto(0, "") },
		},
		{
			name:   "setServerLogLevel",
			golden: "00000006000000d60803",
			got:    func() ([]byte, error) { return EncodeSetServerLogLevelProto(3) },
		},
		{
			name:   "verifyRequest",
			golden: "00000010000001090a075457535f415049120131",
			got:    func() ([]byte, error) { return EncodeVerifyRequestProto("TWS_API", "1") },
		},
		{
			name:   "verifyMessage",
			golden: "000000130000010a0a0d736f6d652d6170692d64617461",
			got:    func() ([]byte, error) { return EncodeVerifyMessageProto("some-api-data") },
		},
		{
			name:   "queryDisplayGroups",
			golden: "000000060000010b085a",
			got:    func() ([]byte, error) { return EncodeQueryDisplayGroupsProto(90) },
		},
		{
			name:   "subscribeToGroupEvents",
			golden: "000000080000010c085b1003",
			got:    func() ([]byte, error) { return EncodeSubscribeToGroupEventsProto(91, 3) },
		},
		{
			name:   "updateDisplayGroup",
			golden: "000000120000010d085b120a3833313440534d415254",
			got:    func() ([]byte, error) { return EncodeUpdateDisplayGroupProto(91, "8314@SMART") },
		},
		{
			name:   "unsubscribeFromGroupEvents",
			golden: "000000060000010e085b",
			got:    func() ([]byte, error) { return EncodeUnsubscribeFromGroupEventsProto(91) },
		},
		{
			name:   "reqMktDepthExchanges",
			golden: "000000040000011a",
			got:    func() ([]byte, error) { return EncodeReqMktDepthExchangesProto() },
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
