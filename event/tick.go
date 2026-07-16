package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// Tick represents a single market data update received from
// IB Gateway/TWS. Each tick carries a single field update (price,
// size, or string value) identified by TickType.
type Tick struct {
	ReqID     int
	TickType  int
	Price     float64
	Size      decimal.Decimal
	Value     string    // For string-type ticks (e.g., last trade timestamp).
	Timestamp time.Time // When the client received this tick.

	// Greeks carries option model values on tickOptionComputation
	// updates; nil for all other tick types.
	Greeks *TickGreeks

	// ReqParams carries per-subscription market data parameters
	// (tickReqParams); nil for all other tick types. Delivered once at
	// the start of a market data subscription with TickType
	// TickTypeReqParams.
	ReqParams *TickReqParams

	// EFP carries Exchange for Physical data on tickEFP updates; nil for
	// all other tick types.
	EFP *TickEFP
}

// TickTypeReqParams is the synthetic tick type used to deliver
// tickReqParams metadata on the Ticks channel.
const TickTypeReqParams = -1

// TickGreeks holds the option model computation delivered by the
// tickOptionComputation message. Values IB reports as "not computed"
// (impliedVol < 0, delta == -2, optPrice/pvDividend == -1 on the wire)
// are normalized to math.MaxFloat64, the library's unset sentinel.
type TickGreeks struct {
	TickAttrib int
	ImpliedVol float64
	Delta      float64
	OptPrice   float64
	PvDividend float64
	Gamma      float64
	Vega       float64
	Theta      float64
	UndPrice   float64
}

// TickReqParams reports the market data parameters for a subscription:
// the minimum price increment, the exchange whose BBO is shown, and the
// snapshot permission mask.
type TickReqParams struct {
	MinTick             float64
	BBOExchange         string
	SnapshotPermissions int
}

// TickEFP holds Exchange for Physical market data delivered by the
// tickEFP message.
type TickEFP struct {
	BasisPoints              float64
	FormattedBasisPoints     string
	ImpliedFuturesPrice      float64
	HoldDays                 int
	FutureLastTradeDate      string
	DividendImpact           float64
	DividendsToLastTradeDate float64
}
