package event

import "time"

// Execution represents a single fill (execution) for an order.
// Delivered when an order fills fully or partially.
type Execution struct {
	ReqID         int
	OrderID       int
	ExecID        string
	Time          time.Time
	Account       string
	Exchange      string
	Side          string // "BOT" or "SLD"
	Shares        float64
	Price         float64
	PermID        int
	ClientID      int
	Liquidation   int
	CumQty        float64
	AvgPrice      float64
	OrderRef      string
	LastLiquidity int

	// Contract identification.
	ConID    int
	Symbol   string
	SecType  string
	Currency string

	Done bool // True on execDetailsEnd message.
}

// Commission reports the commission and realized P&L for a fill.
// Arrives shortly after the corresponding Execution, correlated by ExecID.
type Commission struct {
	ExecID              string
	Commission          float64
	Currency            string
	RealizedPNL         float64
	Yield               float64
	YieldRedemptionDate int // YYYYMMDD or 0
}
