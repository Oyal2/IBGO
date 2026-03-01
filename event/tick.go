package event

import "time"

// Tick represents a single market data update received from
// IB Gateway/TWS. Each tick carries a single field update (price,
// size, or string value) identified by TickType.
type Tick struct {
	ReqID     int
	TickType  int
	Price     float64
	Size      float64
	Value     string    // For string-type ticks (e.g., last trade timestamp).
	Timestamp time.Time // When the client received this tick.
}
