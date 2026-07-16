package event

import "github.com/Oyal2/IBGO/decimal"

// Position represents a single portfolio position.
type Position struct {
	Account                      string
	ConID                        int
	LastTradeDateOrContractMonth string
	Strike                       float64
	Right                        string
	Multiplier                   string
	Symbol                       string
	LocalSymbol                  string
	TradingClass                 string
	SecType                      string
	Exchange                     string
	Currency                     string
	Quantity                     decimal.Decimal
	AvgCost                      float64
	Done                         bool // True on positionEnd message.
}
