package event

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
	Quantity                     float64
	AvgCost                      float64
	Done                         bool // True on positionEnd message.
}
