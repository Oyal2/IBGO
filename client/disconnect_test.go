package client

import (
	"errors"
	"testing"
	"testing/synctest"

	"github.com/Oyal2/IBGO/event"
)

// TestDisconnect_AfterLostConnection covers a connection lost with
// auto-reconnect off. The state is already Disconnected then, and Disconnect
// used to return without closing anything, so consumers ranging over an event
// channel never stopped.
func TestDisconnect_AfterLostConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := make(chan []byte, 1)
		session <- nextValidIDMsg()
		mt := &scriptedTransport{sessions: []chan []byte{session}}
		c := newScriptedClient(t, mt, false)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		close(session)
		synctest.Wait()
		if got := c.State(); got != event.ConnStateDisconnected {
			t.Fatalf("State() after the loss = %v, want %v", got, event.ConnStateDisconnected)
		}

		c.Disconnect()
		c.Disconnect() // A second call must not close anything again.

		checkShutDown(t, c)
		if mt.closes != 1 {
			t.Errorf("transport closed %d times, want 1", mt.closes)
		}
		if !c.opts.rateLimiter.(*noopLimiter).closed.Load() {
			t.Error("rate limiter still open after Disconnect")
		}
	})
}

// TestDisconnect_AfterFailedConnect covers the other ways to be Disconnected
// before Disconnect is called.
func TestDisconnect_AfterFailedConnect(t *testing.T) {
	tests := []struct {
		name       string
		sessions   []chan []byte
		wantCloses int
	}{
		{name: "dial", sessions: nil, wantCloses: 0},
		{name: "timeout", sessions: []chan []byte{nil}, wantCloses: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				mt := &scriptedTransport{sessions: tt.sessions}
				c := newScriptedClient(t, mt, false)
				if err := c.Connect(t.Context()); err == nil {
					t.Fatal("Connect() succeeded, want an error")
				}

				c.Disconnect()

				checkShutDown(t, c)
				if mt.closes != tt.wantCloses {
					t.Errorf("transport closed %d times, want %d", mt.closes, tt.wantCloses)
				}
			})
		})
	}
}

// TestConnect_AfterDisconnect verifies that a client is not reusable once
// Disconnect has closed its channels. Connect used to dial and then panic.
func TestConnect_AfterDisconnect(t *testing.T) {
	first := make(chan []byte, 1)
	first <- nextValidIDMsg()
	mt := &scriptedTransport{sessions: []chan []byte{first, nil}}
	c := newScriptedClient(t, mt, false)
	if err := c.Connect(t.Context()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	c.Disconnect()

	if err := c.Connect(t.Context()); !errors.Is(err, ErrDisconnecting) {
		t.Errorf("Connect() after Disconnect error = %v, want ErrDisconnecting", err)
	}
	if got := mt.connectCount(); got != 1 {
		t.Errorf("connects = %d, want 1", got)
	}
}

// checkShutDown checks the first and last channels closeChannels closes, and
// the context every client goroutine watches.
func checkShutDown(t *testing.T, c *Client) {
	t.Helper()
	select {
	case _, ok := <-c.Ticks():
		if ok {
			t.Error("Ticks() delivered an event, want it closed")
		}
	default:
		t.Error("Ticks() still open after Disconnect")
	}
	select {
	case _, ok := <-c.Verify():
		if ok {
			t.Error("Verify() delivered an event, want it closed")
		}
	default:
		t.Error("Verify() still open after Disconnect")
	}
	if c.ctx.Err() == nil {
		t.Error("client context still active after Disconnect")
	}
}
