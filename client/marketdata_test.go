package client

import (
	"context"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

func TestSubscribeMarketData_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	reqID, err := c.SubscribeMarketData(context.Background(), con, "", false, false)
	if err != nil {
		t.Fatalf("SubscribeMarketData() error: %v", err)
	}

	if reqID <= 0 {
		t.Errorf("reqID = %d, want > 0", reqID)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent to transport")
	}

	// Verify at least one message was sent (the encoded request).
	if len(sent[0]) == 0 {
		t.Error("sent message is empty")
	}
}

func TestSubscribeMarketData_UniqueReqIDs(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	id1, err := c.SubscribeMarketData(context.Background(), con, "", false, false)
	if err != nil {
		t.Fatalf("first subscribe error: %v", err)
	}

	id2, err := c.SubscribeMarketData(context.Background(), con, "", false, false)
	if err != nil {
		t.Fatalf("second subscribe error: %v", err)
	}

	if id1 == id2 {
		t.Errorf("duplicate request IDs: %d", id1)
	}
}

func TestSubscribeMarketData_WithGenericTicks(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	_, err := c.SubscribeMarketData(context.Background(), con, "233,236", false, false)
	if err != nil {
		t.Fatalf("SubscribeMarketData() error: %v", err)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSubscribeMarketData_Snapshot(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	_, err := c.SubscribeMarketData(context.Background(), con, "", true, false)
	if err != nil {
		t.Fatalf("SubscribeMarketData() error: %v", err)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestCancelMarketData_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.CancelMarketData(context.Background(), 42)
	if err != nil {
		t.Fatalf("CancelMarketData() error: %v", err)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSubscribeMarketData_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.SubscribeMarketData(context.Background(),
		contract.Stock("AAPL", "USD"), "", false, false)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestCancelMarketData_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.CancelMarketData(context.Background(), 1)
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestSubscribeMarketData_OptionContract(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Option("AAPL", "20250321", 185.0, "C", "USD")

	_, err := c.SubscribeMarketData(context.Background(), con, "", false, false)
	if err != nil {
		t.Fatalf("SubscribeMarketData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSubscribeMarketData_ForexContract(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Forex("EUR", "USD")

	_, err := c.SubscribeMarketData(context.Background(), con, "", false, false)
	if err != nil {
		t.Fatalf("SubscribeMarketData() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}
