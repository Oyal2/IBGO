package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithScanner() (Channels, chan event.ScannerData, chan event.ScannerParameters) {
	scannerData := make(chan event.ScannerData, 8)
	scannerParams := make(chan event.ScannerParameters, 4)
	ch := Channels{
		Ticks:         make(chan event.Tick, 16),
		Orders:        make(chan event.Order, 16),
		Bars:          make(chan event.Bar, 16),
		Errors:        make(chan event.IBError, 16),
		Positions:     make(chan event.Position, 16),
		Account:       make(chan event.Account, 16),
		System:        make(chan event.System, 16),
		Contracts:     make(chan event.ContractDetails, 16),
		ScannerData:   scannerData,
		ScannerParams: scannerParams,
	}
	return ch, scannerData, scannerParams
}

func TestDispatch_ScannerData(t *testing.T) {
	ch, scannerData, _ := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// msgType=20, version, reqId, numberOfElements, then per element:
	// rank, conId, symbol, secType, lastTradeDateOrContractMonth, strike,
	// right, exchange, currency, localSymbol, marketName, tradingClass,
	// distance, benchmark, projection, legsStr
	d.Dispatch(encodeMsg(protocol.InScannerData, 3, 61, 2,
		1, 265598, "AAPL", "STK", "", "", "", "SMART", "USD", "AAPL", "NMS", "AAPL",
		"", "", "", "",
		2, 76792991, "TSLA", "STK", "", 0.0, "", "SMART", "USD", "TSLA", "NMS", "TSLA",
		"distance", "benchmark", "projection", "legs"))

	select {
	case evt := <-scannerData:
		if evt.ReqID != 61 || evt.Rank != 1 || evt.ConID != 265598 ||
			evt.Symbol != "AAPL" || evt.SecType != "STK" || evt.Exchange != "SMART" ||
			evt.Currency != "USD" || evt.LocalSymbol != "AAPL" || evt.MarketName != "NMS" ||
			evt.TradingClass != "AAPL" || evt.Strike != 0 || evt.Done {
			t.Errorf("row[0] = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data row 0")
	}

	select {
	case evt := <-scannerData:
		if evt.ReqID != 61 || evt.Rank != 2 || evt.ConID != 76792991 ||
			evt.Symbol != "TSLA" || evt.Distance != "distance" ||
			evt.Benchmark != "benchmark" || evt.Projection != "projection" ||
			evt.LegsStr != "legs" || evt.Done {
			t.Errorf("row[1] = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data row 1")
	}

	select {
	case evt := <-scannerData:
		if !evt.Done || evt.ReqID != 61 || evt.Symbol != "" {
			t.Errorf("end event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data end")
	}
}

func TestDispatch_ScannerParameters(t *testing.T) {
	ch, _, scannerParams := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	const xml = "<?xml version=\"1.0\" encoding=\"UTF-8\"?><ScanParameterResponse/>"

	// msgType=19, version, xml
	d.Dispatch(encodeMsg(protocol.InScannerParameters, 3, xml))

	select {
	case evt := <-scannerParams:
		if evt.XML != xml {
			t.Errorf("xml = %q, want %q", evt.XML, xml)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner parameters")
	}
}
