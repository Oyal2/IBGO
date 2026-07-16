package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithMulti() (Channels, chan event.PositionMulti, chan event.AccountMulti, chan event.System) {
	positionsMulti := make(chan event.PositionMulti, 8)
	accountMulti := make(chan event.AccountMulti, 8)
	system := make(chan event.System, 8)
	ch := Channels{
		Ticks:          make(chan event.Tick, 16),
		Orders:         make(chan event.Order, 16),
		Bars:           make(chan event.Bar, 16),
		Errors:         make(chan event.IBError, 16),
		Positions:      make(chan event.Position, 16),
		Account:        make(chan event.Account, 16),
		System:         system,
		Contracts:      make(chan event.ContractDetails, 16),
		PositionsMulti: positionsMulti,
		AccountMulti:   accountMulti,
	}
	return ch, positionsMulti, accountMulti, system
}

func TestDispatch_PositionMulti(t *testing.T) {
	ch, positionsMulti, _, _ := testChannelsWithMulti()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// positionMulti: msgType=71, version, reqId, account, conId, symbol,
	// secType, lastTradeDateOrContractMonth, strike, right, multiplier,
	// exchange, currency, localSymbol, tradingClass, position, avgCost,
	// modelCode
	d.Dispatch(encodeMsg(protocol.InPositionMulti, 1, 201, "DU123",
		265598, "AAPL", "STK", "", 0.0, "", "", "SMART", "USD", "AAPL", "AAPL",
		"100", 150.25, "TECH"))

	select {
	case evt := <-positionsMulti:
		if evt.ReqID != 201 || evt.Account != "DU123" || evt.ConID != 265598 ||
			evt.Symbol != "AAPL" || evt.SecType != "STK" || evt.Exchange != "SMART" ||
			evt.Currency != "USD" || evt.LocalSymbol != "AAPL" || evt.TradingClass != "AAPL" ||
			evt.Position != "100" || evt.AvgCost != 150.25 || evt.ModelCode != "TECH" || evt.Done {
			t.Errorf("positionMulti = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for positionMulti")
	}
}

func TestDispatch_PositionMultiEnd(t *testing.T) {
	ch, positionsMulti, _, _ := testChannelsWithMulti()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// positionMultiEnd: msgType=72, version, reqId
	d.Dispatch(encodeMsg(protocol.InPositionMultiEnd, 1, 201))

	select {
	case evt := <-positionsMulti:
		if !evt.Done || evt.ReqID != 201 {
			t.Errorf("positionMultiEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for positionMultiEnd")
	}
}

func TestDispatch_AccountUpdateMulti(t *testing.T) {
	ch, _, accountMulti, _ := testChannelsWithMulti()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// accountUpdateMulti: msgType=73, version, reqId, account, modelCode, key,
	// value, currency
	d.Dispatch(encodeMsg(protocol.InAccountUpdateMulti, 1, 203, "DU123", "TECH",
		"NetLiquidation", "100000", "USD"))

	select {
	case evt := <-accountMulti:
		if evt.ReqID != 203 || evt.Account != "DU123" || evt.ModelCode != "TECH" ||
			evt.Key != "NetLiquidation" || evt.Value != "100000" || evt.Currency != "USD" || evt.Done {
			t.Errorf("accountUpdateMulti = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountUpdateMulti")
	}
}

func TestDispatch_AccountUpdateMultiEnd(t *testing.T) {
	ch, _, accountMulti, _ := testChannelsWithMulti()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// accountUpdateMultiEnd: msgType=74, version, reqId
	d.Dispatch(encodeMsg(protocol.InAccountUpdateMultiEnd, 1, 203))

	select {
	case evt := <-accountMulti:
		if !evt.Done || evt.ReqID != 203 {
			t.Errorf("accountUpdateMultiEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountUpdateMultiEnd")
	}
}

func TestDispatch_UserInfo(t *testing.T) {
	ch, _, _, system := testChannelsWithMulti()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// userInfo: msgType=107, reqId, whiteBrandingId (no version field)
	d.Dispatch(encodeMsg(protocol.InUserInfo, 206, "wb-123"))

	select {
	case evt := <-system:
		if evt.Type != event.SystemTypeUserInfo || evt.ReqID != 206 || evt.Message != "wb-123" {
			t.Errorf("userInfo = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for userInfo")
	}
}
