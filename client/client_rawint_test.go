package client

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// newTestClientAtVersion is newTestClient with a configurable mock server
// version. At/above MIN_SERVER_VER_PROTOBUF (201) the connect-time
// messages (managedAccounts, nextValidId) are raw-int framed, since the
// dispatcher extracts msgIds per the negotiated version.
func newTestClientAtVersion(t *testing.T, serverVer int) (*Client, *mockTransport) {
	t.Helper()

	mt := newMockTransport()
	mt.serverVer = serverVer
	nl := &noopLimiter{}

	c, err := New(
		WithGateway("127.0.0.1", 4001),
		WithClientID(1),
		WithTransporter(mt),
		WithRateLimiter(nl),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	frame := func(e *protocol.FieldEncoder) []byte {
		if serverVer >= protocol.MinServerVerProtobuf {
			framed, err := protocol.ReframeRawInt(e.Frame())
			if err != nil {
				t.Fatalf("ReframeRawInt error: %v", err)
			}
			return framed[4:] // strip length prefix, as the transport does
		}
		return e.Bytes()
	}

	mt.onConnect = func() {
		go func() {
			time.Sleep(10 * time.Millisecond)

			ma := protocol.NewEncoder()
			ma.Int(protocol.InManagedAccts)
			ma.Int(1)
			ma.String("DU12345,")
			mt.msgs <- frame(ma)

			nv := protocol.NewEncoder()
			nv.Int(protocol.InNextValidID)
			nv.Int(1)
			nv.Int(100)
			mt.msgs <- frame(nv)
		}()
	}

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	return c, mt
}

// TestSend_RawIntFraming_Server201 verifies the single-call-site
// reframing: at a mock server version 201 an ordinary request method must
// reach the transport raw-int framed ([len][4-byte BE msgId][fields]),
// with the field body unchanged.
func TestSend_RawIntFraming_Server201(t *testing.T) {
	c, mt := newTestClientAtVersion(t, protocol.MinServerVerProtobuf)
	defer c.Disconnect()

	if err := c.ReqCurrentTime(context.Background()); err != nil {
		t.Fatalf("ReqCurrentTime error: %v", err)
	}

	msgs := mt.sentMessages()
	if len(msgs) == 0 {
		t.Fatal("no messages sent")
	}
	got := msgs[len(msgs)-1]

	// Official capture (python ibapi at serverVersion 201):
	// 00000006 00000031 3100 — len=6, raw msgId 49, "1\0".
	want := []byte{0x00, 0x00, 0x00, 0x06, 0x00, 0x00, 0x00, 0x31, '1', 0x00}
	if !bytes.Equal(got, want) {
		t.Errorf("sent message\n got:  %x\n want: %x", got, want)
	}

	msgID := int(binary.BigEndian.Uint32(got[4:8]))
	if msgID != protocol.MsgReqCurrentTime {
		t.Errorf("raw-int msgId = %d, want %d", msgID, protocol.MsgReqCurrentTime)
	}
}

// TestSend_LegacyFraming_Server176 is the regression check: below 201 the
// sent bytes must remain the exact legacy Frame() output (ascii msgId).
func TestSend_LegacyFraming_Server176(t *testing.T) {
	c, mt := newTestClientAtVersion(t, 176)
	defer c.Disconnect()

	if err := c.ReqCurrentTime(context.Background()); err != nil {
		t.Fatalf("ReqCurrentTime error: %v", err)
	}

	msgs := mt.sentMessages()
	if len(msgs) == 0 {
		t.Fatal("no messages sent")
	}
	got := msgs[len(msgs)-1]

	if want := protocol.EncodeReqCurrentTime(); !bytes.Equal(got, want) {
		t.Errorf("sent message\n got:  %x\n want: %x", got, want)
	}
}
