package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// rawIntMsg builds a raw-int-framed dispatch payload (length prefix
// already stripped, as the transport delivers it) from NUL-delimited
// legacy fields, using the encode-side reframing primitive so both sides
// are exercised together.
func rawIntMsg(t *testing.T, fields ...any) []byte {
	t.Helper()
	e := protocol.NewEncoder()
	for _, f := range fields {
		switch v := f.(type) {
		case int:
			e.Int(v)
		case int64:
			e.Int64(v)
		case float64:
			e.Float(v)
		case string:
			e.String(v)
		}
	}
	framed, err := protocol.ReframeRawInt(e.Frame())
	if err != nil {
		t.Fatalf("ReframeRawInt error: %v", err)
	}
	return framed[4:] // strip length prefix, as the transport read loop does
}

// TestDispatch_RawIntMsgID_LegacyBody verifies that at serverVersion 201
// (MIN_SERVER_VER_PROTOBUF) a raw-int-framed legacy message routes to the
// correct handler with an unchanged field body.
func TestDispatch_RawIntMsgID_LegacyBody(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	// CurrentTime: msgType=49, version=1, epoch.
	d.Dispatch(rawIntMsg(t, protocol.InCurrentTime, 1, int64(1751900000)))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeServerTime {
			t.Errorf("system event type = %v, want SystemTypeServerTime", evt.Type)
		}
		if got := evt.ServerTime.Unix(); got != 1751900000 {
			t.Errorf("server time = %d, want 1751900000", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for system event")
	}
}

// TestDispatch_RawIntMsgID_TickPrice routes a data-bearing message at 201
// to confirm the body decoder sees exactly the legacy fields.
func TestDispatch_RawIntMsgID_TickPrice(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	// TickPrice: msgType=1, version=6, reqID=100, tickType=4, price, size.
	d.Dispatch(rawIntMsg(t, protocol.InTickPrice, 6, 100, 4, 185.50, 300.0))

	select {
	case tick := <-recv.ticks:
		if tick.ReqID != 100 || tick.TickType != 4 || tick.Price != 185.50 {
			t.Errorf("tick = %+v, want reqID=100 tickType=4 price=185.50", tick)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick event")
	}
}

// TestDispatch_ProtobufFlagged_GracefulDrop verifies that an OUT-OF-TIER
// protobuf-flagged message (a proto type not handled at the 201 tier) at
// serverVersion 201 is dropped gracefully: no panic and no BAD_MESSAGE error
// emitted. OpenOrder (5) is protobuf-encoded only at a later tier
// (MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER), so its proto-flagged msgId
// (5 + 200 = 205) must fall through dispatchProtoBuf's default drop.
func TestDispatch_ProtobufFlagged_GracefulDrop(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	// Synthetic protobuf-flagged openOrder (5 + 200 = 205) with an
	// arbitrary protobuf-ish body that is NOT NUL-delimited.
	payload := []byte{0, 0, 0, 205, 0x08, 0x01, 0x12, 0x03, 'a', 'b', 'c'}
	d.Dispatch(payload)

	select {
	case e := <-recv.errs:
		t.Errorf("unexpected error emitted for protobuf-flagged message: %+v", e)
	case ex := <-recv.executions:
		t.Errorf("unexpected execution event for protobuf-flagged message: %+v", ex)
	case <-time.After(50 * time.Millisecond):
		// Dropped silently — expected.
	}
}
