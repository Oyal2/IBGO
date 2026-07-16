package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithOptChains() (Channels, chan event.OptionChainParams, chan event.HeadTimestamp, chan event.Histogram, chan event.HistoricalSchedule) {
	chains := make(chan event.OptionChainParams, 8)
	heads := make(chan event.HeadTimestamp, 4)
	histograms := make(chan event.Histogram, 4)
	schedules := make(chan event.HistoricalSchedule, 4)
	ch := Channels{
		Ticks:          make(chan event.Tick, 16),
		Orders:         make(chan event.Order, 16),
		Bars:           make(chan event.Bar, 16),
		Errors:         make(chan event.IBError, 16),
		Positions:      make(chan event.Position, 16),
		Account:        make(chan event.Account, 16),
		System:         make(chan event.System, 16),
		Contracts:      make(chan event.ContractDetails, 16),
		OptionChains:   chains,
		HeadTimestamps: heads,
		Histograms:     histograms,
		Schedules:      schedules,
	}
	return ch, chains, heads, histograms, schedules
}

func TestDispatch_SecDefOptParams(t *testing.T) {
	ch, chains, _, _, _ := testChannelsWithOptChains()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=75, reqId, exchange, underlyingConId, tradingClass,
	// multiplier, expCount, expirations..., strikeCount, strikes...
	d.Dispatch(encodeMsg(protocol.InSecurityDefOptParams, 53, "SMART", 265598,
		"AAPL", "100", 2, "20250620", "20250718", 3, 180.0, 190.0, 200.0))
	// msgType=76 end
	d.Dispatch(encodeMsg(protocol.InSecurityDefOptParamsEnd, 53))

	select {
	case evt := <-chains:
		if evt.ReqID != 53 || evt.Exchange != "SMART" || evt.UnderlyingConID != 265598 ||
			evt.TradingClass != "AAPL" || evt.Multiplier != "100" || evt.Done {
			t.Errorf("params = %+v", evt)
		}
		if len(evt.Expirations) != 2 || evt.Expirations[1] != "20250718" {
			t.Errorf("expirations = %v", evt.Expirations)
		}
		if len(evt.Strikes) != 3 || evt.Strikes[0] != 180.0 || evt.Strikes[2] != 200.0 {
			t.Errorf("strikes = %v", evt.Strikes)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for option chain params")
	}

	select {
	case evt := <-chains:
		if !evt.Done || evt.ReqID != 53 {
			t.Errorf("end event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for option chain end")
	}
}

func TestDispatch_HeadTimestamp(t *testing.T) {
	ch, _, heads, _, _ := testChannelsWithOptChains()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=88, reqId, headTimestamp
	d.Dispatch(encodeMsg(protocol.InHeadTimestamp, 54, "20050103  09:30:00"))

	select {
	case evt := <-heads:
		if evt.ReqID != 54 || evt.Time != "20050103  09:30:00" {
			t.Errorf("head timestamp = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for head timestamp")
	}
}

func TestDispatch_HistogramData(t *testing.T) {
	ch, _, _, histograms, _ := testChannelsWithOptChains()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=89, reqId, numPoints, then price/size pairs
	d.Dispatch(encodeMsg(protocol.InHistogramData, 55, 2, 189.0, 1000.0, 190.0, 2500.0))

	select {
	case evt := <-histograms:
		if evt.ReqID != 55 || len(evt.Entries) != 2 {
			t.Fatalf("histogram = %+v", evt)
		}
		if evt.Entries[1].Price != 190.0 || evt.Entries[1].Size != "2500" {
			t.Errorf("entry[1] = %+v", evt.Entries[1])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for histogram")
	}
}

func TestDispatch_HistoricalSchedule(t *testing.T) {
	ch, _, _, _, schedules := testChannelsWithOptChains()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=106, reqId, start, end, timeZone, sessionsCount,
	// then per session: start, end, refDate
	d.Dispatch(encodeMsg(protocol.InHistoricalSchedule, 56,
		"20250106 09:30:00", "20250107 16:00:00", "US/Eastern", 2,
		"20250106 09:30:00", "20250106 16:00:00", "20250106",
		"20250107 09:30:00", "20250107 16:00:00", "20250107"))

	select {
	case evt := <-schedules:
		if evt.ReqID != 56 || evt.TimeZone != "US/Eastern" || len(evt.Sessions) != 2 {
			t.Fatalf("schedule = %+v", evt)
		}
		if evt.Sessions[1].RefDate != "20250107" {
			t.Errorf("session[1] = %+v", evt.Sessions[1])
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for schedule")
	}
}
