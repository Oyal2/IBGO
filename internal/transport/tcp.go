package transport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"
)

const (
	_readBufSize  = 4096
	_writeBufSize = 256
	_msgBufSize   = 1024
)

// TCP implements the Transport interface over a TCP socket connection
// to IB Gateway or TWS.
//
// Lifecycle:
//  1. New() creates the transport with config.
//  2. Connect() dials TCP, performs the v100+ handshake.
//  3. Read goroutine deframes incoming messages → Messages() channel.
//  4. Write goroutine serializes outbound messages → TCP socket.
//  5. Close() tears down the connection and all goroutines.
type TCP struct {
	host     string
	port     int
	clientID int
	logger   *slog.Logger

	// connectOptions is appended to the handshake version range;
	// optionalCapabilities is forwarded in startAPI. Both usually empty.
	connectOptions       string
	optionalCapabilities string

	conn net.Conn

	// Incoming messages after deframing (read goroutine → dispatcher).
	incoming chan []byte

	// Outgoing messages before framing (send callers → write goroutine).
	outgoing chan []byte

	// Handshake results.
	serverVersion  int
	connectionTime string

	// Lifecycle management.
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	closeOnce         sync.Once
	closeIncomingOnce sync.Once
}

// NewTCP creates a new TCP transport. Call Connect() to establish the
// connection. connectOptions and optionalCapabilities are the handshake
// extensibility hooks of the official client; pass "" for both unless IB
// has assigned you specific values.
func NewTCP(host string, port, clientID int, connectOptions, optionalCapabilities string, logger *slog.Logger) *TCP {
	ctx, cancel := context.WithCancel(context.Background())
	return &TCP{
		host:                 host,
		port:                 port,
		clientID:             clientID,
		connectOptions:       connectOptions,
		optionalCapabilities: optionalCapabilities,
		logger:               logger,
		incoming:             make(chan []byte, _msgBufSize),
		outgoing:             make(chan []byte, _writeBufSize),
		ctx:                  ctx,
		cancel:               cancel,
	}
}

// Connect dials the TCP socket and performs the v100+ handshake.
// It blocks until the handshake completes or ctx expires.
func (t *TCP) Connect(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", t.host, t.port)

	t.logger.Debug("dialing", "addr", addr)

	// Dial with the caller's context for timeout/cancellation.
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	t.conn = conn

	t.logger.Debug("tcp connected", "addr", addr)

	// Perform the v100+ handshake.
	serverVer, connTime, err := performHandshake(ctx, conn, t.clientID, t.connectOptions, t.optionalCapabilities)
	if err != nil {
		err = conn.Close()
		if err != nil {
			t.logger.Warn("failed to close connection after handshake error", "error", err)
		}
		return fmt.Errorf("handshake: %w", err)
	}

	t.serverVersion = serverVer
	t.connectionTime = connTime

	t.logger.Debug("handshake complete",
		"server_version", serverVer,
		"connection_time", connTime,
	)

	// Start read and write goroutines.
	t.wg.Add(2)
	go t.readLoop()
	go t.writeLoop()

	return nil
}

// Send queues a pre-framed message for transmission. Safe for concurrent use.
// Blocks if the outbound buffer is full (backpressure).
func (t *TCP) Send(data []byte) error {
	select {
	case t.outgoing <- data:
		return nil
	case <-t.ctx.Done():
		return fmt.Errorf("transport closed: %w", t.ctx.Err())
	}
}

// Messages returns a read-only channel of deframed incoming messages.
// Each []byte is a single message payload (no length prefix).
// The channel is closed when the connection terminates.
func (t *TCP) Messages() <-chan []byte {
	return t.incoming
}

// ServerVersion returns the negotiated server version from the handshake.
func (t *TCP) ServerVersion() int {
	return t.serverVersion
}

// ConnectionTime returns the server timestamp string from the handshake.
func (t *TCP) ConnectionTime() string {
	return t.connectionTime
}

// Close terminates the connection and waits for all goroutines to exit.
// Safe to call multiple times.
func (t *TCP) Close() error {
	var err error
	t.closeOnce.Do(func() {
		t.cancel()
		if t.conn != nil {
			err = t.conn.Close()
		}
		t.wg.Wait()
		t.closeIncomingChan()
	})
	return err
}

// closeIncomingChan closes the incoming channel exactly once.
// Called from both readLoop (on unexpected disconnect) and Close (on
// intentional shutdown). The sync.Once prevents a double-close panic.
func (t *TCP) closeIncomingChan() {
	t.closeIncomingOnce.Do(func() {
		close(t.incoming)
	})
}

// ---------------------------------------------------------------------------
// Read loop: TCP socket → deframed messages → incoming channel
// ---------------------------------------------------------------------------

// readLoop continuously reads framed messages from the TCP socket, deframes
// them, and sends the payloads to the incoming channel.
//
// TWS v100+ wire format: [4-byte big-endian length][payload]
//
// This goroutine owns the read side of the socket. It exits when the
// socket is closed or an unrecoverable read error occurs.
func (t *TCP) readLoop() {
	defer t.wg.Done()
	defer t.logger.Debug("read loop exited")
	// Always close incoming when readLoop exits. This signals the dispatch
	// loop (via ok=false) that the connection is gone, even when Close() has
	// not been called yet (e.g. the server sent EOF unexpectedly).
	// closeIncomingChan uses sync.Once so Close() calling it again is a no-op.
	defer t.closeIncomingChan()

	header := make([]byte, 4)

	for {
		// Check if we've been asked to stop.
		select {
		case <-t.ctx.Done():
			return
		default:
		}

		// Read the 4-byte length prefix.
		if err := t.readFull(header); err != nil {
			if t.ctx.Err() != nil {
				return // Intentional close.
			}
			t.logger.Warn("read header failed", "error", err)
			return
		}

		msgLen := int(binary.BigEndian.Uint32(header))
		if msgLen <= 0 || msgLen > 10*1024*1024 { // Sanity: max 10MB per message.
			t.logger.Warn("invalid message length", "length", msgLen)
			return
		}

		// Read the payload.
		payload := make([]byte, msgLen)
		if err := t.readFull(payload); err != nil {
			if t.ctx.Err() != nil {
				return
			}
			t.logger.Warn("read payload failed", "error", err, "expected", msgLen)
			return
		}

		// Send to the incoming channel. Drop if consumer is too slow
		// and the buffer is full — log a warning so users can increase
		// buffer size.
		select {
		case t.incoming <- payload:
		case <-t.ctx.Done():
			return
		}
	}
}

// ---------------------------------------------------------------------------
// Write loop: outgoing channel → framed messages → TCP socket
// ---------------------------------------------------------------------------

// writeLoop reads messages from the outgoing channel and writes them to
// the TCP socket. Messages are expected to already be framed (length prefix
// included) by the caller.
//
// This goroutine owns the write side of the socket. It exits when the
// context is cancelled or a write error occurs.
func (t *TCP) writeLoop() {
	defer t.wg.Done()
	defer t.logger.Debug("write loop exited")

	for {
		select {
		case <-t.ctx.Done():
			return

		case data, ok := <-t.outgoing:
			if !ok {
				return
			}

			if _, err := t.conn.Write(data); err != nil {
				if t.ctx.Err() != nil {
					return // Intentional close.
				}
				// Tear the connection down rather than exit quietly. With only
				// this goroutine gone, the socket stays open, readLoop keeps
				// running, and every later Send blocks once the outgoing buffer
				// fills, so the client never learns the connection is dead.
				// Canceling and closing ends readLoop, which closes incoming
				// and surfaces the loss the same way a read failure does.
				t.logger.Warn("write failed; closing connection", "error", err)
				t.cancel()
				_ = t.conn.Close()
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// setReadDeadline sets a deadline on the socket read so the read loop
// can periodically check ctx.Done(). Without this, a blocking read on
// a healthy but idle connection would never check for cancellation.
func (t *TCP) setReadDeadline() error {
	return t.conn.SetReadDeadline(time.Now().Add(1 * time.Second))
}

// readFull fills buf from the socket, treating a read-deadline expiry as a
// chance to check for cancellation rather than as a failure.
//
// It keeps the bytes already read across a timeout. io.ReadFull under a single
// deadline did not: a timeout partway through a length prefix was retried from
// scratch, discarding the bytes already consumed and desynchronising the
// stream, and a payload still arriving when the one-second deadline expired
// ended the connection. The official client likewise keeps a running buffer
// across its per-recv timeouts (connection.py, reader.py).
func (t *TCP) readFull(buf []byte) error {
	n := 0
	for n < len(buf) {
		if err := t.ctx.Err(); err != nil {
			return err
		}
		if err := t.setReadDeadline(); err != nil {
			return fmt.Errorf("set read deadline: %w", err)
		}
		m, err := t.conn.Read(buf[n:])
		n += m
		if err != nil {
			if isTimeout(err) {
				continue
			}
			if errors.Is(err, io.EOF) && n > 0 && n < len(buf) {
				return io.ErrUnexpectedEOF
			}
			return err
		}
	}
	return nil
}

// isTimeout reports whether the error is a net timeout.
func isTimeout(err error) bool {
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return true
	}
	return false
}
