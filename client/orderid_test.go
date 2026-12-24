package client

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
)

// TestReqIDs_LateReplyKeepsOrderIDsUnique covers a ReqIDs reply the gateway
// computed before it saw an order already on its way. The reply used to lower
// the counter, and the next order reused that order's ID.
func TestReqIDs_LateReplyKeepsOrderIDsUnique(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := make(chan []byte, 1)
		session <- nextValidIDMsg()
		c := newScriptedClient(t, &scriptedTransport{sessions: []chan []byte{session}}, false)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()

		if err := c.ReqIDs(t.Context()); err != nil {
			t.Fatalf("ReqIDs() error: %v", err)
		}
		first := placeOrder(t, c, "AAPL")
		session <- nextValidIDMsg() // The late reply: still 100.
		synctest.Wait()

		if second := placeOrder(t, c, "MSFT"); second <= first {
			t.Errorf("PlaceOrder(MSFT) used ID %d after PlaceOrder(AAPL) used %d", second, first)
		}
	})
}

// TestReconnect_KeepsOrderIDsUnique covers an ID drawn but not yet used when
// the connection drops. The gateway never saw it and offers it again.
func TestReconnect_KeepsOrderIDsUnique(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan []byte, 1)
		first <- nextValidIDMsg()
		second := make(chan []byte, 1)
		second <- nextValidIDMsg()
		mt := &scriptedTransport{sessions: []chan []byte{first, second}}
		c := newScriptedClient(t, mt, true)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()

		held := c.NextOrderID()
		close(first)
		time.Sleep(2 * c.opts.reconnectInitial)
		synctest.Wait()
		if got := mt.connectCount(); got != 2 {
			t.Fatalf("connects = %d, want 2", got)
		}

		if got := c.NextOrderID(); got <= held {
			t.Errorf("NextOrderID() = %d after a reconnect, want more than %d", got, held)
		}
	})
}

// TestSetNextOrderID_AdoptsHigherID guards the other direction: the gateway can
// still move the counter forward.
func TestSetNextOrderID_AdoptsHigherID(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	c.setNextOrderID(100)
	c.setNextOrderID(5000)
	if got := c.NextOrderID(); got != 5001 {
		t.Errorf("NextOrderID() = %d, want 5001", got)
	}
}

func placeOrder(t *testing.T, c *Client, symbol string) int {
	t.Helper()
	id, err := c.PlaceOrder(t.Context(), 0, contract.Contract{Symbol: symbol}, order.Order{})
	if err != nil {
		t.Fatalf("PlaceOrder(%s) error: %v", symbol, err)
	}
	return id
}
