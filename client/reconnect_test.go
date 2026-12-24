package client

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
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

// scriptedTransport hands out one prepared message channel per Connect call.
type scriptedTransport struct {
	mu       sync.Mutex
	sessions []chan []byte
	connects int
}

func (s *scriptedTransport) Connect(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connects == len(s.sessions) {
		return errors.New("no scripted session left")
	}
	s.connects++
	return nil
}

func (s *scriptedTransport) Messages() <-chan []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[s.connects-1]
}

func (s *scriptedTransport) connectCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connects
}

func (s *scriptedTransport) Send([]byte) error      { return nil }
func (s *scriptedTransport) ServerVersion() int     { return 176 }
func (s *scriptedTransport) ConnectionTime() string { return "20250101 12:00:00 EST" }
func (s *scriptedTransport) Close() error           { return nil }

func nextValidIDMsg() []byte {
	e := protocol.NewEncoder()
	e.Int(protocol.InNextValidID)
	e.Int(1)   // version
	e.Int(100) // next order ID
	return e.Bytes()
}

// _stallBars overfills the one-slot Bars buffer that newScriptedClient sets.
const _stallBars = 3

// droppedSession is a connection that delivered NextValidID and then died. Bars
// queued ahead of NextValidID stall the dispatcher until the test drains them,
// so the client always notices the loss before it handles NextValidID.
func droppedSession() chan []byte {
	bars := protocol.NewEncoder()
	bars.Int(protocol.InHistoricalData)
	bars.Int(1)     // reqID
	bars.String("") // startDate
	bars.String("") // endDate
	bars.Int(_stallBars)
	for range _stallBars {
		bars.String("20250101") // date
		bars.Float(1)           // open
		bars.Float(2)           // high
		bars.Float(0.5)         // low
		bars.Float(1.5)         // close
		bars.Float(1000)        // volume
		bars.Float(1.2)         // wap
		bars.Int(10)            // count
	}

	ch := make(chan []byte, 2)
	ch <- bars.Bytes()
	ch <- nextValidIDMsg()
	close(ch)
	return ch
}

func newScriptedClient(t *testing.T, mt *scriptedTransport, autoReconnect bool) *Client {
	t.Helper()
	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
		WithAutoReconnect(autoReconnect),
		WithBarBufferSize(1),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return c
}

// TestReconnect_DroppedAfterNextValidID covers a reconnect that dies right
// after NextValidID. The loss used to be ignored because the state was still
// Reconnecting, and the client then sat in Ready on the dead connection.
func TestReconnect_DroppedAfterNextValidID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan []byte, 1)
		first <- nextValidIDMsg()
		third := make(chan []byte, 1)
		third <- nextValidIDMsg()
		mt := &scriptedTransport{sessions: []chan []byte{first, droppedSession(), third}}

		c := newScriptedClient(t, mt, true)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()

		close(first)
		synctest.Wait() // The second connection is up, and its loss is noticed.
		for range _stallBars {
			<-c.Bars()
		}
		time.Sleep(2 * c.opts.reconnectInitial)
		synctest.Wait()

		if got := mt.connectCount(); got != 3 {
			t.Errorf("connects = %d, want 3", got)
		}
		if got := c.State(); got != event.ConnStateReady {
			t.Errorf("State() = %v, want %v", got, event.ConnStateReady)
		}
	})
}

// TestConnect_DroppedAfterNextValidID covers a first connection that dies right
// after NextValidID. Connect used to return nil and leave the client in Ready.
func TestConnect_DroppedAfterNextValidID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mt := &scriptedTransport{sessions: []chan []byte{droppedSession()}}
		c := newScriptedClient(t, mt, false)
		defer c.Disconnect()

		errc := make(chan error, 1)
		go func() { errc <- c.Connect(t.Context()) }()
		synctest.Wait() // The loss is noticed, and NextValidID is still queued.
		for range _stallBars {
			<-c.Bars()
		}

		if err := <-errc; !errors.Is(err, ErrNotConnected) {
			t.Errorf("Connect() error = %v, want ErrNotConnected", err)
		}
		if got := c.State(); got != event.ConnStateDisconnected {
			t.Errorf("State() = %v, want %v", got, event.ConnStateDisconnected)
		}
	})
}
