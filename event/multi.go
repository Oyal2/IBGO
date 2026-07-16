package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// PositionMulti is one position from a ReqPositionsMulti subscription.
// The final event of the snapshot has Done=true and no data (mirrors
// decoder.py processPositionMultiMsg / positionMultiEnd).
type PositionMulti struct {
	ReqID     int
	Account   string
	ModelCode string

	// Contract fields, decoded in wire order (conID..tradingClass).
	ConID                        int
	Symbol                       string
	SecType                      string
	LastTradeDateOrContractMonth string
	Strike                       float64
	Right                        string
	Multiplier                   string
	Exchange                     string
	Currency                     string
	LocalSymbol                  string
	TradingClass                 string

	Position decimal.Decimal
	AvgCost  float64

	Done bool // set on positionMultiEnd

	Timestamp time.Time
}

// AccountMulti is one account value from a ReqAccountUpdatesMulti
// subscription. The final event of the snapshot has Done=true and no
// data (mirrors decoder.py accountUpdateMulti / accountUpdateMultiEnd).
type AccountMulti struct {
	ReqID     int
	Account   string
	ModelCode string
	Key       string
	Value     string
	Currency  string

	Done bool // set on accountUpdateMultiEnd

	Timestamp time.Time
}
