package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// PnL delivers profit-and-loss updates from ReqPnL (account level) and
// ReqPnLSingle (per position). Single-position events set Single=true and
// populate Position and Value. Optional values IB did not report carry
// math.MaxFloat64, the library's unset sentinel.
type PnL struct {
	ReqID         int
	DailyPnL      float64
	UnrealizedPnL float64
	RealizedPnL   float64

	// Single-position fields (ReqPnLSingle only).
	Single   bool
	Position decimal.Decimal
	Value    float64

	Timestamp time.Time
}
