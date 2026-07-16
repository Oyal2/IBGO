package event

import "time"

// ScannerData is one row of a scanner result. The final event of each
// scan snapshot has Done=true and no data.
type ScannerData struct {
	ReqID   int
	Rank    int
	ConID   int
	Symbol  string
	SecType string

	LastTradeDateOrContractMonth string

	Strike   float64
	Right    string
	Exchange string
	Currency string

	LocalSymbol  string
	MarketName   string
	TradingClass string

	Distance   string
	Benchmark  string
	Projection string
	LegsStr    string

	Done bool

	Timestamp time.Time
}

// ScannerParameters carries the scanner parameters XML document.
type ScannerParameters struct {
	XML       string
	Timestamp time.Time
}
