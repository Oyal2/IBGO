package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// testChannelsProtoSession builds a minimal Channels set for tier-213
// session/handshake/display-group decode tests.
func testChannelsProtoSession() (Channels, *testRecvSession) {
	system := make(chan event.System, 16)
	verify := make(chan event.Verify, 8)
	displayGroups := make(chan event.DisplayGroup, 8)
	depthExchanges := make(chan event.DepthExchanges, 8)

	ch := Channels{
		Ticks:          make(chan event.Tick, 16),
		Orders:         make(chan event.Order, 16),
		Bars:           make(chan event.Bar, 16),
		Errors:         make(chan event.IBError, 16),
		Positions:      make(chan event.Position, 16),
		Account:        make(chan event.Account, 16),
		System:         system,
		Contracts:      make(chan event.ContractDetails, 16),
		Verify:         verify,
		DisplayGroups:  displayGroups,
		DepthExchanges: depthExchanges,
	}
	return ch, &testRecvSession{
		system:         system,
		verify:         verify,
		displayGroups:  displayGroups,
		depthExchanges: depthExchanges,
	}
}

type testRecvSession struct {
	system         chan event.System
	verify         chan event.Verify
	displayGroups  chan event.DisplayGroup
	depthExchanges chan event.DepthExchanges
}

// TestDispatchProto_NextValidID decodes a protobuf NextValidId (IN 9) and
// asserts both the OnNextOrderID callback and the System() channel event
// fire, matching the legacy handleNextValidID behavior.
func TestDispatchProto_NextValidID(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	var gotCallback int
	cb := Callbacks{OnNextOrderID: func(id int) { gotCallback = id }}
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), cb)

	d.Dispatch(protoMsg(t, protocol.InNextValidID, &protopb.NextValidId{OrderId: proto.Int32(101)}))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeReady || evt.NextOrderID != 101 {
			t.Errorf("nextValidId = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for nextValidId event")
	}
	if gotCallback != 101 {
		t.Errorf("OnNextOrderID callback = %d, want 101", gotCallback)
	}
}

// TestDispatchProto_NextValidID_Absent asserts the official `orderId if
// HasField else 0` default.
func TestDispatchProto_NextValidID_Absent(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InNextValidID, &protopb.NextValidId{}))

	select {
	case evt := <-recv.system:
		if evt.NextOrderID != 0 {
			t.Errorf("NextOrderID = %d, want 0", evt.NextOrderID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for nextValidId event")
	}
}

// TestDispatchProto_CurrentTime decodes a protobuf CurrentTime (IN 49).
func TestDispatchProto_CurrentTime(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InCurrentTime, &protopb.CurrentTime{CurrentTime: proto.Int64(1735689600)}))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeServerTime || evt.ServerTime.Unix() != 1735689600 {
			t.Errorf("currentTime = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for currentTime event")
	}
}

// TestDispatchProto_CurrentTimeInMillis decodes a protobuf
// CurrentTimeInMillis (IN 109).
func TestDispatchProto_CurrentTimeInMillis(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InCurrentTimeInMillis, &protopb.CurrentTimeInMillis{CurrentTimeInMillis: proto.Int64(1735689600123)}))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeServerTime || evt.ServerTime.UnixMilli() != 1735689600123 {
			t.Errorf("currentTimeInMillis = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for currentTimeInMillis event")
	}
}

// TestDispatchProto_VerifyMessageAPI decodes a protobuf VerifyMessageApi
// (IN 65).
func TestDispatchProto_VerifyMessageAPI(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InVerifyMessageAPI, &protopb.VerifyMessageApi{ApiData: proto.String("challenge-data")}))

	select {
	case evt := <-recv.verify:
		if evt.ApiData != "challenge-data" {
			t.Errorf("verifyMessageAPI = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyMessageAPI event")
	}
}

// TestDispatchProto_VerifyCompleted decodes a protobuf VerifyCompleted
// (IN 66).
func TestDispatchProto_VerifyCompleted(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.VerifyCompleted{IsSuccessful: proto.Bool(true), ErrorText: proto.String("")}
	d.Dispatch(protoMsg(t, protocol.InVerifyCompleted, msg))

	select {
	case evt := <-recv.verify:
		if !evt.Completed || !evt.Successful || evt.ErrorText != "" {
			t.Errorf("verifyCompleted = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyCompleted event")
	}
}

// TestDispatchProto_DisplayGroupList decodes a protobuf DisplayGroupList
// (IN 67).
func TestDispatchProto_DisplayGroupList(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.DisplayGroupList{ReqId: proto.Int32(90), Groups: proto.String("1|2|3")}
	d.Dispatch(protoMsg(t, protocol.InDisplayGroupList, msg))

	select {
	case evt := <-recv.displayGroups:
		if evt.ReqID != 90 || evt.Groups != "1|2|3" || evt.Updated {
			t.Errorf("displayGroupList = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for displayGroupList event")
	}
}

// TestDispatchProto_DisplayGroupUpdated decodes a protobuf
// DisplayGroupUpdated (IN 68).
func TestDispatchProto_DisplayGroupUpdated(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.DisplayGroupUpdated{ReqId: proto.Int32(91), ContractInfo: proto.String("8314@SMART")}
	d.Dispatch(protoMsg(t, protocol.InDisplayGroupUpdated, msg))

	select {
	case evt := <-recv.displayGroups:
		if evt.ReqID != 91 || evt.ContractInfo != "8314@SMART" || !evt.Updated {
			t.Errorf("displayGroupUpdated = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for displayGroupUpdated event")
	}
}

// TestDispatchProto_MktDepthExchanges decodes a protobuf
// MarketDepthExchanges (IN 80) and asserts the absent-aggGroup ->
// order.UnsetInt default (matching the legacy dec.IntUnset() convention).
func TestDispatchProto_MktDepthExchanges(t *testing.T) {
	ch, recv := testChannelsProtoSession()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.MarketDepthExchanges{
		DepthMarketDataDescriptions: []*protopb.DepthMarketDataDescription{
			{Exchange: proto.String("SMART"), SecType: proto.String("STK"), ListingExch: proto.String("NASDAQ"), ServiceDataType: proto.String("Deep2"), AggGroup: proto.Int32(1)},
			{Exchange: proto.String("ISLAND"), SecType: proto.String("STK")}, // absent aggGroup
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMktDepthExchanges, msg))

	select {
	case evt := <-recv.depthExchanges:
		if len(evt.Descriptions) != 2 {
			t.Fatalf("len(Descriptions) = %d, want 2", len(evt.Descriptions))
		}
		if evt.Descriptions[0].Exchange != "SMART" || evt.Descriptions[0].AggGroup != 1 {
			t.Errorf("descriptions[0] = %+v", evt.Descriptions[0])
		}
		if evt.Descriptions[1].Exchange != "ISLAND" || evt.Descriptions[1].AggGroup != order.UnsetInt {
			t.Errorf("descriptions[1] = %+v, want AggGroup=UnsetInt", evt.Descriptions[1])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for mktDepthExchanges event")
	}
}
