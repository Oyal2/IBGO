// Package transport manages the TCP socket connection to IB Gateway/TWS,
// including the handshake, message framing, and read/write loops.
package transport

import "context"

// Transporter defines the interface for communicating with IB Gateway/TWS.
// Implement this interface to provide custom transport behavior such as
// TLS, Unix sockets, recording/replay for backtesting, or mocks for testing.
type Transporter interface {
	Connect(ctx context.Context) error
	Send(data []byte) error
	Messages() <-chan []byte
	ServerVersion() int
	ConnectionTime() string
	Close() error
}
