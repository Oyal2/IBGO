package client

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// reconnectableTransport is a mock transport whose Connect can be called
// repeatedly: each call installs a fresh message channel, simulating a new
// TCP session. dropConnection closes the current channel, simulating a
// connection loss.
type reconnectableTransport struct {
	mu       sync.Mutex
	msgs     chan []byte
	sent     [][]byte
	connects int
}

func newReconnectableTransport() *reconnectableTransport {
	return &reconnectableTransport{}
}

func (m *reconnectableTransport) Connect(_ context.Context) error {
	m.mu.Lock()
	m.msgs = make(chan []byte, 128)
	m.connects++
	ch := m.msgs
	m.mu.Unlock()

	// Simulate IB sending NextValidID shortly after startApi.
	go func() {
		time.Sleep(10 * time.Millisecond)
		nv := protocol.NewEncoder()
		nv.Int(protocol.InNextValidID)
		nv.Int(1)   // version
		nv.Int(100) // next order ID
		ch <- nv.Bytes()
	}()
	return nil
}

func (m *reconnectableTransport) Send(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, data)
	return nil
}

func (m *reconnectableTransport) Messages() <-chan []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.msgs
}

func (m *reconnectableTransport) ServerVersion() int     { return 176 }
func (m *reconnectableTransport) ConnectionTime() string { return "20250101 12:00:00 EST" }

func (m *reconnectableTransport) Close() error { return nil }

// dropConnection simulates a lost TCP session by closing the current
// message channel.
func (m *reconnectableTransport) dropConnection() {
	m.mu.Lock()
	defer m.mu.Unlock()
	close(m.msgs)
}

func (m *reconnectableTransport) connectCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connects
}

// TestReconnect_RestoresReadyAndSend verifies that after an automatic
// reconnect the client returns to the Ready state and can send requests
// again (previously it stayed receive-only forever).
func TestReconnect_RestoresReadyAndSend(t *testing.T) {
	mt := newReconnectableTransport()

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
		WithConnectTimeout(2*time.Second),
		WithAutoReconnect(true),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	if c.State() != event.ConnStateReady {
		t.Fatalf("state = %v, want Ready", c.State())
	}

	// Kill the connection and wait for automatic recovery: a second
	// Connect on the transport AND the client back at Ready.
	mt.dropConnection()

	deadline := time.After(5 * time.Second)
	for mt.connectCount() < 2 || c.State() != event.ConnStateReady {
		select {
		case <-deadline:
			t.Fatalf("no recovery: state = %v, connects = %d; want Ready after >= 2",
				c.State(), mt.connectCount())
		case <-time.After(10 * time.Millisecond):
		}
	}

	// The regression this guards: send() must work again after reconnect.
	if err := c.send(context.Background(), []byte{0x01}); err != nil {
		t.Fatalf("send() after reconnect: %v", err)
	}
}

// TestSlowConsumer_SocketReaderNeverStalls verifies the official-client
// backpressure contract: a consumer that does not drain its event channel
// must not stall the transport reader. The dispatch queue absorbs the
// backlog and every event is eventually delivered in order — nothing is
// dropped.
func TestSlowConsumer_SocketReaderNeverStalls(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	const (
		messages       = 200
		barsPerMessage = 100
	)

	// Flood historical-data messages without draining Bars(). The feeder
	// must keep consuming from the transport even though the dispatcher
	// quickly blocks on the full Bars buffer.
	pushDone := make(chan struct{})
	go func() {
		defer close(pushDone)
		for m := 0; m < messages; m++ {
			e := protocol.NewEncoder()
			e.Int(protocol.InHistoricalData)
			e.Int(m + 1) // reqID
			e.String("") // startDate
			e.String("") // endDate
			e.Int(barsPerMessage)
			for b := 0; b < barsPerMessage; b++ {
				e.String("20250101") // date
				e.Float(1)           // open
				e.Float(2)           // high
				e.Float(0.5)         // low
				e.Float(1.5)         // close
				e.Float(1000)        // volume
				e.Float(1.2)         // wap
				e.Int(10)            // count
			}
			mt.msgs <- e.Bytes()
		}

		// An IB error behind the bar flood — must not be dropped.
		errMsg := protocol.NewEncoder()
		errMsg.Int(protocol.InErrMsg)
		errMsg.Int(2)   // version
		errMsg.Int(-1)  // reqID
		errMsg.Int(504) // code
		errMsg.String("not connected")
		mt.msgs <- errMsg.Bytes()
	}()

	// If the socket reader were stalled by the undrained Bars channel,
	// pushing 200 messages through the 128-slot transport buffer would
	// block forever.
	select {
	case <-pushDone:
	case <-time.After(5 * time.Second):
		t.Fatal("transport reader stalled behind an undrained consumer")
	}

	// Now drain: every bar must arrive, in order, with per-request Done
	// sentinels intact.
	total := 0
	timeout := time.After(10 * time.Second)
	for total < messages*barsPerMessage {
		select {
		case bar := <-c.Bars():
			wantDone := (total+1)%barsPerMessage == 0
			if bar.Done != wantDone {
				t.Fatalf("bar %d Done = %v, want %v", total, bar.Done, wantDone)
			}
			total++
		case <-timeout:
			t.Fatalf("received %d of %d bars before timeout", total, messages*barsPerMessage)
		}
	}

	// The error queued behind the flood must be delivered losslessly.
	select {
	case ibErr := <-c.Errors():
		if ibErr.Code != 504 {
			t.Fatalf("error code = %d, want 504", ibErr.Code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("IB error was dropped or lost behind the bar flood")
	}
}
