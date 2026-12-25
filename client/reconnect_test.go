package client

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"runtime"
	"strings"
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
	closes   int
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

func (s *scriptedTransport) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closes++
	return nil
}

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

// TestReconnect_ReleasesOldConnection verifies that a reconnect stops the
// goroutines of the connection it replaces. Each one used to leave its rate
// limiter and its transport's write loop running.
func TestReconnect_ReleasesOldConnection(t *testing.T) {
	gw := newTCPGateway(t)
	c, err := New(
		WithGateway("127.0.0.1", gw.port),
		WithAutoReconnect(true),
		WithReconnectBackoff(time.Millisecond, time.Millisecond),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	before := countGoroutines(_connectionLoops)
	if err := c.Connect(t.Context()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	for range 3 {
		gw.drop()
		waitReady(t, c)
	}

	checkOneConnection(t, before)
}

// TestConnect_ReleasesLostConnection is the same check for a caller that
// reconnects by calling Connect again.
func TestConnect_ReleasesLostConnection(t *testing.T) {
	gw := newTCPGateway(t)
	c, err := New(WithGateway("127.0.0.1", gw.port))
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	before := countGoroutines(_connectionLoops)
	if err := c.Connect(t.Context()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	for range 3 {
		gw.drop()
		waitState(t, c, event.ConnStateDisconnected)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() after a loss error: %v", err)
		}
	}

	checkOneConnection(t, before)
}

// TestReconnect_FailedAttemptKeepsCallerLimiter covers a reconnect that times
// out waiting for NextValidID. It used to close the caller's rate limiter, which
// the next attempt and any client sharing the limiter still use.
func TestReconnect_FailedAttemptKeepsCallerLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan []byte, 1)
		first <- nextValidIDMsg()
		third := make(chan []byte, 1)
		third <- nextValidIDMsg()
		mt := &scriptedTransport{sessions: []chan []byte{first, nil, third}}
		c := newScriptedClient(t, mt, true)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()

		close(first)
		time.Sleep(c.opts.connectTimeout + 2*c.opts.reconnectInitial)
		synctest.Wait()

		if got := mt.connectCount(); got != 3 {
			t.Fatalf("connects = %d, want 3", got)
		}
		if got := c.State(); got != event.ConnStateReady {
			t.Errorf("State() = %v, want %v", got, event.ConnStateReady)
		}
		if c.opts.rateLimiter.(*noopLimiter).closed.Load() {
			t.Error("a failed reconnect closed the caller's rate limiter")
		}
	})
}

// TestReconnect_FailedAttemptClosesOwnLimiter is the counterpart: a limiter the
// client made for the failed attempt has no other owner.
func TestReconnect_FailedAttemptClosesOwnLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan []byte, 1)
		first <- nextValidIDMsg()
		third := make(chan []byte, 1)
		third <- nextValidIDMsg()
		mt := &scriptedTransport{sessions: []chan []byte{first, nil, third}}
		c, err := New(WithTransporter(mt), WithAutoReconnect(true))
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		refill := _connectionLoops[:1]
		before := countGoroutines(refill)[0]
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()

		close(first)
		time.Sleep(c.opts.connectTimeout + 2*c.opts.reconnectInitial)
		synctest.Wait()

		if got := mt.connectCount(); got != 3 {
			t.Fatalf("connects = %d, want 3", got)
		}
		if got := countGoroutines(refill)[0] - before; got != 1 {
			t.Errorf("%d rate limiters running after a failed attempt, want 1", got)
		}
	})
}

// TestReconnect_KeepsCallerSuppliedParts verifies that a transport and a rate
// limiter passed in as options, which every connection reuses, stay open.
func TestReconnect_KeepsCallerSuppliedParts(t *testing.T) {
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

		close(first)
		time.Sleep(2 * c.opts.reconnectInitial)
		synctest.Wait()

		if got := c.State(); got != event.ConnStateReady {
			t.Fatalf("State() = %v, want %v", got, event.ConnStateReady)
		}
		if c.opts.rateLimiter.(*noopLimiter).closed.Load() {
			t.Error("reconnect closed the caller's rate limiter")
		}
		mt.mu.Lock()
		defer mt.mu.Unlock()
		if mt.closes != 0 {
			t.Errorf("reconnect closed the caller's transport %d times, want 0", mt.closes)
		}
	})
}

// waitReady waits for the reconnect that follows a drop.
func waitReady(t *testing.T, c *Client) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for lost := false; ; {
		select {
		case evt := <-c.System():
			switch {
			case evt.Type == event.SystemTypeDisconnected:
				lost = true
			case lost && evt.Message == "reconnected and ready":
				return
			}
		case <-timeout:
			t.Fatalf("no reconnect within 5s: state = %v", c.State())
		}
	}
}

func waitState(t *testing.T, c *Client, want event.ConnState) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for c.State() != want {
		if time.Now().After(deadline) {
			t.Fatalf("State() = %v after 5s, want %v", c.State(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

// _connectionLoops are goroutines that every connection owns one of.
var _connectionLoops = []string{"(*TokenBucketLimiter).refill(", "(*TCP).writeLoop("}

// checkOneConnection checks that only one connection's goroutines were added
// since before, allowing stopped ones a moment to exit.
func checkOneConnection(t *testing.T, before []int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for i, loop := range _connectionLoops {
		got := countGoroutines(_connectionLoops)[i] - before[i]
		for got != 1 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
			got = countGoroutines(_connectionLoops)[i] - before[i]
		}
		if got != 1 {
			t.Errorf("%d goroutines in %s), want 1", got, loop)
		}
	}
}

// countGoroutines returns how many goroutines have each function on their stack.
func countGoroutines(funcs []string) []int {
	buf := make([]byte, 1<<20)
	stacks := string(buf[:runtime.Stack(buf, true)])
	counts := make([]int, len(funcs))
	for i, f := range funcs {
		counts[i] = strings.Count(stacks, f)
	}
	return counts
}

// tcpGateway is a loopback IB Gateway that completes the handshake, sends
// NextValidID, and holds the connection until drop.
type tcpGateway struct {
	port  int
	conns chan net.Conn
}

func newTCPGateway(t *testing.T) *tcpGateway {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	gw := &tcpGateway{port: ln.Addr().(*net.TCPAddr).Port, conns: make(chan net.Conn, 8)}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = io.ReadFull(conn, make([]byte, len("API\x00")))
			readTestFrame(conn) // version range
			writeTestFrame(conn, []byte("176\x0020250101 12:00:00 EST\x00"))
			readTestFrame(conn) // startAPI
			writeTestFrame(conn, nextValidIDMsg())
			gw.conns <- conn
		}
	}()
	return gw
}

// drop closes the oldest open connection.
func (gw *tcpGateway) drop() { _ = (<-gw.conns).Close() }

func writeTestFrame(conn net.Conn, payload []byte) {
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	_, _ = conn.Write(append(frame, payload...))
}

func readTestFrame(conn net.Conn) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return
	}
	_, _ = io.CopyN(io.Discard, conn, int64(binary.BigEndian.Uint32(header)))
}

// TestConnect_AfterLossWaitsForNextValidID covers calling Connect again after a
// loss with auto-reconnect off. It used to report Ready at once, on the strength
// of the NextValidID that the lost connection had received.
func TestConnect_AfterLossWaitsForNextValidID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan []byte, 1)
		first <- nextValidIDMsg()
		second := make(chan []byte, 1)
		mt := &scriptedTransport{sessions: []chan []byte{first, second}}
		c := newScriptedClient(t, mt, false)
		if err := c.Connect(t.Context()); err != nil {
			t.Fatalf("Connect() error: %v", err)
		}
		defer c.Disconnect()
		close(first)
		synctest.Wait()

		errc := make(chan error, 1)
		go func() { errc <- c.Connect(t.Context()) }()
		synctest.Wait()
		if got := c.State(); got != event.ConnStateConnected {
			t.Errorf("State() before NextValidID = %v, want %v", got, event.ConnStateConnected)
		}

		second <- nextValidIDMsg()
		if err := <-errc; err != nil {
			t.Errorf("second Connect() error: %v", err)
		}
		if got := c.State(); got != event.ConnStateReady {
			t.Errorf("State() after NextValidID = %v, want %v", got, event.ConnStateReady)
		}
	})
}
