package transport

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// mockGateway simulates the IB Gateway side of a connection for testing.
// It performs the handshake and can send/receive framed messages.
type mockGateway struct {
	conn      net.Conn
	serverVer int
	connTime  string
}

func newMockGateway(conn net.Conn) *mockGateway {
	return &mockGateway{
		conn:      conn,
		serverVer: 176,
		connTime:  "20250115 09:30:00 EST",
	}
}

// acceptHandshake reads and validates the client handshake, then sends
// the server response and reads the startAPI message.
func (m *mockGateway) acceptHandshake(t *testing.T) {
	t.Helper()

	// Read "API\0" prefix (4 bytes).
	prefix := make([]byte, 4)
	if _, err := io.ReadFull(m.conn, prefix); err != nil {
		t.Fatalf("read API prefix: %v", err)
	}
	if string(prefix) != "API\x00" {
		t.Fatalf("expected API\\0, got %q", prefix)
	}

	// Read framed version range.
	versionRange, err := readFramed(m.conn)
	if err != nil {
		t.Fatalf("read version range: %v", err)
	}
	t.Logf("client version range: %s", versionRange)

	// Send framed handshake response: serverVersion\0connectionTime\0
	resp := make([]byte, 0, 64)
	resp = append(resp, []byte("176")...)
	resp = append(resp, protocol.NUL)
	resp = append(resp, []byte(m.connTime)...)
	resp = append(resp, protocol.NUL)

	if err := writeFramed(m.conn, resp); err != nil {
		t.Fatalf("write handshake response: %v", err)
	}

	// Read framed startAPI message.
	startAPI, err := readFramed(m.conn)
	if err != nil {
		t.Fatalf("read startAPI: %v", err)
	}
	t.Logf("startAPI payload: %q", startAPI)
}

// sendMessage writes a framed message to the client.
func (m *mockGateway) sendMessage(t *testing.T, payload []byte) {
	t.Helper()
	if err := writeFramed(m.conn, payload); err != nil {
		t.Fatalf("send message: %v", err)
	}
}

// close shuts down the mock gateway.
func (m *mockGateway) close() {
	err := m.conn.Close()
	if err != nil {
		slog.Warn("failed to close mock gateway connection", "error", err)
	}
}

// testLogger returns a silent logger for tests.
func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestTCP_ConnectAndHandshake(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	gw := newMockGateway(serverConn)
	defer gw.close()

	tp := &TCP{
		host:     "127.0.0.1",
		port:     4001,
		clientID: 1,
		logger:   testLogger(),
		incoming: make(chan []byte, _msgBufSize),
		outgoing: make(chan []byte, _writeBufSize),
	}
	tp.ctx, tp.cancel = context.WithCancel(context.Background())
	tp.conn = clientConn

	// Run handshake in the background.
	errCh := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		serverVer, connTime, err := performHandshake(ctx, clientConn, 1, "", "")
		if err == nil {
			tp.serverVersion = serverVer
			tp.connectionTime = connTime
		}
		errCh <- err
	}()

	// Mock gateway accepts the handshake.
	gw.acceptHandshake(t)

	// Check the handshake result.
	if err := <-errCh; err != nil {
		t.Fatalf("handshake failed: %v", err)
	}

	if tp.ServerVersion() != 176 {
		t.Errorf("server version = %d, want 176", tp.ServerVersion())
	}
	if tp.ConnectionTime() != "20250115 09:30:00 EST" {
		t.Errorf("connection time = %q, want %q", tp.ConnectionTime(), "20250115 09:30:00 EST")
	}
}

// TestTCP_ConnectReportsHandshakeError covers a gateway that hangs up during the
// handshake. Connect used to report the result of closing its own socket.
func TestTCP_ConnectReportsHandshakeError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		// Read everything first, so that closing sends EOF and not a reset.
		_, _ = io.ReadFull(conn, make([]byte, len("API\x00")))
		_, _ = readFramed(conn)
	}()

	tp := NewTCP("127.0.0.1", ln.Addr().(*net.TCPAddr).Port, 1, "", "", testLogger())
	defer func() { _ = tp.Close() }()
	if err := tp.Connect(t.Context()); !errors.Is(err, io.EOF) {
		t.Errorf("Connect() error = %v, want it to wrap io.EOF", err)
	}
}

func TestTCP_ReadLoop(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	gw := newMockGateway(serverConn)
	defer gw.close()

	tp := &TCP{
		host:     "127.0.0.1",
		port:     4001,
		clientID: 1,
		logger:   testLogger(),
		incoming: make(chan []byte, _msgBufSize),
		outgoing: make(chan []byte, _writeBufSize),
		conn:     clientConn,
	}
	tp.ctx, tp.cancel = context.WithCancel(context.Background())

	// Start the read loop.
	tp.wg.Add(1)
	go tp.readLoop()

	// Send a mock message from the "gateway."
	payload := []byte("9\x001\x0042\x00") // NextValidID, version=1, orderID=42
	gw.sendMessage(t, payload)

	// Read from the incoming channel.
	select {
	case msg := <-tp.incoming:
		if string(msg) != string(payload) {
			t.Errorf("got %q, want %q", msg, payload)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for message")
	}

	// Clean shutdown.
	tp.cancel()
	err := clientConn.Close()
	if err != nil {
		t.Fatalf("close client connection: %v", err)
	}
	tp.wg.Wait()
}

func TestTCP_WriteLoop(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() {
		if err := clientConn.Close(); err != nil {
			t.Fatalf("close client connection: %v", err)
		}
	}()

	tp := &TCP{
		host:     "127.0.0.1",
		port:     4001,
		clientID: 1,
		logger:   testLogger(),
		incoming: make(chan []byte, _msgBufSize),
		outgoing: make(chan []byte, _writeBufSize),
		conn:     clientConn,
	}
	tp.ctx, tp.cancel = context.WithCancel(context.Background())

	// Start the write loop.
	tp.wg.Add(1)
	go tp.writeLoop()

	// Frame a message and send through the outgoing channel.
	payload := []byte("hello\x00world\x00")
	frame := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(frame[:4], uint32(len(payload)))
	copy(frame[4:], payload)

	tp.outgoing <- frame

	// Read from the server side and verify.
	buf := make([]byte, len(frame))
	if _, err := io.ReadFull(serverConn, buf); err != nil {
		t.Fatalf("read from server side: %v", err)
	}

	if string(buf) != string(frame) {
		t.Errorf("got %q, want %q", buf, frame)
	}

	// Clean shutdown.
	tp.cancel()
	err := clientConn.Close()
	if err != nil {
		t.Fatalf("close client connection: %v", err)
	}
	tp.wg.Wait()
}

func TestTCP_SendBackpressure(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() {
		if err := serverConn.Close(); err != nil {
			t.Fatalf("close server connection: %v", err)
		}
	}()
	defer func() {
		if err := clientConn.Close(); err != nil {
			t.Fatalf("close client connection: %v", err)
		}
	}()

	tp := &TCP{
		host:     "127.0.0.1",
		port:     4001,
		clientID: 1,
		logger:   testLogger(),
		incoming: make(chan []byte, _msgBufSize),
		outgoing: make(chan []byte, 2), // Small buffer.
		conn:     clientConn,
	}
	tp.ctx, tp.cancel = context.WithCancel(context.Background())

	// Don't start the write loop — outgoing channel will fill up.
	if err := tp.Send([]byte("msg1")); err != nil {
		t.Fatalf("first send: %v", err)
	}
	if err := tp.Send([]byte("msg2")); err != nil {
		t.Fatalf("second send: %v", err)
	}

	// Third send should block. Cancel context to unblock it.
	done := make(chan error, 1)
	go func() {
		done <- tp.Send([]byte("msg3"))
	}()

	// Give it a moment to block, then cancel.
	time.Sleep(50 * time.Millisecond)
	tp.cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Error("expected error from cancelled send")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for cancelled send")
	}
}

func TestTCP_CloseIdempotent(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() {
		if err := clientConn.Close(); err != nil {
			t.Fatalf("close client connection: %v", err)
		}
	}()
	defer func() {
		if err := serverConn.Close(); err != nil {
			t.Fatalf("close server connection: %v", err)
		}
	}()

	tp := &TCP{
		host:     "127.0.0.1",
		port:     4001,
		clientID: 1,
		logger:   testLogger(),
		incoming: make(chan []byte, _msgBufSize),
		outgoing: make(chan []byte, _writeBufSize),
		conn:     clientConn,
	}
	tp.ctx, tp.cancel = context.WithCancel(context.Background())

	// Close twice — should not panic.
	if err := tp.Close(); err != nil {
		t.Errorf("first close: %v", err)
	}
	if err := tp.Close(); err != nil {
		t.Errorf("second close: %v", err)
	}
}

func TestHandshake_ParseResponse(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		wantVer   int
		wantTime  string
		wantError bool
	}{
		{
			name:     "valid response",
			data:     []byte("176\x0020250115 09:30:00 EST\x00"),
			wantVer:  176,
			wantTime: "20250115 09:30:00 EST",
		},
		{
			name:     "older server version",
			data:     []byte("151\x0020240101 08:00:00 EST\x00"),
			wantVer:  151,
			wantTime: "20240101 08:00:00 EST",
		},
		{
			name:      "too few fields",
			data:      []byte("176\x00"),
			wantError: true,
		},
		{
			name:      "non-numeric version",
			data:      []byte("abc\x00time\x00"),
			wantError: true,
		},
		{
			name:      "empty payload",
			data:      []byte{},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ver, connTime, err := parseHandshakeResponse(tt.data)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ver != tt.wantVer {
				t.Errorf("version = %d, want %d", ver, tt.wantVer)
			}
			if connTime != tt.wantTime {
				t.Errorf("connection time = %q, want %q", connTime, tt.wantTime)
			}
		})
	}
}

func TestFraming_RoundTrip(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() {
		if err := clientConn.Close(); err != nil {
			t.Fatalf("close client connection: %v", err)
		}
	}()
	defer func() {
		if err := serverConn.Close(); err != nil {
			t.Logf("failed to close server connection: %v", err)
		}
	}()

	payload := []byte("49\x001\x00") // CurrentTime message

	// Write framed message in background.
	go func() {
		err := writeFramed(serverConn, payload)
		if err != nil {
			t.Logf("writeFramed error: %v", err)
		}
	}()

	// Read it back.
	got, err := readFramed(clientConn)
	if err != nil {
		t.Fatalf("readFramed: %v", err)
	}
	if string(got) != string(payload) {
		t.Errorf("got %q, want %q", got, payload)
	}
}
