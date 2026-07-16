package client

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
)

func TestPlaceOrder_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	orderID, err := c.PlaceOrder(context.Background(), 0, con,
		order.Limit("BUY", 100, 150.00))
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
		order.Market("BUY", 100))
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
		order.Market("BUY", 50))
	if err != nil {
		t.Fatalf("first PlaceOrder() error: %v", err)
	}

	id2, err := c.PlaceOrder(context.Background(), 0, con,
		order.Market("SELL", 50))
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
		order.Market("BUY", 100))
	if err != ErrReadOnlyOrders {
		t.Errorf("err = %v, want ErrReadOnlyOrders", err)
	}
}

// newReadOnlyTestClient returns a connected client with order placement
// disabled, for the read-only carve-out tests below.
func newReadOnlyTestClient(t *testing.T) *Client {
	t.Helper()

	mt := newMockTransport()
	mt.onConnect = func() {}

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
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
	return c
}

// A what-if order is a margin preview: IB computes the impact and never routes
// it, so read-only mode permits it. This is the whole point of the carve-out.
func TestPlaceOrder_ReadOnlyModeAllowsWhatIf(t *testing.T) {
	c := newReadOnlyTestClient(t)
	defer c.Disconnect()

	ord := order.Market("BUY", 100).WithWhatIf()
	if !ord.WhatIf {
		t.Fatal("WithWhatIf() did not set WhatIf — the carve-out would not apply")
	}

	orderID, err := c.PlaceOrder(context.Background(), 0, contract.Stock("AAPL", "USD"), ord)
	if err != nil {
		t.Fatalf("PlaceOrder(whatIf) error = %v, want nil under read-only mode", err)
	}
	if orderID <= 0 {
		t.Errorf("orderID = %d, want > 0", orderID)
	}
}

// The carve-out must be a narrowing, not a widening: an order identical except
// for WhatIf being false is still refused. If this ever passes, read-only mode
// has stopped meaning anything.
func TestPlaceOrder_ReadOnlyModeStillRefusesLiveOrders(t *testing.T) {
	c := newReadOnlyTestClient(t)
	defer c.Disconnect()

	cases := []struct {
		name string
		ord  order.Order
	}{
		{"market", order.Market("BUY", 100)},
		{"limit", order.Limit("BUY", 100, 150.00)},
		{"stop", order.Stop("SELL", 100, 140.00)},
		{"whatIf explicitly false", func() order.Order {
			o := order.Market("BUY", 100).WithWhatIf()
			o.WhatIf = false
			return o
		}()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.PlaceOrder(context.Background(), 0,
				contract.Stock("AAPL", "USD"), tc.ord); err != ErrReadOnlyOrders {
				t.Errorf("err = %v, want ErrReadOnlyOrders", err)
			}
		})
	}
}

// Cancel has no equivalent preview and stays refused unconditionally.
func TestCancelOrder_ReadOnlyModeUnaffectedByCarveOut(t *testing.T) {
	c := newReadOnlyTestClient(t)
	defer c.Disconnect()

	if err := c.CancelOrder(context.Background(), 42); err != ErrReadOnlyOrders {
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
		order.Market("BUY", 100))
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
		order.Stop("SELL", 100, 140.00).WithTif("GTC"))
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
		order.Limit("BUY", 1, 5000.00))
	if err != nil {
		t.Fatalf("PlaceOrder() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}
