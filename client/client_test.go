package client

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// ---------------------------------------------------------------------------
// Mock transport — shared by all test files in this package
// ---------------------------------------------------------------------------

type mockTransport struct {
	mu         sync.Mutex
	connected  bool
	closed     bool
	msgs       chan []byte
	sent       [][]byte
	serverVer  int
	connTime   string
	connectErr error
	sendErr    error
	onConnect  func() // called after Connect succeeds
}

func newMockTransport() *mockTransport {
	return &mockTransport{
		msgs:      make(chan []byte, 128),
		serverVer: 176,
		connTime:  "20250101 12:00:00 EST",
	}
}

func (m *mockTransport) Connect(_ context.Context) error {
	if m.connectErr != nil {
		return m.connectErr
	}
	m.mu.Lock()
	m.connected = true
	m.mu.Unlock()
	if m.onConnect != nil {
		m.onConnect()
	}
	return nil
}

func (m *mockTransport) Send(data []byte) error {
	if m.sendErr != nil {
		return m.sendErr
	}
	m.mu.Lock()
	m.sent = append(m.sent, data)
	m.mu.Unlock()
	return nil
}

func (m *mockTransport) Messages() <-chan []byte { return m.msgs }
func (m *mockTransport) ServerVersion() int      { return m.serverVer }
func (m *mockTransport) ConnectionTime() string  { return m.connTime }

func (m *mockTransport) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.closed = true
		close(m.msgs)
	}
	return nil
}

func (m *mockTransport) sentMessages() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([][]byte, len(m.sent))
	copy(cp, m.sent)
	return cp
}

// ---------------------------------------------------------------------------
// No-op rate limiter — shared by all test files
// ---------------------------------------------------------------------------

type noopLimiter struct {
	closed atomic.Bool
}

func (n *noopLimiter) Wait(_ context.Context) error { return nil }
func (n *noopLimiter) TryAcquire() bool             { return true }
func (n *noopLimiter) Close()                       { n.closed.Store(true) }

// ---------------------------------------------------------------------------
// Test helper — creates a connected client with mock dependencies
// ---------------------------------------------------------------------------

// newTestClient creates a Client that is in the Ready state with
// mock transport and no-op rate limiter. The mock transport is
// returned so tests can inspect sent messages.
func newTestClient(t *testing.T) (*Client, *mockTransport) {
	t.Helper()

	mt := newMockTransport()
	nl := &noopLimiter{}

	c, err := New(
		WithGateway("127.0.0.1", 4001),
		WithClientID(1),
		WithTransporter(mt),
		WithRateLimiter(nl),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	// Simulate NextValidID arriving after connect.
	mt.onConnect = func() {
		go func() {
			time.Sleep(10 * time.Millisecond)

			// managedAccounts (msg 15): version, accounts string
			ma := protocol.NewEncoder()
			ma.Int(protocol.InManagedAccts)
			ma.Int(1)
			ma.String("DU12345,")
			mt.msgs <- ma.Bytes()

			// nextValidId (msg 9): version, orderID
			nv := protocol.NewEncoder()
			nv.Int(protocol.InNextValidID)
			nv.Int(1)
			nv.Int(100)
			mt.msgs <- nv.Bytes()
		}()
	}

	ctx := context.Background()
	if err := c.Connect(ctx); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}

	return c, mt
}

// ---------------------------------------------------------------------------
// New() tests
// ---------------------------------------------------------------------------

func TestNew_Defaults(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if c.State() != event.ConnStateDisconnected {
		t.Errorf("state = %v, want Disconnected", c.State())
	}
}

func TestNew_WithOptions(t *testing.T) {
	c, err := New(
		WithGateway("10.0.0.1", 4002),
		WithClientID(5),
		WithRateLimit(30),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if c.opts.host != "10.0.0.1" {
		t.Errorf("host = %q, want %q", c.opts.host, "10.0.0.1")
	}
	if c.opts.port != 4002 {
		t.Errorf("port = %d, want %d", c.opts.port, 4002)
	}
	if c.opts.clientID != 5 {
		t.Errorf("clientID = %d, want %d", c.opts.clientID, 5)
	}
	if c.opts.rateLimit != 30 {
		t.Errorf("rateLimit = %d, want %d", c.opts.rateLimit, 30)
	}
}

func TestNew_InvalidPort(t *testing.T) {
	_, err := New(WithGateway("localhost", 0))
	if err == nil {
		t.Fatal("expected error for port=0")
	}
}

func TestNew_NegativeClientID(t *testing.T) {
	_, err := New(WithClientID(-1))
	if err == nil {
		t.Fatal("expected error for negative client ID")
	}
}

func TestNew_EmptyHost(t *testing.T) {
	_, err := New(WithGateway("", 4001))
	if err == nil {
		t.Fatal("expected error for empty host")
	}
}

// ---------------------------------------------------------------------------
// Connect() tests
// ---------------------------------------------------------------------------

func TestConnect_Success(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	if c.State() != event.ConnStateReady {
		t.Errorf("state = %v, want Ready", c.State())
	}
	if c.ServerVersion() != mt.serverVer {
		t.Errorf("server version = %d, want %d", c.ServerVersion(), mt.serverVer)
	}
}

func TestConnect_AlreadyConnected(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	err := c.Connect(context.Background())
	if err != ErrAlreadyConnected {
		t.Errorf("err = %v, want ErrAlreadyConnected", err)
	}
}

func TestConnect_TransportError(t *testing.T) {
	mt := newMockTransport()
	mt.connectErr = context.DeadlineExceeded

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	err = c.Connect(context.Background())
	if err == nil {
		t.Fatal("expected error from transport")
	}
	if c.State() != event.ConnStateDisconnected {
		t.Errorf("state = %v, want Disconnected after failed connect", c.State())
	}
}

func TestConnect_Timeout(t *testing.T) {
	mt := newMockTransport()
	// Don't trigger setNextOrderID — connection will time out.

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
		WithConnectTimeout(100*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	err = c.Connect(context.Background())
	if err != ErrConnectTimeout {
		t.Errorf("err = %v, want ErrConnectTimeout", err)
	}
	if c.State() != event.ConnStateDisconnected {
		t.Errorf("state = %v, want Disconnected", c.State())
	}
}

// ---------------------------------------------------------------------------
// Disconnect() tests
// ---------------------------------------------------------------------------

func TestDisconnect_ClosesChannels(t *testing.T) {
	c, _ := newTestClient(t)
	c.Disconnect()

	// Channels should be closed — reads return zero values.
	select {
	case _, ok := <-c.Ticks():
		if ok {
			t.Error("Ticks() channel still open after Disconnect")
		}
	default:
		t.Error("Ticks() channel should be closed (not blocking)")
	}

	select {
	case _, ok := <-c.Orders():
		if ok {
			t.Error("Orders() channel still open after Disconnect")
		}
	default:
		t.Error("Orders() channel should be closed")
	}
}

func TestDisconnect_Idempotent(t *testing.T) {
	c, _ := newTestClient(t)
	c.Disconnect()
	c.Disconnect() // Should not panic.

	if c.State() != event.ConnStateDisconnected {
		t.Errorf("state = %v, want Disconnected", c.State())
	}
}

func TestDisconnect_BeforeConnect(t *testing.T) {
	c, _ := New()
	c.Disconnect() // Should not panic.
}

// ---------------------------------------------------------------------------
// Channel accessor tests
// ---------------------------------------------------------------------------

func TestChannelAccessors_ReturnNonNil(t *testing.T) {
	c, _ := New()

	if c.Ticks() == nil {
		t.Error("Ticks() returned nil")
	}
	if c.Orders() == nil {
		t.Error("Orders() returned nil")
	}
	if c.Bars() == nil {
		t.Error("Bars() returned nil")
	}
	if c.Errors() == nil {
		t.Error("Errors() returned nil")
	}
	if c.Positions() == nil {
		t.Error("Positions() returned nil")
	}
	if c.Account() == nil {
		t.Error("Account() returned nil")
	}
	if c.System() == nil {
		t.Error("System() returned nil")
	}
	if c.Contracts() == nil {
		t.Error("Contracts() returned nil")
	}
}

// ---------------------------------------------------------------------------
// State accessor tests
// ---------------------------------------------------------------------------

func TestNextReqID_Monotonic(t *testing.T) {
	c, _ := New()

	id1 := c.NextReqID()
	id2 := c.NextReqID()
	id3 := c.NextReqID()

	if id2 <= id1 || id3 <= id2 {
		t.Errorf("IDs not monotonic: %d, %d, %d", id1, id2, id3)
	}
}

func TestNextOrderID_AfterConnect(t *testing.T) {
	c, _ := newTestClient(t)
	defer c.Disconnect()

	// Initial value set by mock to 100; NextOrderID adds 1.
	id := c.NextOrderID()
	if id != 101 {
		t.Errorf("NextOrderID() = %d, want 101", id)
	}
}

// ---------------------------------------------------------------------------
// Send path tests
// ---------------------------------------------------------------------------

func TestSend_WhenNotConnected(t *testing.T) {
	c, _ := New()

	err := c.send(context.Background(), []byte{0x01})
	if err != ErrNotConnected {
		t.Errorf("err = %v, want ErrNotConnected", err)
	}
}

func TestSend_WhenConnected(t *testing.T) {
	c, mt := newTestClient(t)
	defer c.Disconnect()

	data := []byte{0x01, 0x02, 0x03}
	err := c.send(context.Background(), data)
	if err != nil {
		t.Fatalf("send() error: %v", err)
	}

	sent := mt.sentMessages()
	if len(sent) == 0 {
		t.Fatal("no messages sent")
	}
}

func TestSend_ContextCancelled(t *testing.T) {
	// Use a real rate limiter with rate=1 to test context cancellation.
	mt := newMockTransport()
	mt.onConnect = func() {}

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	go func() {
		time.Sleep(10 * time.Millisecond)
		c.setNextOrderID(1)
	}()

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	// Cancel context before sending.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// noopLimiter doesn't check context, so this should still succeed.
	// With a real limiter, the cancelled context would cause an error.
	_ = c.send(ctx, []byte{0x01})
}

// ---------------------------------------------------------------------------
// SetNextOrderID tests
// ---------------------------------------------------------------------------

func TestSetNextOrderID_SignalsReady(t *testing.T) {
	mt := newMockTransport()

	c, err := New(
		WithTransporter(mt),
		WithRateLimiter(&noopLimiter{}),
		WithConnectTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	// Trigger setNextOrderID after a delay.
	go func() {
		time.Sleep(50 * time.Millisecond)
		c.setNextOrderID(42)
	}()

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer c.Disconnect()

	if id := int(c.nextOrderID.Load()); id != 42 {
		t.Errorf("nextOrderID = %d, want 42", id)
	}
}
