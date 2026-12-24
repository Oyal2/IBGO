//go:build formal

// Package replay runs the counterexamples from OrderIDs.tla against the real
// client. The formal build tag keeps it out of go test ./...
package replay

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/order"
)

// TestReqIDsReplyCrossesOrder places an order while a ReqIDs reply, computed
// before that order arrived, is still on its way.
func TestReqIDsReplyCrossesOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gw := &gateway{next: 100}
		c := connect(t, gw)
		defer c.Disconnect()

		gw.holdReplies()
		if err := c.ReqIDs(t.Context()); err != nil {
			t.Fatalf("ReqIDs() error: %v", err)
		}
		place(t, c, 0, "AAPL")
		gw.releaseReplies()
		synctest.Wait()
		place(t, c, 0, "MSFT")

		gw.checkOrders(t, 2)
	})
}

// TestReconnectWithHeldID draws an ID, as the README does for a bracket order,
// and loses the connection before using it.
func TestReconnectWithHeldID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gw := &gateway{next: 100}
		c := connect(t, gw)
		defer c.Disconnect()

		held := c.NextOrderID()
		gw.drop()
		time.Sleep(time.Minute)
		if got := c.State(); got != event.ConnStateReady {
			t.Fatalf("State() after reconnect = %v, want %v", got, event.ConnStateReady)
		}
		place(t, c, 0, "MSFT")
		place(t, c, held, "AAPL")

		gw.checkOrders(t, 2)
	})
}

func connect(t *testing.T, gw *gateway) *client.Client {
	t.Helper()
	c, err := client.New(
		client.WithTransporter(gw),
		client.WithRateLimiter(unlimited{}),
		client.WithAutoReconnect(true),
		client.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if err := c.Connect(t.Context()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	return c
}

func place(t *testing.T, c *client.Client, id int, symbol string) {
	t.Helper()
	if _, err := c.PlaceOrder(t.Context(), id, contract.Contract{Symbol: symbol}, order.Order{}); err != nil {
		t.Fatalf("PlaceOrder(%d, %s) error: %v", id, symbol, err)
	}
}

// unlimited is a rate limiter that never waits. It keeps the default limiter's
// refill goroutine out of the synctest bubble, so this test is only about IDs.
type unlimited struct{}

func (unlimited) Wait(context.Context) error { return nil }
func (unlimited) TryAcquire() bool           { return true }
func (unlimited) Close()                     {}

// gateway is an in-memory IB Gateway that keeps the next valid order ID the way
// IB does: one past the highest ID it has received.
type gateway struct {
	mu     sync.Mutex
	msgs   chan []byte
	next   int
	orders []int
	hold   bool
	held   [][]byte
}

func (g *gateway) Connect(context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.msgs = make(chan []byte, 16)
	g.msgs <- nextValidID(g.next)
	return nil
}

func (g *gateway) Send(frame []byte) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	fields := bytes.Split(frame[4:], []byte{0}) // Skip the length prefix.
	msgID, err := strconv.Atoi(string(fields[0]))
	if err != nil {
		return err
	}
	switch msgID {
	case protocol.MsgPlaceOrder:
		id, err := strconv.Atoi(string(fields[1]))
		if err != nil {
			return err
		}
		g.orders = append(g.orders, id)
		g.next = max(g.next, id+1)
	case protocol.MsgReqIDs:
		if g.hold {
			g.held = append(g.held, nextValidID(g.next))
		} else {
			g.msgs <- nextValidID(g.next)
		}
	}
	return nil
}

func (g *gateway) Messages() <-chan []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.msgs
}

func (g *gateway) ServerVersion() int     { return 176 }
func (g *gateway) ConnectionTime() string { return "20250101 12:00:00 EST" }
func (g *gateway) Close() error           { return nil }

func (g *gateway) holdReplies() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.hold = true
}

func (g *gateway) releaseReplies() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, m := range g.held {
		g.msgs <- m
	}
	g.hold, g.held = false, nil
}

func (g *gateway) drop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	close(g.msgs)
}

// checkOrders fails if the gateway did not get want orders with distinct IDs.
func (g *gateway) checkOrders(t *testing.T, want int) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.orders) != want {
		t.Fatalf("gateway received %d orders, want %d", len(g.orders), want)
	}
	ids := slices.Clone(g.orders)
	slices.Sort(ids)
	if len(slices.Compact(ids)) != want {
		t.Errorf("different orders sent under one ID: %v", g.orders)
	}
}

func nextValidID(id int) []byte {
	e := protocol.NewEncoder()
	e.Int(protocol.InNextValidID)
	e.Int(1) // version
	e.Int(id)
	return e.Bytes()
}
