package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// Tests in this file target the Phase 4a server-version gates in
// [177,200]: they construct dispatchers at serverVersion 200 (and, where
// the gate matters, 176) and verify the field layout matches the official
// decoder for that negotiated version.

func TestDispatch_ErrMsg_ErrorTime200(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 200, testLogger(), Callbacks{})

	// ErrMsg at server >= 194 (ERROR_TIME): no leading version field;
	// reqID, code, msg, advancedOrderRejectJson, errorTime (epoch millis).
	d.Dispatch(encodeMsg(protocol.InErrMsg, -1, 200, "test error", "", int64(1700000000123)))

	select {
	case err := <-recv.errs:
		if err.ReqID != -1 {
			t.Errorf("reqID = %d, want -1", err.ReqID)
		}
		if err.Code != 200 {
			t.Errorf("code = %d, want 200", err.Code)
		}
		want := time.UnixMilli(1700000000123)
		if !err.ErrorTime.Equal(want) {
			t.Errorf("errorTime = %v, want %v", err.ErrorTime, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for error event")
	}
}

func TestDispatch_HistoricalData_200_NoLegacyEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 200, testLogger(), Callbacks{})

	// historicalData at server >= 196 (HISTORICAL_DATA_END): no
	// startDate/endDate fields; reqID, count, then bars. The final bar
	// must NOT carry Done=true.
	d.Dispatch(encodeMsg(protocol.InHistoricalData,
		1,                                                           // reqID
		1,                                                           // count
		"20250101", 100.0, 101.0, 99.0, 100.5, "1000", "100.25", 50, // bar
	))

	select {
	case bar := <-recv.bars:
		if bar.ReqID != 1 {
			t.Errorf("reqID = %d, want 1", bar.ReqID)
		}
		if bar.Done {
			t.Error("bar.Done = true, want false (server >= 196 delivers Done via historicalDataEnd)")
		}
		if bar.Date != "20250101" {
			t.Errorf("date = %q, want 20250101", bar.Date)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for bar event")
	}

	// historicalDataEnd (IN 108): reqId, startDateStr, endDateStr.
	d.Dispatch(encodeMsg(protocol.InHistoricalDataEnd, 1, "20250101", "20250101"))

	select {
	case bar := <-recv.bars:
		if bar.ReqID != 1 || !bar.Done {
			t.Errorf("historicalDataEnd bar = %+v, want ReqID=1 Done=true", bar)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalDataEnd event")
	}
}

func TestDispatch_ExecutionData_200_NewFields(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 200, testLogger(), Callbacks{})

	// executionData at server >= 198 (SUBMITTER, which implies >= 178
	// PENDING_PRICE_REVISION): both trailing fields are present.
	d.Dispatch(encodeMsg(protocol.InExecutionData,
		1,                   // version (unread, always present on the wire)
		1,                   // reqID
		100,                 // orderID
		12345,               // conID
		"AAPL",              // symbol
		"STK",               // secType
		"",                  // lastTradeDateOrContractMonth
		0.0,                 // strike
		"",                  // right
		"",                  // multiplier
		"SMART",             // exchange (contract)
		"USD",               // currency
		"",                  // localSymbol
		"",                  // tradingClass
		"exec1",             // execID
		"20250101-10:00:00", // execTime
		"DU123",             // account
		"NYSE",              // exchange (execution)
		"BOT",               // side
		"100",               // shares
		150.25,              // price
		999,                 // permID
		1,                   // clientID
		0,                   // liquidation
		"100",               // cumQty
		150.25,              // avgPrice
		"",                  // orderRef
		"",                  // evRule
		0.0,                 // evMultiplier
		"",                  // modelCode
		1,                   // lastLiquidity
		1,                   // pendingPriceRevision (bool true)
		"trader1",           // submitter
	))

	select {
	case exec := <-recv.executions:
		if !exec.PendingPriceRevision {
			t.Error("pendingPriceRevision = false, want true")
		}
		if exec.Submitter != "trader1" {
			t.Errorf("submitter = %q, want trader1", exec.Submitter)
		}
		if exec.ExecID != "exec1" {
			t.Errorf("execID = %q, want exec1", exec.ExecID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for execution event")
	}
}

func TestDispatch_ExecutionData_176_NoNewFields(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// Same message, but at server 176 (< 178 PENDING_PRICE_REVISION): the
	// trailing pendingPriceRevision/submitter fields are absent from the
	// wire and must not be read.
	d.Dispatch(encodeMsg(protocol.InExecutionData,
		1, 1, 100, 12345, "AAPL", "STK", "", 0.0, "", "", "SMART", "USD", "", "",
		"exec1", "20250101-10:00:00", "DU123", "NYSE", "BOT", "100", 150.25,
		999, 1, 0, "100", 150.25, "", "", 0.0, "", 1,
	))

	select {
	case exec := <-recv.executions:
		if exec.PendingPriceRevision {
			t.Error("pendingPriceRevision = true, want false (absent below server 178)")
		}
		if exec.Submitter != "" {
			t.Errorf("submitter = %q, want empty (absent below server 198)", exec.Submitter)
		}
		if exec.ExecID != "exec1" {
			t.Errorf("execID = %q, want exec1", exec.ExecID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for execution event")
	}

	select {
	case e := <-recv.errs:
		t.Fatalf("unexpected error event (likely field misalignment): %+v", e)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestDispatch_ContractData_200_NewFields(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 200, testLogger(), Callbacks{})

	d.Dispatch(encodeMsg(protocol.InContractData,
		1,                    // reqID
		"AAPL",               // symbol
		"STK",                // secType
		"",                   // lastTradeDateOrContractMonth
		"20250321",           // lastTradeDate (LAST_TRADE_DATE=182)
		0.0,                  // strike
		"",                   // right
		"SMART",              // exchange
		"USD",                // currency
		"AAPL",               // localSymbol
		"NMS",                // marketName
		"AAPL",               // tradingClass
		265598,               // conID
		0.01,                 // minTick
		"",                   // multiplier
		"ACTIVETIM,ADJUST",   // orderTypes
		"SMART,NYSE",         // validExchanges
		1,                    // priceMagnifier
		0,                    // underConID
		"Apple Inc",          // longName
		"NASDAQ",             // primaryExchange
		"",                   // contractMonth
		"Technology",         // industry
		"",                   // category
		"",                   // subcategory
		"US/Eastern",         // timeZoneID
		"20250101:0930-1600", // tradingHours
		"20250101:0930-1600", // liquidHours
		"",                   // evRule
		0.0,                  // evMultiplier
		0,                    // secIdListCount
		1,                    // aggGroup
		"",                   // underSymbol
		"",                   // underSecType
		"26",                 // marketRuleIds
		"20250321",           // realExpirationDate
		"COMMON",             // stockType
		"1",                  // minSize
		"1",                  // sizeIncrement
		"100",                // suggestedSizeIncrement
		1,                    // ineligibilityReasonsCount
		"SOME_ID",            // ineligibilityReason.id
		"Some description",   // ineligibilityReason.description
	))

	select {
	case cd := <-recv.contracts:
		if cd.ReqID != 1 {
			t.Errorf("reqID = %d, want 1", cd.ReqID)
		}
		if cd.Symbol != "AAPL" || cd.SecType != "STK" {
			t.Errorf("symbol/secType = %q/%q, want AAPL/STK", cd.Symbol, cd.SecType)
		}
		if cd.LastTradeDate != "20250321" {
			t.Errorf("lastTradeDate = %q, want 20250321", cd.LastTradeDate)
		}
		if cd.LongName != "Apple Inc" {
			t.Errorf("longName = %q, want Apple Inc", cd.LongName)
		}
		if cd.ConID != 265598 {
			t.Errorf("conID = %d, want 265598", cd.ConID)
		}
		if cd.TimeZoneID != "US/Eastern" {
			t.Errorf("timeZoneID = %q, want US/Eastern", cd.TimeZoneID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for contract details event")
	}

	select {
	case e := <-recv.errs:
		t.Fatalf("unexpected error event (likely field misalignment): %+v", e)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestDispatch_CurrentTimeInMillis(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 200, testLogger(), Callbacks{})

	d.Dispatch(encodeMsg(protocol.InCurrentTimeInMillis, int64(1700000000123)))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeServerTime {
			t.Errorf("type = %v, want SystemTypeServerTime", evt.Type)
		}
		want := time.UnixMilli(1700000000123)
		if !evt.ServerTime.Equal(want) {
			t.Errorf("serverTime = %v, want %v", evt.ServerTime, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for system event")
	}
}
