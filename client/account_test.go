package client

import (
	"context"
	"testing"

	"github.com/Oyal2/IBGO/contract"
)

func TestReqPositions_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqPositions(context.Background())
	if err != nil {
		t.Fatalf("ReqPositions() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestCancelPositions_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.CancelPositions(context.Background())
	if err != nil {
		t.Fatalf("CancelPositions() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqPositions_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.ReqPositions(context.Background())
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestCancelPositions_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.CancelPositions(context.Background())
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

// ---------------------------------------------------------------------------
// Account updates
// ---------------------------------------------------------------------------

func TestReqAccountUpdates_Subscribe(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqAccountUpdates(context.Background(), true, "DU12345")
	if err != nil {
		t.Fatalf("ReqAccountUpdates() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqAccountUpdates_Unsubscribe(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqAccountUpdates(context.Background(), false, "DU12345")
	if err != nil {
		t.Fatalf("ReqAccountUpdates() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqAccountUpdates_DefaultAccount(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqAccountUpdates(context.Background(), true, "")
	if err != nil {
		t.Fatalf("ReqAccountUpdates() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqAccountUpdates_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.ReqAccountUpdates(context.Background(), true, "DU12345")
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

// ---------------------------------------------------------------------------
// Contract details
// ---------------------------------------------------------------------------

func TestReqContractDetails_Stock(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Stock("AAPL", "USD")

	reqID, err := c.ReqContractDetails(context.Background(), con)
	if err != nil {
		t.Fatalf("ReqContractDetails() error: %v", err)
	}

	if reqID <= 0 {
		t.Errorf("reqID = %d, want > 0", reqID)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqContractDetails_Future(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Future("ES", "202503", "GLOBEX", "USD")

	_, err := c.ReqContractDetails(context.Background(), con)
	if err != nil {
		t.Fatalf("ReqContractDetails() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqContractDetails_Option(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.Option("AAPL", "20250321", 185, "C", "USD")

	_, err := c.ReqContractDetails(context.Background(), con)
	if err != nil {
		t.Fatalf("ReqContractDetails() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqContractDetails_ByConID(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	con := contract.ByConID(265598)

	_, err := c.ReqContractDetails(context.Background(), con)
	if err != nil {
		t.Fatalf("ReqContractDetails() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqContractDetails_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.ReqContractDetails(context.Background(),
		contract.Stock("AAPL", "USD"))
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestReqContractDetails_UniqueReqIDs(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	id1, _ := c.ReqContractDetails(context.Background(), contract.Stock("AAPL", "USD"))
	id2, _ := c.ReqContractDetails(context.Background(), contract.Stock("MSFT", "USD"))

	if id1 == id2 {
		t.Errorf("duplicate request IDs: %d", id1)
	}
}

// ---------------------------------------------------------------------------
// Matching symbols
// ---------------------------------------------------------------------------

func TestReqMatchingSymbols_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	reqID, err := c.ReqMatchingSymbols(context.Background(), "AAPL")
	if err != nil {
		t.Fatalf("ReqMatchingSymbols() error: %v", err)
	}

	if reqID <= 0 {
		t.Errorf("reqID = %d, want > 0", reqID)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqMatchingSymbols_NotConnected(t *testing.T) {
	c, _ := New()

	_, err := c.ReqMatchingSymbols(context.Background(), "AAPL")
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

// ---------------------------------------------------------------------------
// Current time
// ---------------------------------------------------------------------------

func TestReqCurrentTime_SendsMessage(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	err := c.ReqCurrentTime(context.Background())
	if err != nil {
		t.Fatalf("ReqCurrentTime() error: %v", err)
	}

	if len(mt.sentMessages()) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestReqCurrentTime_NotConnected(t *testing.T) {
	c, _ := New()

	err := c.ReqCurrentTime(context.Background())
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}
