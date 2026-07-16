package order

import (
	"math"

	"github.com/Oyal2/IBGO/decimal"
)

// IB "no value" sentinels, matching the official UNSET_DOUBLE and
// UNSET_INTEGER constants. Optional numeric fields on Order and
// OrderState carry these values when IB did not report them.
const (
	UnsetFloat = math.MaxFloat64
	UnsetInt   = math.MaxInt32
)

// OrderState describes the current state of an order as reported by IB in
// openOrder and completedOrder callbacks, including margin impact and
// commission estimates for what-if orders. It mirrors the official
// OrderState class.
type OrderState struct {
	// Status is the raw IB order status string (see ParseState).
	Status string

	// Margin requirements before this order, as reported for what-if
	// orders. Values are formatted strings from IB.
	InitMarginBefore     string
	MaintMarginBefore    string
	EquityWithLoanBefore string

	// Margin change this order would cause.
	InitMarginChange     string
	MaintMarginChange    string
	EquityWithLoanChange string

	// Margin requirements after this order.
	InitMarginAfter     string
	MaintMarginAfter    string
	EquityWithLoanAfter string

	// Commission and fee estimates; UnsetFloat when not reported.
	CommissionAndFees         float64
	MinCommissionAndFees      float64
	MaxCommissionAndFees      float64
	CommissionAndFeesCurrency string

	// Full order-preview margin fields (server >= 195).
	MarginCurrency                 string
	InitMarginBeforeOutsideRTH     float64
	MaintMarginBeforeOutsideRTH    float64
	EquityWithLoanBeforeOutsideRTH float64
	InitMarginChangeOutsideRTH     float64
	MaintMarginChangeOutsideRTH    float64
	EquityWithLoanChangeOutsideRTH float64
	InitMarginAfterOutsideRTH      float64
	MaintMarginAfterOutsideRTH     float64
	EquityWithLoanAfterOutsideRTH  float64
	SuggestedSize                  decimal.Decimal
	RejectReason                   string

	// OrderAllocations reports FA per-account allocations (server >= 195).
	OrderAllocations []OrderAllocation

	// WarningText carries any IB warning attached to the order.
	WarningText string

	// CompletedTime and CompletedStatus are set on completedOrder events.
	CompletedTime   string
	CompletedStatus string
}

// OrderAllocation reports one account's share of an FA order.
type OrderAllocation struct {
	Account         string
	Position        decimal.Decimal
	PositionDesired decimal.Decimal
	PositionAfter   decimal.Decimal
	DesiredAllocQty decimal.Decimal
	AllowedAllocQty decimal.Decimal
	IsMonetary      bool
}
