package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the NEWS & WSH-family
// requests (tier 209). Framed as struct.pack('!I', 4+len(body)) +
// struct.pack('!I', msgId+200) + body, exactly like the orders/accounts
// goldens.
//
// Capture harness (scratchpad): golden_capture_news_proto.py — calls
// client_utils.createNewsBulletinsRequestProto /
// createCancelNewsBulletinsProto / createNewsArticleRequestProto /
// createNewsProvidersRequestProto / createHistoricalNewsRequestProto /
// createWshMetaDataRequestProto / createCancelWshMetaDataProto /
// createWshEventDataRequestProto / createCancelWshEventDataProto directly
// (pure serializers, no FakeConn needed) and serializes with the default
// (non-deterministic) marshaler, matching what sendMsgProtoBuf does on the
// wire.
func TestGoldenProto_News(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqNewsBulletins_true",
			golden: "00000006000000d40801",
			got: func() ([]byte, error) {
				return EncodeReqNewsBulletinsProto(true)
			},
		},
		{
			name:   "reqNewsBulletins_false",
			golden: "00000004000000d4",
			got: func() ([]byte, error) {
				return EncodeReqNewsBulletinsProto(false)
			},
		},
		{
			name:   "cancelNewsBulletins",
			golden: "00000004000000d5",
			got: func() ([]byte, error) {
				return EncodeCancelNewsBulletinsProto()
			},
		},
		{
			name:   "reqNewsArticle",
			golden: "0000001d0000011c08ad021204425246471a0e4252464724306162633132333435",
			got: func() ([]byte, error) {
				return EncodeReqNewsArticleProto(301, "BRFG", "BRFG$0abc12345")
			},
		},
		{
			name:   "reqNewsProviders",
			golden: "000000040000011d",
			got: func() ([]byte, error) {
				return EncodeReqNewsProvidersProto()
			},
		},
		{
			name: "reqHistoricalNews",
			golden: "000000450000011e08ae0210fa401a09425246472b444a4e4c2215323032342d30312d30" +
				"312030393a33303a30302e302a15323032342d30312d30322030393a33303a30302e303032",
			got: func() ([]byte, error) {
				return EncodeReqHistoricalNewsProto(302, 8314, "BRFG+DJNL",
					"2024-01-01 09:30:00.0", "2024-01-02 09:30:00.0", 50)
			},
		},
		{
			name:   "reqHistoricalNews_empty",
			golden: "0000000b0000011e08af0210003000",
			got: func() ([]byte, error) {
				return EncodeReqHistoricalNewsProto(303, 0, "", "", "", 0)
			},
		},
		{
			name:   "reqWshMetaData",
			golden: "000000070000012c089103",
			got: func() ([]byte, error) {
				return EncodeReqWshMetaDataProto(401)
			},
		},
		{
			name:   "cancelWshMetaData",
			golden: "000000070000012d089103",
			got: func() ([]byte, error) {
				return EncodeCancelWshMetaDataProto(401)
			},
		},
		{
			name: "reqWshEventData_full",
			golden: "0000003c0000012e08920310fa401a167b2277617463686c697374223a5b2238333134225d7d20" +
				"0130013a08323032343031303142083230323430323031480a",
			got: func() ([]byte, error) {
				return EncodeReqWshEventDataProto(402, 8314, `{"watchlist":["8314"]}`,
					true, false, true, "20240101", "20240201", 10)
			},
		},
		{
			name:   "reqWshEventData_minimal",
			golden: "0000000a0000012e08930310fa40",
			got: func() ([]byte, error) {
				return EncodeReqWshEventDataProto(403, 8314, "", false, false, false, "", "", 0)
			},
		},
		{
			name:   "cancelWshEventData",
			golden: "000000070000012f089403",
			got: func() ([]byte, error) {
				return EncodeCancelWshEventDataProto(404)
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
