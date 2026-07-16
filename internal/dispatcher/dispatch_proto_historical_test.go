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

// This file tests the HISTORICAL-DATA-family incoming protobuf decoders
// (tier 208, dispatch_proto_historical.go), mirroring the shape of
// dispatch_proto_test.go / dispatch_proto_orders_test.go: each test feeds a
// hand-built protobuf message through Dispatch and asserts the resulting
// event on the matching typed channel.

func newHistoricalDispatcher(t *testing.T) (*MessageDispatcher, *testRecv) {
	t.Helper()
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufHistoricalData, testLogger(), Callbacks{})
	return d, recv
}

func TestDispatchProto_HistoricalData(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalData{
		ReqId: proto.Int32(9),
		HistoricalDataBars: []*protopb.HistoricalDataBar{
			{
				Date:     proto.String("20250701"),
				Open:     proto.Float64(100.5),
				High:     proto.Float64(101),
				Low:      proto.Float64(99.5),
				Close:    proto.Float64(100.75),
				Volume:   proto.String("1000"),
				WAP:      proto.String("100.6"), // proto field is WAP, capitalized
				BarCount: proto.Int32(42),
			},
			{
				Date:  proto.String("20250702"),
				Open:  proto.Float64(101),
				High:  proto.Float64(102),
				Low:   proto.Float64(100),
				Close: proto.Float64(101.5),
			},
		},
	}

	d.Dispatch(protoMsg(t, protocol.InHistoricalData, msg))

	for i := 0; i < 2; i++ {
		select {
		case evt := <-recv.bars:
			if evt.ReqID != 9 {
				t.Errorf("bar %d: ReqID = %d, want 9", i, evt.ReqID)
			}
			if evt.Done {
				t.Errorf("bar %d: Done should be false (arrives via HistoricalDataEnd)", i)
			}
			if i == 0 {
				if evt.Date != "20250701" || evt.Open != 100.5 || evt.High != 101 || evt.Low != 99.5 || evt.Close != 100.75 {
					t.Errorf("bar 0 OHLC: %+v", evt)
				}
				if string(evt.Volume) != "1000" || string(evt.WAP) != "100.6" || evt.Count != 42 {
					t.Errorf("bar 0 volume/wap/count: %+v", evt)
				}
			}
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for bar %d", i)
		}
	}
}

func TestDispatchProto_HistoricalDataEnd(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalDataEnd{
		ReqId:        proto.Int32(9),
		StartDateStr: proto.String("20250601"),
		EndDateStr:   proto.String("20250701"),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalDataEnd, msg))

	select {
	case evt := <-recv.bars:
		if evt.ReqID != 9 || !evt.Done {
			t.Errorf("got %+v, want ReqID=9 Done=true", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalDataEnd bar")
	}
}

func TestDispatchProto_HistoricalDataUpdate(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalDataUpdate{
		ReqId: proto.Int32(9),
		HistoricalDataBar: &protopb.HistoricalDataBar{
			Date:     proto.String("20250703"),
			Open:     proto.Float64(102),
			High:     proto.Float64(103),
			Low:      proto.Float64(101),
			Close:    proto.Float64(102.5),
			Volume:   proto.String("500"),
			WAP:      proto.String("102.1"),
			BarCount: proto.Int32(3),
		},
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalDataUpdate, msg))

	select {
	case evt := <-recv.bars:
		if evt.ReqID != 9 || evt.Done {
			t.Errorf("ids/done: %+v", evt)
		}
		if evt.Date != "20250703" || evt.Close != 102.5 || evt.Count != 3 {
			t.Errorf("fields: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalDataUpdate bar")
	}

	// No sub-message present: the official handler returns early and
	// delivers nothing.
	d.Dispatch(protoMsg(t, protocol.InHistoricalDataUpdate, &protopb.HistoricalDataUpdate{ReqId: proto.Int32(9)}))
	select {
	case evt := <-recv.bars:
		t.Fatalf("expected no event for missing historicalDataBar, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestDispatchProto_RealTimeBar(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.RealTimeBarTick{
		ReqId:  proto.Int32(3),
		Time:   proto.Int64(1719835800),
		Open:   proto.Float64(200),
		High:   proto.Float64(201),
		Low:    proto.Float64(199),
		Close:  proto.Float64(200.5),
		Volume: proto.String("300"),
		WAP:    proto.String("200.2"),
		Count:  proto.Int32(7),
	}
	d.Dispatch(protoMsg(t, protocol.InRealTimeBars, msg))

	select {
	case evt := <-recv.bars:
		if evt.ReqID != 3 {
			t.Errorf("ReqID = %d, want 3", evt.ReqID)
		}
		// The wire "time" field lands in OHLCV.Date as its decimal string,
		// matching the legacy handler's raw String() read of the same field.
		if evt.Date != "1719835800" {
			t.Errorf("Date = %q, want the epoch-seconds string", evt.Date)
		}
		if evt.Open != 200 || evt.High != 201 || evt.Low != 199 || evt.Close != 200.5 {
			t.Errorf("OHLC: %+v", evt)
		}
		if string(evt.Volume) != "300" || string(evt.WAP) != "200.2" || evt.Count != 7 {
			t.Errorf("volume/wap/count: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for realTimeBar")
	}
}

func TestDispatchProto_HeadTimestamp(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HeadTimestamp{ReqId: proto.Int32(4), HeadTimestamp: proto.String("20200101 09:30:00")}
	d.Dispatch(protoMsg(t, protocol.InHeadTimestamp, msg))

	select {
	case evt := <-recv.headTimestamps:
		if evt.ReqID != 4 || evt.Time != "20200101 09:30:00" {
			t.Errorf("got %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for headTimestamp")
	}
}

func TestDispatchProto_HistogramData(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistogramData{
		ReqId: proto.Int32(5),
		HistogramDataEntries: []*protopb.HistogramDataEntry{
			{Price: proto.Float64(100), Size: proto.String("10")},
			{Price: proto.Float64(101), Size: proto.String("20")},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InHistogramData, msg))

	select {
	case evt := <-recv.histograms:
		if evt.ReqID != 5 || len(evt.Entries) != 2 {
			t.Fatalf("got %+v", evt)
		}
		if evt.Entries[0].Price != 100 || string(evt.Entries[0].Size) != "10" {
			t.Errorf("entry 0: %+v", evt.Entries[0])
		}
		if evt.Entries[1].Price != 101 || string(evt.Entries[1].Size) != "20" {
			t.Errorf("entry 1: %+v", evt.Entries[1])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for histogramData")
	}
}

func TestDispatchProto_HistoricalTicksMidPoint(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalTicks{
		ReqId: proto.Int32(6),
		HistoricalTicks: []*protopb.HistoricalTick{
			{Time: proto.Int64(1719835800), Price: proto.Float64(100.25), Size: proto.String("5")},
		},
		IsDone: proto.Bool(true),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalTicks, msg))

	select {
	case evt := <-recv.historicalTicks:
		if evt.ReqID != 6 || !evt.Done || len(evt.MidPoint) != 1 {
			t.Fatalf("got %+v", evt)
		}
		if evt.MidPoint[0].Price != 100.25 || string(evt.MidPoint[0].Size) != "5" {
			t.Errorf("tick: %+v", evt.MidPoint[0])
		}
		if !evt.MidPoint[0].Time.Equal(time.Unix(1719835800, 0)) {
			t.Errorf("time: %v", evt.MidPoint[0].Time)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalTicks (midpoint)")
	}
}

func TestDispatchProto_HistoricalTicksBidAsk(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalTicksBidAsk{
		ReqId: proto.Int32(7),
		HistoricalTicksBidAsk: []*protopb.HistoricalTickBidAsk{
			{
				Time:             proto.Int64(1719835900),
				TickAttribBidAsk: &protopb.TickAttribBidAsk{BidPastLow: proto.Bool(true), AskPastHigh: proto.Bool(false)},
				PriceBid:         proto.Float64(99.5),
				PriceAsk:         proto.Float64(99.75),
				SizeBid:          proto.String("11"),
				SizeAsk:          proto.String("22"),
			},
		},
		IsDone: proto.Bool(false),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalTicksBidAsk, msg))

	select {
	case evt := <-recv.historicalTicks:
		if evt.ReqID != 7 || evt.Done || len(evt.BidAsk) != 1 {
			t.Fatalf("got %+v", evt)
		}
		tick := evt.BidAsk[0]
		if !tick.BidPastLow || tick.AskPastHigh {
			t.Errorf("attribs: %+v", tick)
		}
		if tick.BidPrice != 99.5 || tick.AskPrice != 99.75 || string(tick.BidSize) != "11" || string(tick.AskSize) != "22" {
			t.Errorf("prices/sizes: %+v", tick)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalTicksBidAsk")
	}
}

func TestDispatchProto_HistoricalTicksLast(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalTicksLast{
		ReqId: proto.Int32(8),
		HistoricalTicksLast: []*protopb.HistoricalTickLast{
			{
				Time:              proto.Int64(1719836000),
				TickAttribLast:    &protopb.TickAttribLast{PastLimit: proto.Bool(true), Unreported: proto.Bool(true)},
				Price:             proto.Float64(150.25),
				Size:              proto.String("100"),
				Exchange:          proto.String("SMART"),
				SpecialConditions: proto.String("X"),
			},
		},
		IsDone: proto.Bool(true),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalTicksLast, msg))

	select {
	case evt := <-recv.historicalTicks:
		if evt.ReqID != 8 || !evt.Done || len(evt.Last) != 1 {
			t.Fatalf("got %+v", evt)
		}
		tick := evt.Last[0]
		if !tick.PastLimit || !tick.Unreported {
			t.Errorf("attribs: %+v", tick)
		}
		if tick.Price != 150.25 || string(tick.Size) != "100" || tick.Exchange != "SMART" || tick.SpecialConditions != "X" {
			t.Errorf("fields: %+v", tick)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalTicksLast")
	}
}

// ---------------------------------------------------------------------------
// tickByTick: the 3-way variant dispatch keyed on tickType. Each branch is
// individually gated on the presence of its own oneof sub-message, mirroring
// decoder.py processTickByTickMsgProtoBuf's HasField guards exactly — a
// naive single-shape decoder would silently drop ticks here.
// ---------------------------------------------------------------------------

func TestDispatchProto_TickByTick_AllLast(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(10),
		TickType: proto.Int32(event.TickByTickAllLast),
		Tick: &protopb.TickByTickData_HistoricalTickLast{
			HistoricalTickLast: &protopb.HistoricalTickLast{
				Time:              proto.Int64(1719836100),
				TickAttribLast:    &protopb.TickAttribLast{PastLimit: proto.Bool(true), Unreported: proto.Bool(false)},
				Price:             proto.Float64(151.5),
				Size:              proto.String("50"),
				Exchange:          proto.String("NASDAQ"),
				SpecialConditions: proto.String("F"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		if evt.ReqID != 10 || evt.Type != event.TickByTickAllLast {
			t.Fatalf("ids/type: %+v", evt)
		}
		if evt.Price != 151.5 || string(evt.Size) != "50" || evt.Exchange != "NASDAQ" || evt.SpecialConditions != "F" {
			t.Errorf("fields: %+v", evt)
		}
		if !evt.PastLimit || evt.Unreported {
			t.Errorf("attribs: %+v", evt)
		}
		if !evt.Time.Equal(time.Unix(1719836100, 0)) {
			t.Errorf("time: %v", evt.Time)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickByTickAllLast")
	}
}

func TestDispatchProto_TickByTick_Last(t *testing.T) {
	// tickType=1 (Last) follows the exact same sub-message shape as
	// AllLast (tickType=2) — only the discriminator differs.
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(11),
		TickType: proto.Int32(event.TickByTickLast),
		Tick: &protopb.TickByTickData_HistoricalTickLast{
			HistoricalTickLast: &protopb.HistoricalTickLast{
				Time:  proto.Int64(1719836200),
				Price: proto.Float64(10),
				Size:  proto.String("1"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		if evt.ReqID != 11 || evt.Type != event.TickByTickLast {
			t.Fatalf("got %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickByTickLast")
	}
}

func TestDispatchProto_TickByTick_BidAsk(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(12),
		TickType: proto.Int32(event.TickByTickBidAsk),
		Tick: &protopb.TickByTickData_HistoricalTickBidAsk{
			HistoricalTickBidAsk: &protopb.HistoricalTickBidAsk{
				Time:             proto.Int64(1719836300),
				TickAttribBidAsk: &protopb.TickAttribBidAsk{BidPastLow: proto.Bool(false), AskPastHigh: proto.Bool(true)},
				PriceBid:         proto.Float64(99),
				PriceAsk:         proto.Float64(99.25),
				SizeBid:          proto.String("6"),
				SizeAsk:          proto.String("7"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		if evt.ReqID != 12 || evt.Type != event.TickByTickBidAsk {
			t.Fatalf("ids/type: %+v", evt)
		}
		if evt.BidPrice != 99 || evt.AskPrice != 99.25 || string(evt.BidSize) != "6" || string(evt.AskSize) != "7" {
			t.Errorf("prices/sizes: %+v", evt)
		}
		if evt.BidPastLow || !evt.AskPastHigh {
			t.Errorf("attribs: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickByTickBidAsk")
	}
}

func TestDispatchProto_TickByTick_MidPoint(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(13),
		TickType: proto.Int32(event.TickByTickMidPoint),
		Tick: &protopb.TickByTickData_HistoricalTickMidPoint{
			HistoricalTickMidPoint: &protopb.HistoricalTick{
				Time:  proto.Int64(1719836400),
				Price: proto.Float64(100.125),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		if evt.ReqID != 13 || evt.Type != event.TickByTickMidPoint {
			t.Fatalf("ids/type: %+v", evt)
		}
		if evt.MidPoint != 100.125 {
			t.Errorf("midPoint: %+v", evt)
		}
		if !evt.Time.Equal(time.Unix(1719836400, 0)) {
			t.Errorf("time: %v", evt.Time)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickByTickMidPoint")
	}
}

// TestDispatchProto_TickByTick_WrongSubMessage proves the negative case
// described in decoder.py: a tickType whose matching oneof sub-message is
// absent (here, tickType=BidAsk but only historicalTickLast is populated)
// fires nothing, exactly like the official handler's per-branch HasField
// guard. A naive decoder that ignored tickType and always looked at
// whichever sub-message was populated would incorrectly fire an event here.
func TestDispatchProto_TickByTick_WrongSubMessage(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(14),
		TickType: proto.Int32(event.TickByTickBidAsk),
		Tick: &protopb.TickByTickData_HistoricalTickLast{
			HistoricalTickLast: &protopb.HistoricalTickLast{
				Time:  proto.Int64(1719836500),
				Price: proto.Float64(1),
				Size:  proto.String("1"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		t.Fatalf("expected no event for tickType/sub-message mismatch, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
	}
}

// TestDispatchProto_TickByTick_None proves tickType=0 (None) is a no-op,
// matching the official handler's bare `pass`.
func TestDispatchProto_TickByTick_None(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.TickByTickData{
		ReqId:    proto.Int32(15),
		TickType: proto.Int32(event.TickByTickNone),
	}
	d.Dispatch(protoMsg(t, protocol.InTickByTick, msg))

	select {
	case evt := <-recv.tickByTick:
		t.Fatalf("expected no event for tickType=None, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestDispatchProto_HistoricalSchedule(t *testing.T) {
	d, recv := newHistoricalDispatcher(t)

	msg := &protopb.HistoricalSchedule{
		ReqId:         proto.Int32(16),
		StartDateTime: proto.String("20250701-09:30:00"),
		EndDateTime:   proto.String("20250701-16:00:00"),
		TimeZone:      proto.String("US/Eastern"),
		HistoricalSessions: []*protopb.HistoricalSession{
			{StartDateTime: proto.String("20250701-09:30:00"), EndDateTime: proto.String("20250701-16:00:00"), RefDate: proto.String("20250701")},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalSchedule, msg))

	select {
	case evt := <-recv.schedules:
		if evt.ReqID != 16 || evt.StartDateTime != "20250701-09:30:00" || evt.EndDateTime != "20250701-16:00:00" || evt.TimeZone != "US/Eastern" {
			t.Fatalf("got %+v", evt)
		}
		if len(evt.Sessions) != 1 || evt.Sessions[0].RefDate != "20250701" {
			t.Errorf("sessions: %+v", evt.Sessions)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalSchedule")
	}
}
