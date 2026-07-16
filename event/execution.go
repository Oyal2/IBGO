package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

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
	Shares        decimal.Decimal
	Price         float64
	PermID        int
	ClientID      int
	Liquidation   int
	CumQty        decimal.Decimal
	AvgPrice      float64
	OrderRef      string
	LastLiquidity int

	// PendingPriceRevision is true when this execution's price is subject
	// to revision. Populated only for server >= 178 (PENDING_PRICE_REVISION).
	PendingPriceRevision bool

	// Submitter identifies who submitted the order. Populated only for
	// server >= 198 (SUBMITTER).
	Submitter string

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
