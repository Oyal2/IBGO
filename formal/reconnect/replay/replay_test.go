//go:build formal

// Package replay runs the counterexamples from Reconnect.tla against the real
// client over real TCP. The formal build tag keeps it out of go test ./...
package replay

import (
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

const (
	trials   = 40
	parallel = 8
	grace    = 750 * time.Millisecond // 75 times the reconnect backoff used here
)

// TestReconnectDroppedAfterNextValidID loses the first connection, then drops
// the reconnect right after its NextValidID. The client must dial a third time.
func TestReconnectDroppedAfterNextValidID(t *testing.T) {
	runTrials(t, func(t *testing.T) bool {
		gw := newGateway(t, 2)
		c := newClient(t, gw, true)
		if err := c.Connect(context.Background()); err != nil {
			t.Errorf("Connect() error: %v", err)
			return false
		}
		defer c.Disconnect()
		close(gw.dropFirst)
		if !waitLosses(c, 2) {
			t.Error("client never noticed the second loss")
			return false
		}
		time.Sleep(grace)
		return c.State() == event.ConnStateReady && gw.sessions.Load() == 2
	})
}

// TestConnectDroppedAfterNextValidID drops the first connection right after its
// NextValidID, with auto-reconnect off. The client must not end up Ready.
func TestConnectDroppedAfterNextValidID(t *testing.T) {
	runTrials(t, func(t *testing.T) bool {
		gw := newGateway(t, 1)
		c := newClient(t, gw, false)
		if err := c.Connect(context.Background()); err != nil {
			return false // Reporting the loss is a correct outcome.
		}
		defer c.Disconnect()
		if !waitLosses(c, 1) {
			t.Error("client never noticed the loss")
			return false
		}
		time.Sleep(grace)
		return c.State() == event.ConnStateReady
	})
}

func runTrials(t *testing.T, stuck func(*testing.T) bool) {
	t.Helper()
	var (
		wg  sync.WaitGroup
		bad atomic.Int32
		sem = make(chan struct{}, parallel)
	)
	for range trials {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if stuck(t) {
				bad.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := bad.Load(); n > 0 {
		t.Errorf("stuck in Ready on a dead connection in %d of %d trials", n, trials)
	}
}

func newClient(t *testing.T, gw *gateway, autoReconnect bool) *client.Client {
	t.Helper()
	c, err := client.New(
		client.WithGateway("127.0.0.1", gw.port),
		client.WithAutoReconnect(autoReconnect),
		client.WithReconnectBackoff(10*time.Millisecond, 10*time.Millisecond),
		client.WithConnectTimeout(5*time.Second),
		client.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return c
}

// waitLosses waits until the client has reported n lost connections.
func waitLosses(c *client.Client, n int) bool {
	timeout := time.After(10 * time.Second)
	for n > 0 {
		select {
		case evt := <-c.System():
			if evt.Type == event.SystemTypeDisconnected {
				n--
			}
		case <-timeout:
			return false
		}
	}
	return true
}

// gateway is a fake IB Gateway. Session dropAfterID is closed right after its
// NextValidID. An earlier session is closed when dropFirst closes, and a later
// one stays up.
type gateway struct {
	port      int
	sessions  atomic.Int32
	dropFirst chan struct{}
}

func newGateway(t *testing.T, dropAfterID int32) *gateway {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	gw := &gateway{port: ln.Addr().(*net.TCPAddr).Port, dropFirst: make(chan struct{})}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go gw.serve(conn, gw.sessions.Add(1), dropAfterID)
		}
	}()
	return gw
}

func (gw *gateway) serve(conn net.Conn, session, dropAfterID int32) {
	defer func() { _ = conn.Close() }()

	_, _ = io.ReadFull(conn, make([]byte, len("API\x00")))
	readFrame(conn) // version range
	writeFrame(conn, []byte("176\x0020250101 12:00:00 EST\x00"))
	readFrame(conn) // startAPI

	id := protocol.NewEncoder()
	id.Int(protocol.InNextValidID)
	id.Int(1)   // version
	id.Int(100) // next order ID
	writeFrame(conn, id.Bytes())

	switch {
	case session == dropAfterID:
	case session < dropAfterID:
		<-gw.dropFirst
	default:
		_, _ = io.Copy(io.Discard, conn)
	}
}

func writeFrame(conn net.Conn, payload []byte) {
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	_, _ = conn.Write(append(frame, payload...))
}

func readFrame(conn net.Conn) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return
	}
	_, _ = io.CopyN(io.Discard, conn, int64(binary.BigEndian.Uint32(header)))
}
