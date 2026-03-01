package client

import (
	"context"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

func TestReqHistoricalData_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	reqID, err := c.ReqHistoricalData(context.Background(), con,
		"20250115 16:00:00 US/Eastern", "1 hour", "1 D",
		true, "TRADES", 1, false)
	if err != nil {
		t.Fatalf("ReqHistoricalData() error: %v", err)
	}

	if reqID <= 0 {
		t.Errorf("reqID = %d, want > 0", reqID)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqHistoricalData_UniqueReqIDs(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	id1, err := c.ReqHistoricalData(context.Background(), con,
		"", "1 day", "1 M", true, "TRADES", 1, false)
	if err != nil {
		t.Fatalf("first ReqHistoricalData() error: %v", err)
	}

	id2, err := c.ReqHistoricalData(context.Background(), con,
		"", "1 day", "1 M", true, "MIDPOINT", 1, false)
	if err != nil {
		t.Fatalf("second ReqHistoricalData() error: %v", err)
	}

	if id1 == id2 {
		t.Errorf("duplicate request IDs: %d", id1)
	}
}

func TestReqHistoricalData_KeepUpToDate(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	_, err := c.ReqHistoricalData(context.Background(), con,
		"", "5 mins", "1 D", true, "TRADES", 2, true)
	if err != nil {
		t.Fatalf("ReqHistoricalData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqHistoricalData_FutureContract(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Future("ES", "202503", "GLOBEX", "USD")

	_, err := c.ReqHistoricalData(context.Background(), con,
		"", "1 hour", "1 W", true, "TRADES", 1, false)
	if err != nil {
		t.Fatalf("ReqHistoricalData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqHistoricalData_ExpiredContract(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD").WithIncludeExpired()

	_, err := c.ReqHistoricalData(context.Background(), con,
		"20200101 16:00:00 US/Eastern", "1 day", "1 Y",
		true, "TRADES", 1, false)
	if err != nil {
		t.Fatalf("ReqHistoricalData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestCancelHistoricalData_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.CancelHistoricalData(context.Background(), 42)
	if err != nil {
		t.Fatalf("CancelHistoricalData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqHistoricalData_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.ReqHistoricalData(context.Background(),
		contract.Stock("AAPL", "USD"),
		"", "1 day", "1 M", true, "TRADES", 1, false)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestCancelHistoricalData_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.CancelHistoricalData(context.Background(), 1)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

// ---------------------------------------------------------------------------
// Real-time bars
// ---------------------------------------------------------------------------

func TestSubscribeRealTimeBars_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	reqID, err := c.SubscribeRealTimeBars(context.Background(), con, "TRADES", true)
	if err != nil {
		t.Fatalf("SubscribeRealTimeBars() error: %v", err)
	}

	if reqID <= 0 {
		t.Errorf("reqID = %d, want > 0", reqID)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSubscribeRealTimeBars_Midpoint(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Forex("EUR", "USD")

	_, err := c.SubscribeRealTimeBars(context.Background(), con, "MIDPOINT", false)
	if err != nil {
		t.Fatalf("SubscribeRealTimeBars() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestCancelRealTimeBars_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.CancelRealTimeBars(context.Background(), 42)
	if err != nil {
		t.Fatalf("CancelRealTimeBars() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSubscribeRealTimeBars_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.SubscribeRealTimeBars(context.Background(),
		contract.Stock("AAPL", "USD"), "TRADES", true)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestCancelRealTimeBars_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.CancelRealTimeBars(context.Background(), 1)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}
