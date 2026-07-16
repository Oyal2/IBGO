package dispatcher

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithPnL() (Channels, chan event.PnL, chan event.Tick, chan event.IBError) {
	pnl := make(chan event.PnL, 16)
	ticks := make(chan event.Tick, 16)
	errs := make(chan event.IBError, 16)
	ch := Channels{
		Ticks:     ticks,
		Orders:    make(chan event.Order, 16),
		Bars:      make(chan event.Bar, 16),
		Errors:    errs,
		Positions: make(chan event.Position, 16),
		Account:   make(chan event.Account, 16),
		System:    make(chan event.System, 16),
		Contracts: make(chan event.ContractDetails, 16),
		PnL:       pnl,
	}
	return ch, pnl, ticks, errs
}

func TestDispatch_PnL(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// pnl: msgType=94, reqId, dailyPnL, unrealizedPnL, realizedPnL
	d.Dispatch(encodeMsg(protocol.InPnL, 17, 125.5, -30.25, 10.0))

	select {
	case evt := <-pnl:
		if evt.ReqID != 17 || evt.DailyPnL != 125.5 || evt.UnrealizedPnL != -30.25 || evt.RealizedPnL != 10.0 {
			t.Errorf("PnL = %+v, want reqID=17 daily=125.5 unrealized=-30.25 realized=10", evt)
		}
		if evt.Single {
			t.Error("Single = true on account-level PnL")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnL event")
	}
}

func TestDispatch_PnLSingle(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// pnlSingle: msgType=95, reqId, pos, dailyPnL, unrealized, realized, value
	d.Dispatch(encodeMsg(protocol.InPnLSingle, 18, 100.0, 5.5, 1.25, 0.0, 15000.0))

	select {
	case evt := <-pnl:
		if !evt.Single {
			t.Error("Single = false on pnlSingle")
		}
		if evt.ReqID != 18 || evt.Position != "100" || evt.DailyPnL != 5.5 || evt.Value != 15000.0 {
			t.Errorf("PnLSingle = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnLSingle event")
	}
}

func TestDispatch_TickOptionComputation(t *testing.T) {
	ch, _, ticks, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// serverVersion 176 >= 156: no version field, tickAttrib present.
	// msgType=21, reqId, tickType, tickAttrib, impliedVol, delta,
	// optPrice, pvDividend, gamma, vega, theta, undPrice
	d.Dispatch(encodeMsg(protocol.InTickOptionComputation,
		9, 13, 1, 0.25, 0.6, 5.5, 0.1, 0.02, 0.15, -0.05, 150.0))

	select {
	case evt := <-ticks:
		if evt.Greeks == nil {
			t.Fatal("Greeks = nil")
		}
		g := evt.Greeks
		if evt.ReqID != 9 || evt.TickType != 13 || g.TickAttrib != 1 ||
			g.ImpliedVol != 0.25 || g.Delta != 0.6 || g.OptPrice != 5.5 ||
			g.Gamma != 0.02 || g.UndPrice != 150.0 {
			t.Errorf("greeks tick = %+v greeks=%+v", evt, g)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for greeks tick")
	}
}

func TestDispatch_TickOptionComputation_NotComputed(t *testing.T) {
	ch, _, ticks, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// impliedVol=-1 and delta=-2 are the official "not computed" markers.
	d.Dispatch(encodeMsg(protocol.InTickOptionComputation,
		9, 13, 0, -1.0, -2.0, -1.0, -1.0, 0.0, 0.0, 0.0, 0.0))

	evt := <-ticks
	g := evt.Greeks
	if g.ImpliedVol != math.MaxFloat64 || g.Delta != math.MaxFloat64 ||
		g.OptPrice != math.MaxFloat64 || g.PvDividend != math.MaxFloat64 {
		t.Errorf("not-computed values not normalized to unset: %+v", g)
	}
}

func TestDispatch_TickReqParams(t *testing.T) {
	ch, _, ticks, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=81, tickerId, minTick, bboExchange, snapshotPermissions
	d.Dispatch(encodeMsg(protocol.InTickReqParams, 3, 0.01, "a6", 3))

	select {
	case evt := <-ticks:
		if evt.TickType != event.TickTypeReqParams || evt.ReqParams == nil {
			t.Fatalf("tick = %+v, want TickTypeReqParams with params", evt)
		}
		p := evt.ReqParams
		if evt.ReqID != 3 || p.MinTick != 0.01 || p.BBOExchange != "a6" || p.SnapshotPermissions != 3 {
			t.Errorf("params = %+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickReqParams")
	}
}

func TestDispatch_UnderrunEmitsBadMessage(t *testing.T) {
	ch, _, _, errs := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// A pnlSingle message truncated after reqId — the handler needs six
	// fields and must flag the message as malformed.
	d.Dispatch(encodeMsg(protocol.InPnLSingle, 18))

	select {
	case evt := <-errs:
		if evt.Code != badMessageCode {
			t.Errorf("error code = %d, want %d", evt.Code, badMessageCode)
		}
	case <-time.After(time.Second):
		t.Fatal("truncated message did not produce a BAD_MESSAGE error")
	}
}
