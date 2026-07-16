package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// testChannelsProtoFA builds a minimal Channels set for tier-211 FA decode
// tests.
func testChannelsProtoFA() (Channels, chan event.FA) {
	fa := make(chan event.FA, 8)
	ch := Channels{
		Ticks:     make(chan event.Tick, 16),
		Orders:    make(chan event.Order, 16),
		Bars:      make(chan event.Bar, 16),
		Errors:    make(chan event.IBError, 16),
		Positions: make(chan event.Position, 16),
		Account:   make(chan event.Account, 16),
		System:    make(chan event.System, 16),
		Contracts: make(chan event.ContractDetails, 16),
		FA:        fa,
	}
	return ch, fa
}

// TestDispatchProto_ReceiveFA decodes a protobuf ReceiveFA (IN 16) and
// asserts the mapped event.FA fields.
func TestDispatchProto_ReceiveFA(t *testing.T) {
	ch, fa := testChannelsProtoFA()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages1, testLogger(), Callbacks{})

	msg := &protopb.ReceiveFA{
		FaDataType: proto.Int32(1),
		Xml:        proto.String("<xml>groups</xml>"),
	}
	d.Dispatch(protoMsg(t, protocol.InReceiveFA, msg))

	select {
	case evt := <-fa:
		if evt.DataType != 1 || evt.XML != "<xml>groups</xml>" {
			t.Errorf("receiveFA = %+v", evt)
		}
		if evt.Done {
			t.Errorf("Done should be false for receiveFA")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for receiveFA event")
	}
}

// TestDispatchProto_ReceiveFA_Absent asserts the official
// `faDataType if HasField else 0` / `xml if HasField else ""` defaults.
func TestDispatchProto_ReceiveFA_Absent(t *testing.T) {
	ch, fa := testChannelsProtoFA()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages1, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InReceiveFA, &protopb.ReceiveFA{}))

	select {
	case evt := <-fa:
		if evt.DataType != 0 || evt.XML != "" {
			t.Errorf("receiveFA absent = %+v, want DataType=0 XML=\"\"", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for receiveFA event")
	}
}

// TestDispatchProto_ReplaceFAEnd decodes a protobuf ReplaceFAEnd (IN 103)
// and asserts the terminal event.FA shape.
func TestDispatchProto_ReplaceFAEnd(t *testing.T) {
	ch, fa := testChannelsProtoFA()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages1, testLogger(), Callbacks{})

	msg := &protopb.ReplaceFAEnd{
		ReqId: proto.Int32(5),
		Text:  proto.String("ok"),
	}
	d.Dispatch(protoMsg(t, protocol.InReplaceFAEnd, msg))

	select {
	case evt := <-fa:
		if evt.ReqID != 5 || evt.Text != "ok" || !evt.Done {
			t.Errorf("replaceFAEnd = %+v, want ReqID=5 Text=ok Done=true", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for replaceFAEnd event")
	}
}

// TestDispatchProto_ReplaceFAEnd_AbsentReqID asserts the official
// `reqId if HasField else NO_VALID_ID` (-1) default.
func TestDispatchProto_ReplaceFAEnd_AbsentReqID(t *testing.T) {
	ch, fa := testChannelsProtoFA()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages1, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InReplaceFAEnd, &protopb.ReplaceFAEnd{Text: proto.String("x")}))

	select {
	case evt := <-fa:
		if evt.ReqID != -1 {
			t.Errorf("ReqID = %d, want -1 (NO_VALID_ID)", evt.ReqID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for replaceFAEnd event")
	}
}
