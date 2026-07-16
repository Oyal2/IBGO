package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithTickByTick() (Channels, chan event.TickByTick, chan event.HistoricalTicks) {
	tbt := make(chan event.TickByTick, 16)
	hist := make(chan event.HistoricalTicks, 4)
	ch := Channels{
		Ticks:           make(chan event.Tick, 16),
		Orders:          make(chan event.Order, 16),
		Bars:            make(chan event.Bar, 16),
		Errors:          make(chan event.IBError, 16),
		Positions:       make(chan event.Position, 16),
		Account:         make(chan event.Account, 16),
		System:          make(chan event.System, 16),
		Contracts:       make(chan event.ContractDetails, 16),
		TickByTick:      tbt,
		HistoricalTicks: hist,
	}
	return ch, tbt, hist
}

func TestDispatch_TickByTickLast(t *testing.T) {
	ch, tbt, _ := testChannelsWithTickByTick()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=99, reqId, tickType=1(Last), time, price, size, mask(3),
	// exchange, specialConditions
	d.Dispatch(encodeMsg(protocol.InTickByTick, 41, 1, int64(1735825800),
		189.25, 100.0, 3, "NSDQ", "T"))

	select {
	case evt := <-tbt:
		if evt.Type != event.TickByTickLast || evt.ReqID != 41 ||
			evt.Price != 189.25 || evt.Size != "100" ||
			!evt.PastLimit || !evt.Unreported ||
			evt.Exchange != "NSDQ" || evt.SpecialConditions != "T" ||
			evt.Time.Unix() != 1735825800 {
			t.Errorf("tick = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick-by-tick Last")
	}
}

func TestDispatch_TickByTickBidAsk(t *testing.T) {
	ch, tbt, _ := testChannelsWithTickByTick()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=99, reqId, tickType=3(BidAsk), time, bidPrice, askPrice,
	// bidSize, askSize, mask(1 = bidPastLow)
	d.Dispatch(encodeMsg(protocol.InTickByTick, 42, 3, int64(1735825801),
		189.24, 189.26, 200.0, 300.0, 1))

	select {
	case evt := <-tbt:
		if evt.Type != event.TickByTickBidAsk ||
			evt.BidPrice != 189.24 || evt.AskPrice != 189.26 ||
			evt.BidSize != "200" || evt.AskSize != "300" ||
			!evt.BidPastLow || evt.AskPastHigh {
			t.Errorf("tick = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick-by-tick BidAsk")
	}
}

func TestDispatch_TickByTickMidPoint(t *testing.T) {
	ch, tbt, _ := testChannelsWithTickByTick()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=99, reqId, tickType=4(MidPoint), time, midPoint
	d.Dispatch(encodeMsg(protocol.InTickByTick, 43, 4, int64(1735825802), 189.255))

	select {
	case evt := <-tbt:
		if evt.Type != event.TickByTickMidPoint || evt.MidPoint != 189.255 {
			t.Errorf("tick = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick-by-tick MidPoint")
	}
}

func TestDispatch_HistoricalTicksLast(t *testing.T) {
	ch, _, hist := testChannelsWithTickByTick()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=98, reqId, count=2, then per tick:
	// time, mask, price, size, exchange, specialConditions; then done
	d.Dispatch(encodeMsg(protocol.InHistoricalTicksLast, 43, 2,
		int64(1735825800), 1, 189.25, 100.0, "NSDQ", "",
		int64(1735825801), 0, 189.30, 50.0, "ARCA", "T",
		1)) // done

	select {
	case evt := <-hist:
		if evt.ReqID != 43 || !evt.Done || len(evt.Last) != 2 {
			t.Fatalf("batch = %+v", evt)
		}
		t0, t1 := evt.Last[0], evt.Last[1]
		if t0.Price != 189.25 || t0.Size != "100" || !t0.PastLimit || t0.Exchange != "NSDQ" {
			t.Errorf("tick[0] = %+v", t0)
		}
		if t1.Price != 189.30 || t1.Size != "50" || t1.PastLimit || t1.SpecialConditions != "T" {
			t.Errorf("tick[1] = %+v", t1)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historical ticks")
	}
}

func TestDispatch_HistoricalTicksBidAsk(t *testing.T) {
	ch, _, hist := testChannelsWithTickByTick()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=97, reqId, count=1, time, mask(3), priceBid, priceAsk,
	// sizeBid, sizeAsk, done
	d.Dispatch(encodeMsg(protocol.InHistoricalTicksBidAsk, 44, 1,
		int64(1735825800), 3, 189.24, 189.26, 200.0, 300.0,
		0)) // not done

	select {
	case evt := <-hist:
		if evt.Done || len(evt.BidAsk) != 1 {
			t.Fatalf("batch = %+v", evt)
		}
		tk := evt.BidAsk[0]
		if tk.BidPrice != 189.24 || tk.AskPrice != 189.26 ||
			tk.BidSize != "200" || tk.AskSize != "300" ||
			!tk.AskPastHigh || !tk.BidPastLow {
			t.Errorf("tick = %+v", tk)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historical bid/ask ticks")
	}
}
