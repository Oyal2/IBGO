package client

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/contract"
)

func TestPlaceOrder_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	orderID, err := c.PlaceOrder(context.Background(), 0, con,
		"BUY", 100, "LMT", 150.00, 0, "DAY", true)
	if err != nil {
		t.Fatalf("PlaceOrder() error: %v", err)
	}

	if orderID <= 0 {
		t.Errorf("orderID = %d, want > 0", orderID)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestPlaceOrder_ExplicitOrderID(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	orderID, err := c.PlaceOrder(context.Background(), 999, con,
		"BUY", 100, "MKT", 0, 0, "DAY", true)
	if err != nil {
		t.Fatalf("PlaceOrder() error: %v", err)
	}

	if orderID != 999 {
		t.Errorf("orderID = %d, want 999", orderID)
	}
}

func TestPlaceOrder_AutoOrderID(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	// Pass orderID=0 to auto-generate.
	id1, err := c.PlaceOrder(context.Background(), 0, con,
		"BUY", 50, "MKT", 0, 0, "DAY", true)
	if err != nil {
		t.Fatalf("first PlaceOrder() error: %v", err)
	}

	id2, err := c.PlaceOrder(context.Background(), 0, con,
		"SELL", 50, "MKT", 0, 0, "DAY", true)
	if err != nil {
		t.Fatalf("second PlaceOrder() error: %v", err)
	}

	if id1 == id2 {
		t.Errorf("auto-generated order IDs should be unique: %d", id1)
	}
}

func TestPlaceOrder_ReadOnlyMode(t *testing.T) {
	mt := newMockTransport()
	mt.onConnect = func() {}
	nl := &noopLimiter{}

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(nl),
		WithReadOnlyOrders(true),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	go func() {
		time.Sleep(10 * time.Millisecond)
		c.setNextOrderID(100)
	}()

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	_, err = c.PlaceOrder(context.Background(), 0, contract.Stock("AAPL", "USD"),
		"BUY", 100, "MKT", 0, 0, "DAY", true)
	if err != ErrReadOnlyOrders {
		t.Errorf("err = %v, want ErrReadOnlyOrders", err)
	}
}

func TestCancelOrder_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.CancelOrder(context.Background(), 42)
	if err != nil {
		t.Fatalf("CancelOrder() error: %v", err)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestCancelOrder_ReadOnlyMode(t *testing.T) {
	mt := newMockTransport()
	mt.onConnect = func() {}
	nl := &noopLimiter{}

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(nl),
		WithReadOnlyOrders(true),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	go func() {
		time.Sleep(10 * time.Millisecond)
		c.setNextOrderID(100)
	}()

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	err = c.CancelOrder(context.Background(), 42)
	if err != ErrReadOnlyOrders {
		t.Errorf("err = %v, want ErrReadOnlyOrders", err)
	}
}

func TestPlaceOrder_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.PlaceOrder(context.Background(), 0, contract.Stock("AAPL", "USD"),
		"BUY", 100, "MKT", 0, 0, "DAY", true)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestCancelOrder_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.CancelOrder(context.Background(), 42)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestReqOpenOrders_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqOpenOrders(context.Background())
	if err != nil {
		t.Fatalf("ReqOpenOrders() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqAllOpenOrders_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqAllOpenOrders(context.Background())
	if err != nil {
		t.Fatalf("ReqAllOpenOrders() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqIDs_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqIDs(context.Background())
	if err != nil {
		t.Fatalf("ReqIDs() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestPlaceOrder_StopOrder(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	orderID, err := c.PlaceOrder(context.Background(), 0, con,
		"SELL", 100, "STP", 0, 140.00, "GTC", true)
	if err != nil {
		t.Fatalf("PlaceOrder() error: %v", err)
	}

	if orderID <= 0 {
		t.Errorf("orderID = %d, want > 0", orderID)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestPlaceOrder_FutureContract(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Future("ES", "202503", "GLOBEX", "USD")

	_, err := c.PlaceOrder(context.Background(), 0, con,
		"BUY", 1, "LMT", 5000.00, 0, "DAY", true)
	if err != nil {
		t.Fatalf("PlaceOrder() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}
