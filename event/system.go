package event

import "time"

// ConnState represents the current state of the client connection.
type ConnState int

const (
	// ConnStateDisconnected indicates no active connection to IB Gateway/TWS.
	// This is the zero value and default state.
	ConnStateDisconnected ConnState = iota

	// ConnStateConnecting indicates a TCP connection attempt is in progress.
	ConnStateConnecting

	// ConnStateConnected indicates the TCP socket is open and the handshake
	// (API\0 → version negotiation) has completed successfully.
	ConnStateConnected

	// ConnStateReady indicates the startAPI message has been sent and the
	// NextValidID response has been received. The client is fully operational.
	ConnStateReady

	// ConnStateReconnecting indicates the connection was lost and the client
	// is attempting to re-establish it with exponential backoff.
	ConnStateReconnecting
)

// String returns a human-readable representation of the ConnState.
func (s ConnState) String() string {
	switch s {
	case ConnStateDisconnected:
		return "disconnected"
	case ConnStateConnecting:
		return "connecting"
	case ConnStateConnected:
		return "connected"
	case ConnStateReady:
		return "ready"
	case ConnStateReconnecting:
		return "reconnecting"
	default:
		return "unknown"
	}
}

// SystemType classifies system-level events on the System channel.
type SystemType int

const (
	// SystemTypeUnknown is the zero value. It should not appear in practice.
	SystemTypeUnknown SystemType = iota

	// SystemTypeConnected fires when TCP + handshake completes.
	SystemTypeConnected

	// SystemTypeReady fires when NextValidID is received and the client
	// is fully operational.
	SystemTypeReady

	// SystemTypeDisconnected fires when the connection is closed,
	// either intentionally or due to an error.
	SystemTypeDisconnected

	// SystemTypeReconnecting fires when the client begins a reconnection attempt.
	SystemTypeReconnecting

	// SystemTypeServerTime fires in response to a ReqCurrentTime request.
	SystemTypeServerTime

	// SystemTypeMarketDataType fires in response to a reqMarketDataType request.
	SystemTypeMarketDataType
)

// String returns a human-readable representation of the SystemType.
func (t SystemType) String() string {
	switch t {
	case SystemTypeConnected:
		return "connected"
	case SystemTypeReady:
		return "ready"
	case SystemTypeDisconnected:
		return "disconnected"
	case SystemTypeReconnecting:
		return "reconnecting"
	case SystemTypeServerTime:
		return "server_time"
	default:
		return "unknown"
	}
}

// System carries connection lifecycle and system-level information.
type System struct {
	Type           SystemType
	Message        string
	ServerTime     time.Time
	NextOrderID    int
	ReqID          int
	MarketDataType int
	Timestamp      time.Time
}
