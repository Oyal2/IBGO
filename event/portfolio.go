package event

import "github.com/Oyal2/IBGO/decimal"

// Portfolio represents a live portfolio position with market value and P&L.
// Delivered via reqAccountUpdates subscription (same as Account, but carries
// per-position data with unrealized/realized P&L).
type Portfolio struct {
	Account       string
	ConID         int
	Symbol        string
	SecType       string
	Exchange      string
	Currency      string
	Quantity      decimal.Decimal
	MarketPrice   float64
	MarketValue   float64
	AvgCost       float64
	UnrealizedPNL float64
	RealizedPNL   float64
}
