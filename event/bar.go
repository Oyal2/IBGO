package event

import "github.com/Oyal2/IBGO/decimal"

// OHLCV represents a single OHLCV bar (historical or real-time).
type OHLCV struct {
	Date   string
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume decimal.Decimal
	WAP    decimal.Decimal
	Count  int
}

// Bar wraps a Bar with request metadata.
type Bar struct {
	ReqID int
	OHLCV
	Done bool // True on the final bar of a historical request.
}
