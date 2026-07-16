package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// OptionChainParams delivers one exchange's option chain parameters from
// ReqSecDefOptParams (the official securityDefinitionOptionParameter
// callback). The final event of a request has Done=true and no data.
type OptionChainParams struct {
	ReqID           int
	Exchange        string
	UnderlyingConID int
	TradingClass    string
	Multiplier      string
	Expirations     []string
	Strikes         []float64
	Done            bool

	Timestamp time.Time
}

// HeadTimestamp reports the earliest available historical data point for
// a contract (ReqHeadTimestamp).
type HeadTimestamp struct {
	ReqID     int
	Time      string // Formatted per the request's formatDate.
	Timestamp time.Time
}

// HistogramEntry is one price level of a histogram.
type HistogramEntry struct {
	Price float64
	Size  decimal.Decimal
}

// Histogram delivers the ReqHistogramData response.
type Histogram struct {
	ReqID     int
	Entries   []HistogramEntry
	Timestamp time.Time
}

// HistoricalSession is one trading session in a historical schedule.
type HistoricalSession struct {
	StartDateTime string
	EndDateTime   string
	RefDate       string
}

// HistoricalSchedule delivers the trading-schedule response produced by
// ReqHistoricalData with whatToShow "SCHEDULE".
type HistoricalSchedule struct {
	ReqID         int
	StartDateTime string
	EndDateTime   string
	TimeZone      string
	Sessions      []HistoricalSession

	Timestamp time.Time
}
