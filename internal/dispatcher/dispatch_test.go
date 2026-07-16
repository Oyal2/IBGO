package dispatcher

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// testChannels creates a set of buffered channels for testing.
func testChannels() (Channels, *testRecv) {
	ticks := make(chan event.Tick, 64)
	orders := make(chan event.Order, 64)
	bars := make(chan event.Bar, 64)
	errs := make(chan event.IBError, 64)
	positions := make(chan event.Position, 64)
	account := make(chan event.Account, 64)
	system := make(chan event.System, 64)
	contracts := make(chan event.ContractDetails, 64)
	executions := make(chan event.Execution, 64)
	commissions := make(chan event.Commission, 64)
	tickByTick := make(chan event.TickByTick, 64)
	historicalTicks := make(chan event.HistoricalTicks, 64)
	headTimestamps := make(chan event.HeadTimestamp, 64)
	histograms := make(chan event.Histogram, 64)
	schedules := make(chan event.HistoricalSchedule, 64)

	ch := Channels{
		Ticks: ticks, Orders: orders, Bars: bars, Errors: errs,
		Positions: positions, Account: account, System: system, Contracts: contracts,
		Executions: executions, Commissions: commissions,
		TickByTick: tickByTick, HistoricalTicks: historicalTicks,
		HeadTimestamps: headTimestamps, Histograms: histograms, Schedules: schedules,
	}

	recv := &testRecv{
		ticks: ticks, orders: orders, bars: bars, errs: errs,
		positions: positions, account: account, system: system, contracts: contracts,
		executions: executions, commissions: commissions,
		tickByTick: tickByTick, historicalTicks: historicalTicks,
		headTimestamps: headTimestamps, histograms: histograms, schedules: schedules,
	}

	return ch, recv
}

// testRecv provides read access to the test channels.
type testRecv struct {
	ticks           chan event.Tick
	orders          chan event.Order
	bars            chan event.Bar
	errs            chan event.IBError
	positions       chan event.Position
	account         chan event.Account
	system          chan event.System
	contracts       chan event.ContractDetails
	executions      chan event.Execution
	commissions     chan event.Commission
	tickByTick      chan event.TickByTick
	historicalTicks chan event.HistoricalTicks
	headTimestamps  chan event.HeadTimestamp
	histograms      chan event.Histogram
	schedules       chan event.HistoricalSchedule
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// encodeMsg builds a NUL-delimited message from int and string fields.
func encodeMsg(fields ...any) []byte {
	e := protocol.NewEncoder()
	for _, f := range fields {
		switch v := f.(type) {
		case int:
			e.Int(v)
		case int64:
			e.Int64(v)
		case float64:
			e.Float(v)
		case string:
			e.String(v)
		}
	}
	return e.Bytes()
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestDispatch_NextValidID(t *testing.T) {
	ch, recv := testChannels()
	var gotOrderID int
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{OnNextOrderID: func(id int) { gotOrderID = id }})

	// NextValidID: msgType=9, version=1, orderID=42
	d.Dispatch(encodeMsg(protocol.InNextValidID, 1, 42))

	if gotOrderID != 42 {
		t.Errorf("onNextOrderID got %d, want 42", gotOrderID)
	}

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeReady {
			t.Errorf("system event type = %v, want SystemTypeReady", evt.Type)
		}
		if evt.NextOrderID != 42 {
			t.Errorf("next order ID = %d, want 42", evt.NextOrderID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for system event")
	}
}

func TestDispatch_TickPrice(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// TickPrice: msgType=1, version=6, reqID=100, tickType=4, price=185.50, size=300
	d.Dispatch(encodeMsg(protocol.InTickPrice, 6, 100, 4, 185.50, 300.0))

	select {
	case tick := <-recv.ticks:
		if tick.ReqID != 100 {
			t.Errorf("reqID = %d, want 100", tick.ReqID)
		}
		if tick.TickType != 4 {
			t.Errorf("tickType = %d, want 4", tick.TickType)
		}
		if tick.Price != 185.50 {
			t.Errorf("price = %f, want 185.50", tick.Price)
		}
		if tick.Size != "300" {
			t.Errorf("size = %s, want 300", tick.Size)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick event")
	}
}

func TestDispatch_TickSize(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// TickSize: msgType=2, version=6, reqID=100, tickType=0, size=500
	d.Dispatch(encodeMsg(protocol.InTickSize, 6, 100, 0, 500.0))

	select {
	case tick := <-recv.ticks:
		if tick.ReqID != 100 {
			t.Errorf("reqID = %d, want 100", tick.ReqID)
		}
		if tick.Size != "500" {
			t.Errorf("size = %s, want 500", tick.Size)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick event")
	}
}

func TestDispatch_TickString(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// TickString: msgType=46, version=6, reqID=100, tickType=45, value="1705329600"
	d.Dispatch(encodeMsg(protocol.InTickString, 6, 100, 45, "1705329600"))

	select {
	case tick := <-recv.ticks:
		if tick.Value != "1705329600" {
			t.Errorf("value = %q, want %q", tick.Value, "1705329600")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tick event")
	}
}

func TestDispatch_OrderStatus(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// OrderStatus: orderID=1, status="Filled", filled=100, remaining=0,
	//   avgFill=185.50, permID=123, parentID=0, lastFill=185.50, clientID=1, whyHeld=""
	d.Dispatch(encodeMsg(
		protocol.InOrderStatus,
		1, "Filled", 100.0, 0.0, 185.50, 123, 0, 185.50, 1, "",
	))

	select {
	case ord := <-recv.orders:
		if ord.Type != event.OrderTypeFilled {
			t.Errorf("type = %v, want OrderTypeFilled", ord.Type)
		}
		if ord.OrderID != 1 {
			t.Errorf("orderID = %d, want 1", ord.OrderID)
		}
		if ord.Filled != "100" {
			t.Errorf("filled = %s, want 100", ord.Filled)
		}
		if ord.AvgFillPrice != 185.50 {
			t.Errorf("avgFillPrice = %f, want 185.50", ord.AvgFillPrice)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for order event")
	}
}

func TestDispatch_ErrMsg(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// ErrMsg: msgType=4, version=2, reqID=-1, code=2104, msg="Market data farm connection is OK",
	// advancedOrderRejectJson="" (server 176 >= ADVANCED_ORDER_REJECT=166).
	d.Dispatch(encodeMsg(protocol.InErrMsg, 2, -1, 2104, "Market data farm connection is OK", ""))

	select {
	case err := <-recv.errs:
		if err.ReqID != -1 {
			t.Errorf("reqID = %d, want -1", err.ReqID)
		}
		if err.Code != 2104 {
			t.Errorf("code = %d, want 2104", err.Code)
		}
		if err.Severity != event.ErrorSeverityInfo {
			t.Errorf("severity = %v, want ErrorSeverityInfo", err.Severity)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for error event")
	}
}

func TestDispatch_ErrMsg_System(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// Connectivity lost: code=1100
	d.Dispatch(encodeMsg(protocol.InErrMsg, 2, -1, 1100, "Connectivity between IB and TWS has been lost", ""))

	select {
	case err := <-recv.errs:
		if err.Severity != event.ErrorSeveritySystem {
			t.Errorf("severity = %v, want ErrorSeveritySystem", err.Severity)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for error event")
	}
}

func TestDispatch_AccountValue(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// AcctValue: msgType=6, version=2, key="NetLiquidation", value="100000", currency="USD", account="DU12345"
	d.Dispatch(encodeMsg(protocol.InAcctValue, 2, "NetLiquidation", "100000", "USD", "DU12345"))

	select {
	case acct := <-recv.account:
		if acct.Key != "NetLiquidation" {
			t.Errorf("key = %q, want %q", acct.Key, "NetLiquidation")
		}
		if acct.Value != "100000" {
			t.Errorf("value = %q, want %q", acct.Value, "100000")
		}
		if acct.Currency != "USD" {
			t.Errorf("currency = %q, want %q", acct.Currency, "USD")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for account event")
	}
}

func TestDispatch_PositionEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// PositionEnd: msgType=62, version=1
	d.Dispatch(encodeMsg(protocol.InPositionEnd, 1))

	select {
	case pos := <-recv.positions:
		if !pos.Done {
			t.Error("expected Done=true")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for position event")
	}
}

func TestDispatch_ContractDataEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// ContractDataEnd: msgType=52, version=1, reqID=42
	d.Dispatch(encodeMsg(protocol.InContractDataEnd, 1, 42))

	select {
	case evt := <-recv.contracts:
		if !evt.Done {
			t.Error("expected Done=true")
		}
		if evt.ReqID != 42 {
			t.Errorf("reqID = %d, want 42", evt.ReqID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for contract details end event")
	}
}

func TestDispatch_OpenOrderEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// OpenOrderEnd: msgType=53, version=1
	d.Dispatch(encodeMsg(protocol.InOpenOrderEnd, 1))

	select {
	case evt := <-recv.orders:
		if !evt.Done {
			t.Error("expected Done=true")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for open order end event")
	}
}

func TestDispatch_AcctDownloadEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// AcctDownloadEnd: msgType=54, version=1, account="DU12345"
	d.Dispatch(encodeMsg(protocol.InAcctDownloadEnd, 1, "DU12345"))

	select {
	case evt := <-recv.account:
		if !evt.Done {
			t.Error("expected Done=true")
		}
		if evt.Account != "DU12345" {
			t.Errorf("account = %q, want DU12345", evt.Account)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for account download end event")
	}
}

func TestDispatch_CurrentTime(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// CurrentTime: msgType=49, version=1, epoch=1705329600
	d.Dispatch(encodeMsg(protocol.InCurrentTime, 1, int64(1705329600)))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeServerTime {
			t.Errorf("type = %v, want SystemTypeServerTime", evt.Type)
		}
		expected := time.Unix(1705329600, 0)
		if !evt.ServerTime.Equal(expected) {
			t.Errorf("server time = %v, want %v", evt.ServerTime, expected)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for system event")
	}
}

func TestDispatch_UnknownMessage(t *testing.T) {
	ch, _ := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// Unknown message type 999 — should not panic.
	d.Dispatch(encodeMsg(999, 1, "some", "data"))
}

// TestDispatch_BufferFullBlocksLosslessly verifies the lossless delivery
// contract: when a channel buffer is full, Dispatch blocks (instead of
// dropping the event) and completes as soon as the consumer drains.
func TestDispatch_BufferFullBlocksLosslessly(t *testing.T) {
	ticks := make(chan event.Tick, 1)
	ch := Channels{
		Ticks:     ticks,
		Orders:    make(chan event.Order, 64),
		Bars:      make(chan event.Bar, 64),
		Errors:    make(chan event.IBError, 64),
		Positions: make(chan event.Position, 64),
		Account:   make(chan event.Account, 64),
		System:    make(chan event.System, 64),
		Contracts: make(chan event.ContractDetails, 64),
	}
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// Fill the buffer.
	d.Dispatch(encodeMsg(protocol.InTickPrice, 6, 1, 4, 100.0, 10.0))

	// Second dispatch blocks until the consumer drains — then delivers.
	done := make(chan struct{})
	go func() {
		d.Dispatch(encodeMsg(protocol.InTickPrice, 6, 2, 4, 101.0, 20.0))
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("dispatch should block while the buffer is full")
	case <-time.After(50 * time.Millisecond):
	}

	// Drain one event; the blocked send must now complete.
	<-ticks
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("dispatch did not deliver after consumer drained")
	}

	// Both events arrived, in order — nothing was dropped.
	evt := <-ticks
	if evt.ReqID != 2 {
		t.Fatalf("second tick ReqID = %d, want 2", evt.ReqID)
	}
}

// TestDispatch_ShutdownAbortsBlockedSend verifies that cancelling the
// dispatcher context releases a send blocked on a full channel, so
// shutdown can never deadlock on an undrained consumer.
func TestDispatch_ShutdownAbortsBlockedSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ticks := make(chan event.Tick) // unbuffered, never drained
	ch := Channels{
		Ticks:     ticks,
		Orders:    make(chan event.Order, 64),
		Bars:      make(chan event.Bar, 64),
		Errors:    make(chan event.IBError, 64),
		Positions: make(chan event.Position, 64),
		Account:   make(chan event.Account, 64),
		System:    make(chan event.System, 64),
		Contracts: make(chan event.ContractDetails, 64),
	}
	d := NewMessageDispatcher(ctx, ch, 176, testLogger(), Callbacks{})

	done := make(chan struct{})
	go func() {
		d.Dispatch(encodeMsg(protocol.InTickPrice, 6, 1, 4, 100.0, 10.0))
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancelled context did not release the blocked send")
	}
}

func TestClassifyOrderStatus(t *testing.T) {
	tests := []struct {
		status string
		want   event.OrderType
	}{
		{"Submitted", event.OrderTypeSubmitted},
		{"PreSubmitted", event.OrderTypeSubmitted},
		{"Filled", event.OrderTypeFilled},
		{"Cancelled", event.OrderTypeCancelled},
		{"Inactive", event.OrderTypeError},
		{"ApiPending", event.OrderTypeSubmitted},
		{"PendingSubmit", event.OrderTypeSubmitted},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			got := classifyOrderStatus(tt.status)
			if got != tt.want {
				t.Errorf("classifyOrderStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

func TestDispatch_ManagedAccounts(t *testing.T) {
	ch, recv := testChannels()
	var gotAccounts []string
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{
		OnManagedAccounts: func(accounts []string) { gotAccounts = accounts },
	})

	// ManagedAccts: msgType=15, version=1, accounts="DU12345,DU67890"
	d.Dispatch(encodeMsg(protocol.InManagedAccts, 1, "DU12345,DU67890"))

	if len(gotAccounts) != 2 || gotAccounts[0] != "DU12345" || gotAccounts[1] != "DU67890" {
		t.Errorf("managed accounts = %v, want [DU12345, DU67890]", gotAccounts)
	}

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeConnected {
			t.Errorf("system event type = %v, want SystemTypeConnected", evt.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for system event")
	}
}

func TestDispatch_ManagedAccounts_SingleAccount(t *testing.T) {
	ch, _ := testChannels()
	var gotAccounts []string
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{
		OnManagedAccounts: func(accounts []string) { gotAccounts = accounts },
	})

	// Single account with trailing comma (IB sometimes sends this).
	d.Dispatch(encodeMsg(protocol.InManagedAccts, 1, "DU12345,"))

	if len(gotAccounts) != 1 || gotAccounts[0] != "DU12345" {
		t.Errorf("managed accounts = %v, want [DU12345]", gotAccounts)
	}
}
