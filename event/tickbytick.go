package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// Tick-by-tick data types (TickByTick.Type), matching the official wire
// values.
const (
	TickByTickNone     = 0
	TickByTickLast     = 1
	TickByTickAllLast  = 2
	TickByTickBidAsk   = 3
	TickByTickMidPoint = 4
)

// TickByTick is one tick from a ReqTickByTickData subscription, mirroring
// the official tickByTickAllLast/BidAsk/MidPoint callbacks. Which field
// group is populated depends on Type.
type TickByTick struct {
	ReqID int
	Type  int       // TickByTickLast, AllLast, BidAsk, or MidPoint.
	Time  time.Time // Exchange timestamp (second resolution).

	// Last / AllLast fields.
	Price             float64
	Size              decimal.Decimal
	PastLimit         bool
	Unreported        bool
	Exchange          string
	SpecialConditions string

	// BidAsk fields.
	BidPrice    float64
	AskPrice    float64
	BidSize     decimal.Decimal
	AskSize     decimal.Decimal
	BidPastLow  bool
	AskPastHigh bool

	// MidPoint field.
	MidPoint float64

	Timestamp time.Time // When the client received this tick.
}

// HistoricalTick is one midpoint tick from ReqHistoricalTicks
// (whatToShow "MIDPOINT").
type HistoricalTick struct {
	Time  time.Time
	Price float64
	Size  decimal.Decimal
}

// HistoricalTickBidAsk is one bid/ask tick from ReqHistoricalTicks
// (whatToShow "BID_ASK").
type HistoricalTickBidAsk struct {
	Time        time.Time
	BidPrice    float64
	AskPrice    float64
	BidSize     decimal.Decimal
	AskSize     decimal.Decimal
	AskPastHigh bool
	BidPastLow  bool
}

// HistoricalTickLast is one trade tick from ReqHistoricalTicks
// (whatToShow "TRADES").
type HistoricalTickLast struct {
	Time              time.Time
	Price             float64
	Size              decimal.Decimal
	PastLimit         bool
	Unreported        bool
	Exchange          string
	SpecialConditions string
}

// HistoricalTicks delivers one batch of a ReqHistoricalTicks response.
// Exactly one of the three slices is populated, matching whatToShow.
// Done marks the final batch of the request.
type HistoricalTicks struct {
	ReqID    int
	MidPoint []HistoricalTick
	BidAsk   []HistoricalTickBidAsk
	Last     []HistoricalTickLast
	Done     bool

	Timestamp time.Time
}
