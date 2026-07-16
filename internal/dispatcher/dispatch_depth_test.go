package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithDepth() (Channels, chan event.MarketDepth, chan event.DepthExchanges) {
	depth := make(chan event.MarketDepth, 16)
	exchanges := make(chan event.DepthExchanges, 4)
	ch := Channels{
		Ticks:          make(chan event.Tick, 16),
		Orders:         make(chan event.Order, 16),
		Bars:           make(chan event.Bar, 16),
		Errors:         make(chan event.IBError, 16),
		Positions:      make(chan event.Position, 16),
		Account:        make(chan event.Account, 16),
		System:         make(chan event.System, 16),
		Contracts:      make(chan event.ContractDetails, 16),
		Depth:          depth,
		DepthExchanges: exchanges,
	}
	return ch, depth, exchanges
}

func TestDispatch_MarketDepth(t *testing.T) {
	ch, depth, _ := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// L1: msgType=12, version, reqId, position, operation, side, price, size
	d.Dispatch(encodeMsg(protocol.InMarketDepth, 1, 31, 2, 1, 0, 4501.25, 15.0))

	select {
	case evt := <-depth:
		if evt.IsL2 {
			t.Error("IsL2 = true on L1 update")
		}
		if evt.ReqID != 31 || evt.Position != 2 || evt.Operation != event.DepthUpdate ||
			evt.Side != event.DepthAsk || evt.Price != 4501.25 || evt.Size != "15" {
			t.Errorf("depth = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L1 depth")
	}
}

func TestDispatch_MarketDepthL2(t *testing.T) {
	ch, depth, _ := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// L2: msgType=13, version, reqId, position, marketMaker, operation,
	// side, price, size, isSmartDepth (server >= 146)
	d.Dispatch(encodeMsg(protocol.InMarketDepthL2, 1, 32, 0, "NSDQ", 0, 1, 189.51, 300.0, 1))

	select {
	case evt := <-depth:
		if !evt.IsL2 {
			t.Error("IsL2 = false on L2 update")
		}
		if evt.ReqID != 32 || evt.Position != 0 || evt.MarketMaker != "NSDQ" ||
			evt.Operation != event.DepthInsert || evt.Side != event.DepthBid ||
			evt.Price != 189.51 || evt.Size != "300" || !evt.IsSmartDepth {
			t.Errorf("depth L2 = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for L2 depth")
	}
}

func TestDispatch_MktDepthExchanges(t *testing.T) {
	ch, _, exchanges := testChannelsWithDepth()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=80, count, then per description (server >= 120):
	// exchange, secType, listingExch, serviceDataType, aggGroup
	d.Dispatch(encodeMsg(protocol.InMktDepthExchanges, 2,
		"ISLAND", "STK", "NASDAQ", "Deep2", 1,
		"CME", "FUT", "CME", "Deep", 2))

	select {
	case evt := <-exchanges:
		if len(evt.Descriptions) != 2 {
			t.Fatalf("descriptions = %d, want 2", len(evt.Descriptions))
		}
		d0 := evt.Descriptions[0]
		if d0.Exchange != "ISLAND" || d0.SecType != "STK" || d0.ListingExch != "NASDAQ" ||
			d0.ServiceDataType != "Deep2" || d0.AggGroup != 1 {
			t.Errorf("description[0] = %+v", d0)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for depth exchanges")
	}
}

func TestDispatch_RerouteMktDepth(t *testing.T) {
	ch, _, _ := testChannelsWithDepth()
	system := make(chan event.System, 4)
	ch.System = system
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=92, reqId, conId, exchange
	d.Dispatch(encodeMsg(protocol.InRerouteMktDepthReq, 7, 265598, "ISLAND"))

	select {
	case evt := <-system:
		if evt.Type != event.SystemTypeRerouteMktDepth ||
			evt.ReqID != 7 || evt.ConID != 265598 || evt.Exchange != "ISLAND" {
			t.Errorf("reroute = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for reroute event")
	}
}
