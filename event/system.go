package event

import (
	"time"

	"github.com/Oyal2/IBGO/twsconfig"
)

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

	// SystemTypeRerouteMktData fires when IB instructs the client to
	// re-request market data for a derivative directly from the
	// underlying's exchange (ConID/Exchange fields identify it).
	SystemTypeRerouteMktData

	// SystemTypeRerouteMktDepth is the market-depth variant of
	// SystemTypeRerouteMktData.
	SystemTypeRerouteMktDepth

	// SystemTypeUserInfo fires in response to a ReqUserInfo request.
	// Message carries the account's white-branding ID.
	SystemTypeUserInfo

	// SystemTypeDeltaNeutralValidation fires when TWS confirms the delta
	// neutral contract attached to an order. ReqID and ConID identify
	// the order/contract; Message reports the delta and price IB
	// computed, formatted as "delta=%g price=%g".
	SystemTypeDeltaNeutralValidation

	// SystemTypeConfig fires in response to a ReqConfig request.
	// Config carries the current TWS/Gateway configuration.
	SystemTypeConfig

	// SystemTypeConfigUpdate fires in response to an UpdateConfig request.
	// ConfigUpdate carries the result (status/errors/warnings).
	SystemTypeConfigUpdate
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
	case SystemTypeMarketDataType:
		return "market_data_type"
	case SystemTypeRerouteMktData:
		return "reroute_mkt_data"
	case SystemTypeRerouteMktDepth:
		return "reroute_mkt_depth"
	case SystemTypeUserInfo:
		return "user_info"
	case SystemTypeDeltaNeutralValidation:
		return "delta_neutral_validation"
	case SystemTypeConfig:
		return "config"
	case SystemTypeConfigUpdate:
		return "config_update"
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

	// Reroute fields (SystemTypeRerouteMktData/RerouteMktDepth): the
	// underlying contract to re-request directly.
	ConID    int
	Exchange string

	// Config (SystemTypeConfig) carries the response to a ReqConfig
	// request.
	Config *twsconfig.Settings

	// ConfigUpdate (SystemTypeConfigUpdate) carries the response to an
	// UpdateConfig request.
	ConfigUpdate *twsconfig.UpdateResult

	Timestamp time.Time
}
