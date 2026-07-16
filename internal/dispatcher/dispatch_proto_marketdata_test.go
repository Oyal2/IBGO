package dispatcher

import (
	"context"
	"math"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// TestDispatchProto_TickPrice_DualFire_Bid decodes a protobuf TickPrice
// (IN 1) with tickType BID and asserts the decoder fires TWO events on the
// Ticks channel: the combined price+size tickPrice-shaped event, then a
// synthetic tickSize-shaped event with the mapped BID_SIZE tick type — the
// dual-fire behavior required because the server no longer sends a separate
// TICK_SIZE wire message for these types at this tier.
func TestDispatchProto_TickPrice_DualFire_Bid(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickPrice{
		ReqId:    proto.Int32(100),
		TickType: proto.Int32(tickTypeBid),
		Price:    proto.Float64(185.5),
		Size:     proto.String("300"),
		AttrMask: proto.Int32(1),
	}
	d.Dispatch(protoMsg(t, protocol.InTickPrice, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 100 || evt.TickType != tickTypeBid || evt.Price != 185.5 || string(evt.Size) != "300" {
			t.Errorf("price event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickPrice event")
	}

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 100 || evt.TickType != tickTypeBidSize || string(evt.Size) != "300" {
			t.Errorf("dual-fire size event = %+v, want TickType=BID_SIZE(%d) Size=300", evt, tickTypeBidSize)
		}
		if evt.Price != 0 {
			t.Errorf("dual-fire size event Price = %v, want 0 (unset)", evt.Price)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for dual-fire tickSize event")
	}

	// No third event should follow.
	select {
	case evt := <-recv.ticks:
		t.Errorf("unexpected third tick event: %+v", evt)
	case <-time.After(50 * time.Millisecond):
	}
}

// TestDispatchProto_TickPrice_DualFire_AskAndLast covers the ASK and LAST
// tick types (and their DELAYED_* siblings are covered by the lookup table
// unit-level via tickSizeTypeForPrice), asserting the mapped size tick type
// in each case.
func TestDispatchProto_TickPrice_DualFire_AskAndLast(t *testing.T) {
	cases := []struct {
		name         string
		tickType     int32
		wantSizeType int
	}{
		{"ask", tickTypeAsk, tickTypeAskSize},
		{"last", tickTypeLast, tickTypeLastSize},
		{"delayedBid", tickTypeDelayedBid, tickTypeDelayedBidSize},
		{"delayedAsk", tickTypeDelayedAsk, tickTypeDelayedAskSize},
		{"delayedLast", tickTypeDelayedLast, tickTypeDelayedLastSize},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch, recv := testChannels()
			d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

			msg := &protopb.TickPrice{
				ReqId:    proto.Int32(1),
				TickType: proto.Int32(tc.tickType),
				Price:    proto.Float64(10.0),
				Size:     proto.String("50"),
			}
			d.Dispatch(protoMsg(t, protocol.InTickPrice, msg))

			<-recv.ticks // price event, not asserted here

			select {
			case evt := <-recv.ticks:
				if evt.TickType != tc.wantSizeType {
					t.Errorf("size event TickType = %d, want %d", evt.TickType, tc.wantSizeType)
				}
			case <-time.After(time.Second):
				t.Fatal("timeout waiting for dual-fire tickSize event")
			}
		})
	}
}

// TestDispatchProto_TickPrice_NoDualFire_UnmappedType asserts that a
// tickType with no paired size type (e.g. HIGH) fires only the single price
// event, matching decoder.py's sizeTickType lookup falling through to
// NOT_SET for anything outside the six mapped types.
func TestDispatchProto_TickPrice_NoDualFire_UnmappedType(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	const tickTypeHigh = 6
	msg := &protopb.TickPrice{
		ReqId:    proto.Int32(1),
		TickType: proto.Int32(tickTypeHigh),
		Price:    proto.Float64(200.0),
	}
	d.Dispatch(protoMsg(t, protocol.InTickPrice, msg))

	select {
	case evt := <-recv.ticks:
		if evt.TickType != tickTypeHigh || evt.Price != 200.0 {
			t.Errorf("price event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickPrice event")
	}

	select {
	case evt := <-recv.ticks:
		t.Errorf("unexpected second tick event for unmapped type: %+v", evt)
	case <-time.After(50 * time.Millisecond):
	}
}

// TestDispatchProto_TickPrice_AbsentPrice asserts the legacy dec.Float()
// absent-field convention (-> order.UnsetFloat) via protoFloat.
func TestDispatchProto_TickPrice_AbsentPrice(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickPrice{
		ReqId:    proto.Int32(1),
		TickType: proto.Int32(9), // CLOSE: no paired size type.
	}
	d.Dispatch(protoMsg(t, protocol.InTickPrice, msg))

	select {
	case evt := <-recv.ticks:
		if evt.Price != order.UnsetFloat {
			t.Errorf("Price = %v, want UnsetFloat", evt.Price)
		}
		if string(evt.Size) != "" {
			t.Errorf("Size = %q, want Unset (\"\")", evt.Size)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickPrice event")
	}
}

// TestDispatchProto_TickSize decodes a dedicated protobuf TickSize (IN 2).
func TestDispatchProto_TickSize(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickSize{
		ReqId:    proto.Int32(5),
		TickType: proto.Int32(tickTypeBidSize),
		Size:     proto.String("400"),
	}
	d.Dispatch(protoMsg(t, protocol.InTickSize, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 5 || evt.TickType != tickTypeBidSize || string(evt.Size) != "400" {
			t.Errorf("tickSize event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickSize event")
	}
}

// TestDispatchProto_TickString decodes a protobuf TickString (IN 46).
func TestDispatchProto_TickString(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickString{
		ReqId:    proto.Int32(9),
		TickType: proto.Int32(45), // LAST_TIMESTAMP-ish placeholder type
		Value:    proto.String("1705329600"),
	}
	d.Dispatch(protoMsg(t, protocol.InTickString, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 9 || evt.Value != "1705329600" {
			t.Errorf("tickString event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickString event")
	}
}

// TestDispatchProto_TickGeneric decodes a protobuf TickGeneric (IN 45),
// asserting the value lands in event.Tick.Price (matching dispatch.go's
// legacy handleTickGeneric shape) and the absent-field UnsetFloat default.
func TestDispatchProto_TickGeneric(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickGeneric{
		ReqId:    proto.Int32(3),
		TickType: proto.Int32(23),
		Value:    proto.Float64(0.42),
	}
	d.Dispatch(protoMsg(t, protocol.InTickGeneric, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 3 || evt.Price != 0.42 {
			t.Errorf("tickGeneric event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickGeneric event")
	}

	// Absent value -> UnsetFloat.
	d.Dispatch(protoMsg(t, protocol.InTickGeneric, &protopb.TickGeneric{ReqId: proto.Int32(3), TickType: proto.Int32(23)}))
	select {
	case evt := <-recv.ticks:
		if evt.Price != order.UnsetFloat {
			t.Errorf("absent value Price = %v, want UnsetFloat", evt.Price)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for second tickGeneric event")
	}
}

// TestDispatchProto_TickSnapshotEnd decodes a protobuf TickSnapshotEnd
// (IN 57), asserting the TickType=-1 sentinel matching dispatch.go's legacy
// handleTickSnapshotEnd.
func TestDispatchProto_TickSnapshotEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InTickSnapshotEnd, &protopb.TickSnapshotEnd{ReqId: proto.Int32(11)}))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 11 || evt.TickType != -1 {
			t.Errorf("tickSnapshotEnd event = %+v, want ReqID=11 TickType=-1", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickSnapshotEnd event")
	}
}

// TestDispatchProto_MarketDataType decodes a protobuf MarketDataType
// (IN 58), asserting the event.System shape matching dispatch.go's legacy
// handleMarketDataType.
func TestDispatchProto_MarketDataType(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.MarketDataType{
		ReqId:          proto.Int32(1),
		MarketDataType: proto.Int32(3),
	}
	d.Dispatch(protoMsg(t, protocol.InMarketDataType, msg))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeMarketDataType || evt.ReqID != 1 || evt.MarketDataType != 3 {
			t.Errorf("marketDataType event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for marketDataType event")
	}
}

// TestDispatchProto_TickReqParams decodes a protobuf TickReqParams (IN 81),
// asserting minTick parses from its wire-string representation to float64
// (0 when absent, matching dispatch.go's legacy dec.FloatZero() — not
// UnsetFloat) and that the unmapped lastPricePrecision/lastSizePrecision
// fields don't cause a decode failure.
func TestDispatchProto_TickReqParams(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickReqParams{
		ReqId:               proto.Int32(1),
		MinTick:             proto.String("0.01"),
		BboExchange:         proto.String("9c0001"),
		SnapshotPermissions: proto.Int32(3),
		LastPricePrecision:  proto.String("2"),
		LastSizePrecision:   proto.String("0"),
	}
	d.Dispatch(protoMsg(t, protocol.InTickReqParams, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 1 || evt.TickType != event.TickTypeReqParams {
			t.Errorf("reqId/tickType = %+v", evt)
		}
		if evt.ReqParams == nil {
			t.Fatal("ReqParams is nil")
		}
		if evt.ReqParams.MinTick != 0.01 || evt.ReqParams.BBOExchange != "9c0001" || evt.ReqParams.SnapshotPermissions != 3 {
			t.Errorf("reqParams = %+v", evt.ReqParams)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickReqParams event")
	}
}

// TestDispatchProto_TickReqParams_AbsentMinTick asserts the 0 default (not
// UnsetFloat) for an absent minTick field.
func TestDispatchProto_TickReqParams_AbsentMinTick(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InTickReqParams, &protopb.TickReqParams{ReqId: proto.Int32(1)}))

	select {
	case evt := <-recv.ticks:
		if evt.ReqParams.MinTick != 0 {
			t.Errorf("absent MinTick = %v, want 0", evt.ReqParams.MinTick)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickReqParams event")
	}
}

// TestDispatchProto_MarketDepth_PositionDivergence proves the documented
// L1-vs-L2 inconsistency in the official client: MarketDepth (L1) and
// MarketDepthL2 wrap the identical MarketDepthData submessage, but default
// an ABSENT position field to two different sentinels — UNSET_INTEGER for
// L1, plain 0 for L2. Both decoders must preserve this exactly.
func TestDispatchProto_MarketDepth_PositionDivergence(t *testing.T) {
	ch, depth, _ := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	// L1: position absent -> order.UnsetInt.
	l1 := &protopb.MarketDepth{
		ReqId: proto.Int32(1),
		MarketDepthData: &protopb.MarketDepthData{
			Operation: proto.Int32(1),
			Side:      proto.Int32(0),
			Price:     proto.Float64(4501.25),
			Size:      proto.String("15"),
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMarketDepth, l1))

	select {
	case evt := <-depth:
		if evt.IsL2 {
			t.Error("IsL2 = true on L1 update")
		}
		if evt.Position != order.UnsetInt {
			t.Errorf("L1 absent Position = %d, want order.UnsetInt (%d)", evt.Position, order.UnsetInt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L1 depth event")
	}

	// L2: position absent -> plain 0, NOT order.UnsetInt.
	l2 := &protopb.MarketDepthL2{
		ReqId: proto.Int32(1),
		MarketDepthData: &protopb.MarketDepthData{
			Operation: proto.Int32(1),
			Side:      proto.Int32(0),
			Price:     proto.Float64(4501.25),
			Size:      proto.String("15"),
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMarketDepthL2, l2))

	select {
	case evt := <-depth:
		if !evt.IsL2 {
			t.Error("IsL2 = false on L2 update")
		}
		if evt.Position != 0 {
			t.Errorf("L2 absent Position = %d, want 0", evt.Position)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L2 depth event")
	}
}

// TestDispatchProto_MarketDepth_PresentPosition asserts that when position
// IS present, both L1 and L2 decode it identically (the divergence is only
// for the absent case).
func TestDispatchProto_MarketDepth_PresentPosition(t *testing.T) {
	ch, depth, _ := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	l1 := &protopb.MarketDepth{
		ReqId: proto.Int32(31),
		MarketDepthData: &protopb.MarketDepthData{
			Position:  proto.Int32(2),
			Operation: proto.Int32(1),
			Side:      proto.Int32(0),
			Price:     proto.Float64(4501.25),
			Size:      proto.String("15"),
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMarketDepth, l1))
	select {
	case evt := <-depth:
		if evt.ReqID != 31 || evt.Position != 2 || evt.Operation != event.DepthUpdate ||
			evt.Side != event.DepthAsk || evt.Price != 4501.25 || string(evt.Size) != "15" {
			t.Errorf("L1 depth = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L1 depth event")
	}

	l2 := &protopb.MarketDepthL2{
		ReqId: proto.Int32(32),
		MarketDepthData: &protopb.MarketDepthData{
			Position:     proto.Int32(0),
			MarketMaker:  proto.String("NSDQ"),
			Operation:    proto.Int32(0),
			Side:         proto.Int32(1),
			Price:        proto.Float64(189.51),
			Size:         proto.String("300"),
			IsSmartDepth: proto.Bool(true),
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMarketDepthL2, l2))
	select {
	case evt := <-depth:
		if !evt.IsL2 || evt.ReqID != 32 || evt.Position != 0 || evt.MarketMaker != "NSDQ" ||
			evt.Operation != event.DepthInsert || evt.Side != event.DepthBid ||
			evt.Price != 189.51 || string(evt.Size) != "300" || !evt.IsSmartDepth {
			t.Errorf("L2 depth = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L2 depth event")
	}
}

// TestDispatchProto_MarketDepth_AbsentData asserts the early-return when
// the nested marketDepthData submessage itself is absent, for both L1 and
// L2 (decoder.py: `if not ....HasField('marketDepthData'): return`).
func TestDispatchProto_MarketDepth_AbsentData(t *testing.T) {
	ch, depth, _ := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InMarketDepth, &protopb.MarketDepth{ReqId: proto.Int32(1)}))
	d.Dispatch(protoMsg(t, protocol.InMarketDepthL2, &protopb.MarketDepthL2{ReqId: proto.Int32(1)}))

	select {
	case evt := <-depth:
		t.Errorf("unexpected depth event for absent marketDepthData: %+v", evt)
	case <-time.After(100 * time.Millisecond):
	}
}

// TICK_OPTION_COMPUTATION (IN 21) carries every option model value the library
// exposes, and is also the reply to reqCalcOptionPrice /
// reqCalcImpliedVolatility. It had no protobuf decoder, so at protobuf tiers it
// fell through dispatchProtoBuf's default arm: all greeks silently vanished from
// live option subscriptions, and the calc requests appeared to never answer.
func TestDispatchProto_TickOptionComputation(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickOptionComputation{
		ReqId:      proto.Int32(42),
		TickType:   proto.Int32(13), // MODEL_OPTION
		TickAttrib: proto.Int32(1),
		ImpliedVol: proto.Float64(0.4054),
		Delta:      proto.Float64(0.55),
		OptPrice:   proto.Float64(12.34),
		PvDividend: proto.Float64(0.02),
		Gamma:      proto.Float64(0.011),
		Vega:       proto.Float64(0.25),
		Theta:      proto.Float64(-0.08),
		UndPrice:   proto.Float64(206.84),
	}
	d.Dispatch(protoMsg(t, protocol.InTickOptionComputation, msg))

	select {
	case evt := <-recv.ticks:
		if evt.ReqID != 42 || evt.TickType != 13 {
			t.Errorf("reqID/tickType = %d/%d, want 42/13", evt.ReqID, evt.TickType)
		}
		if evt.Greeks == nil {
			t.Fatal("Greeks is nil — the model values were dropped")
		}
		g := evt.Greeks
		if g.ImpliedVol != 0.4054 || g.Delta != 0.55 || g.OptPrice != 12.34 {
			t.Errorf("impliedVol/delta/optPrice = %v/%v/%v", g.ImpliedVol, g.Delta, g.OptPrice)
		}
		if g.Gamma != 0.011 || g.Vega != 0.25 || g.Theta != -0.08 {
			t.Errorf("gamma/vega/theta = %v/%v/%v", g.Gamma, g.Vega, g.Theta)
		}
		if g.UndPrice != 206.84 || g.PvDividend != 0.02 || g.TickAttrib != 1 {
			t.Errorf("undPrice/pvDividend/tickAttrib = %v/%v/%d", g.UndPrice, g.PvDividend, g.TickAttrib)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickOptionComputation event")
	}
}

// IB's "not computed" sentinels must normalize to UnsetFloat exactly as the
// legacy decoder does, or a consumer would read -1 as a real option price and
// -2 as a real delta.
func TestDispatchProto_TickOptionComputation_NotComputedSentinels(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufMarketData, testLogger(), Callbacks{})

	msg := &protopb.TickOptionComputation{
		ReqId:      proto.Int32(7),
		TickType:   proto.Int32(13),
		ImpliedVol: proto.Float64(-1), // not computed
		Delta:      proto.Float64(-2), // not computed
		OptPrice:   proto.Float64(-1), // not computed
		PvDividend: proto.Float64(-1), // not computed
		// gamma/vega/theta/undPrice absent entirely
	}
	d.Dispatch(protoMsg(t, protocol.InTickOptionComputation, msg))

	select {
	case evt := <-recv.ticks:
		g := evt.Greeks
		if g == nil {
			t.Fatal("Greeks is nil")
		}
		for name, got := range map[string]float64{
			"impliedVol": g.ImpliedVol, "delta": g.Delta,
			"optPrice": g.OptPrice, "pvDividend": g.PvDividend,
			"gamma": g.Gamma, "vega": g.Vega, "theta": g.Theta, "undPrice": g.UndPrice,
		} {
			if got != math.MaxFloat64 {
				t.Errorf("%s = %v, want UnsetFloat (math.MaxFloat64)", name, got)
			}
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickOptionComputation event")
	}
}
