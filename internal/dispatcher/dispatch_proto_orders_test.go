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

// TestDispatchProto_OrderStatus decodes a protobuf OrderStatus (IN 3) and
// asserts the mapped event.Order fields, including the absent-field
// AvgFillPrice/LastFillPrice -> UnsetFloat convention.
func TestDispatchProto_OrderStatus(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufPlaceOrder, testLogger(), Callbacks{})

	msg := &protopb.OrderStatus{
		OrderId:       proto.Int32(42),
		Status:        proto.String("Filled"),
		Filled:        proto.String("100"),
		Remaining:     proto.String("0"),
		AvgFillPrice:  proto.Float64(185.5),
		PermId:        proto.Int64(123456789),
		ParentId:      proto.Int32(0),
		LastFillPrice: proto.Float64(185.5),
		ClientId:      proto.Int32(5),
		WhyHeld:       proto.String(""),
		MktCapPrice:   proto.Float64(0),
	}

	d.Dispatch(protoMsg(t, protocol.InOrderStatus, msg))

	select {
	case evt := <-recv.orders:
		if evt.OrderID != 42 || evt.ClientID != 5 || evt.PermID != 123456789 {
			t.Errorf("ids: %+v", evt)
		}
		if evt.Status != "Filled" || string(evt.Filled) != "100" || string(evt.Remaining) != "0" {
			t.Errorf("status/filled: %+v", evt)
		}
		if evt.AvgFillPrice != 185.5 || evt.LastFillPrice != 185.5 {
			t.Errorf("fill prices: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for order status event")
	}
}

// TestDispatchProto_OrderStatus_AbsentFillPrices asserts the legacy
// dec.Float() absent-field convention: an unset proto optional maps to
// order.UnsetFloat, not 0.
func TestDispatchProto_OrderStatus_AbsentFillPrices(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufPlaceOrder, testLogger(), Callbacks{})

	msg := &protopb.OrderStatus{
		OrderId: proto.Int32(1),
		Status:  proto.String("PreSubmitted"),
	}
	d.Dispatch(protoMsg(t, protocol.InOrderStatus, msg))

	select {
	case evt := <-recv.orders:
		if evt.AvgFillPrice != order.UnsetFloat || evt.LastFillPrice != order.UnsetFloat {
			t.Errorf("absent fill prices = %+v, want UnsetFloat", evt)
		}
		if string(evt.Filled) != "" || string(evt.Remaining) != "" {
			t.Errorf("absent decimals = filled=%q remaining=%q, want Unset (\"\")", evt.Filled, evt.Remaining)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for order status event")
	}
}

// TestDispatchProto_OpenOrder decodes a protobuf OpenOrder (IN 5) and
// asserts the Contract/Order/OrderState are attached with representative
// fields mapped through.
func TestDispatchProto_OpenOrder(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})

	msg := &protopb.OpenOrder{
		OrderId: proto.Int32(7),
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Exchange: proto.String("SMART"),
			Currency: proto.String("USD"),
		},
		Order: &protopb.Order{
			ClientId:      proto.Int32(5),
			PermId:        proto.Int64(123456789),
			Action:        proto.String("BUY"),
			TotalQuantity: proto.String("100"),
			OrderType:     proto.String("LMT"),
			LmtPrice:      proto.Float64(150.5),
			Tif:           proto.String("DAY"),
		},
		OrderState: &protopb.OrderState{
			Status: proto.String("Submitted"),
		},
	}

	d.Dispatch(protoMsg(t, protocol.InOpenOrder, msg))

	select {
	case evt := <-recv.orders:
		if evt.Type != event.OrderTypeOpened {
			t.Errorf("Type = %v, want OrderTypeOpened", evt.Type)
		}
		if evt.OrderID != 7 || evt.ClientID != 5 || evt.PermID != 123456789 {
			t.Errorf("ids: %+v", evt)
		}
		if evt.Contract == nil || evt.Contract.Symbol != "AAPL" || evt.Contract.ConID != 265598 {
			t.Fatalf("contract = %+v", evt.Contract)
		}
		if evt.Order == nil || evt.Order.Action != "BUY" || evt.Order.OrderType != "LMT" || evt.Order.LmtPrice != 150.5 {
			t.Fatalf("order = %+v", evt.Order)
		}
		if string(evt.Order.TotalQuantity) != "100" {
			t.Errorf("TotalQuantity = %q, want 100", evt.Order.TotalQuantity)
		}
		if evt.State == nil || evt.State.Status != "Submitted" {
			t.Fatalf("state = %+v", evt.State)
		}
		if evt.Status != "Submitted" {
			t.Errorf("top-level Status = %q, want Submitted", evt.Status)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for open order event")
	}
}

// TestDispatchProto_OpenOrder_HedgeMaxSize mirrors decoder_utils.py's
// decodeOrder gate for hedgeMaxSize: it is only decoded when BOTH hedgeType
// and hedgeMaxSize are present on the wire (not just truthy hedgeMaxSize).
func TestDispatchProto_OpenOrder_HedgeMaxSize(t *testing.T) {
	base := func(op *protopb.Order) *protopb.OpenOrder {
		return &protopb.OpenOrder{
			OrderId: proto.Int32(1),
			Contract: &protopb.Contract{
				Symbol: proto.String("EUR"), SecType: proto.String("CASH"),
				Exchange: proto.String("IDEALPRO"), Currency: proto.String("USD"),
			},
			Order:      op,
			OrderState: &protopb.OrderState{Status: proto.String("Submitted")},
		}
	}

	t.Run("present with hedgeType", func(t *testing.T) {
		ch, recv := testChannels()
		d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})
		d.Dispatch(protoMsg(t, protocol.InOpenOrder, base(&protopb.Order{
			HedgeType: proto.String("D"), HedgeParam: proto.String("0.9"), HedgeMaxSize: proto.Int32(1000),
		})))
		select {
		case evt := <-recv.orders:
			if evt.Order == nil || evt.Order.HedgeMaxSize != 1000 {
				t.Errorf("HedgeMaxSize = %+v, want 1000", evt.Order)
			}
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for open order event")
		}
	})

	t.Run("absent hedgeType leaves HedgeMaxSize unset", func(t *testing.T) {
		ch, recv := testChannels()
		d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})
		d.Dispatch(protoMsg(t, protocol.InOpenOrder, base(&protopb.Order{
			HedgeMaxSize: proto.Int32(1000), // hedgeType absent -> gate fails
		})))
		select {
		case evt := <-recv.orders:
			if evt.Order == nil || evt.Order.HedgeMaxSize != 0 {
				t.Errorf("HedgeMaxSize = %+v, want 0 (gated on absent hedgeType)", evt.Order)
			}
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for open order event")
		}
	})
}

// TestDispatchProto_OpenOrder_MissingSubMessage mirrors decoder.py
// processOpenOrderMsgProtoBuf's early return: absent contract/order/
// orderState delivers nothing.
func TestDispatchProto_OpenOrder_MissingSubMessage(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InOpenOrder, &protopb.OpenOrder{OrderId: proto.Int32(7)}))

	select {
	case evt := <-recv.orders:
		t.Fatalf("expected no event for a missing sub-message, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
		// expected: nothing delivered
	}
}

// TestDispatchProto_OpenOrderEnd decodes a protobuf OpenOrdersEnd (IN 53).
func TestDispatchProto_OpenOrderEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InOpenOrderEnd, &protopb.OpenOrdersEnd{}))

	select {
	case evt := <-recv.orders:
		if !evt.Done {
			t.Errorf("Done = false, want true")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for open order end event")
	}
}

// TestDispatchProto_CompletedOrder decodes a protobuf CompletedOrder
// (IN 101) and asserts the mapped event, including the OrderTypeCompleted
// classification and a representative OrderState margin/commission field.
func TestDispatchProto_CompletedOrder(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})

	msg := &protopb.CompletedOrder{
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Exchange: proto.String("SMART"),
			Currency: proto.String("USD"),
		},
		Order: &protopb.Order{
			ClientId:      proto.Int32(5),
			PermId:        proto.Int64(123456789),
			Action:        proto.String("BUY"),
			TotalQuantity: proto.String("100"),
			OrderType:     proto.String("LMT"),
			LmtPrice:      proto.Float64(150.5),
		},
		OrderState: &protopb.OrderState{
			Status:            proto.String("Filled"),
			CommissionAndFees: proto.Float64(1.25),
			CompletedTime:     proto.String("20250101-09:30:00"),
			CompletedStatus:   proto.String("filled"),
			InitMarginBefore:  proto.Float64(1000.5),
		},
	}

	d.Dispatch(protoMsg(t, protocol.InCompletedOrder, msg))

	select {
	case evt := <-recv.orders:
		if evt.Type != event.OrderTypeCompleted {
			t.Errorf("Type = %v, want OrderTypeCompleted", evt.Type)
		}
		if evt.ClientID != 5 || evt.PermID != 123456789 {
			t.Errorf("ids: %+v", evt)
		}
		if evt.Contract == nil || evt.Contract.Symbol != "AAPL" {
			t.Fatalf("contract = %+v", evt.Contract)
		}
		if evt.Order == nil || evt.Order.Action != "BUY" {
			t.Fatalf("order = %+v", evt.Order)
		}
		if evt.State == nil || evt.State.Status != "Filled" || evt.State.CommissionAndFees != 1.25 {
			t.Fatalf("state = %+v", evt.State)
		}
		if evt.State.CompletedTime != "20250101-09:30:00" || evt.State.CompletedStatus != "filled" {
			t.Errorf("completed fields: %+v", evt.State)
		}
		if evt.State.InitMarginBefore != "1000.5" {
			t.Errorf("InitMarginBefore = %q, want 1000.5", evt.State.InitMarginBefore)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for completed order event")
	}
}

// TestDispatchProto_CompletedOrdersEnd decodes a protobuf
// CompletedOrdersEnd (IN 102).
func TestDispatchProto_CompletedOrdersEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufCompletedOrder, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InCompletedOrdersEnd, &protopb.CompletedOrdersEnd{}))

	select {
	case evt := <-recv.orders:
		if evt.Type != event.OrderTypeCompleted || !evt.Done {
			t.Errorf("end event = %+v, want Type=Completed Done=true", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for completed orders end event")
	}
}
