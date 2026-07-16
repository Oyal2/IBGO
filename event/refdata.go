package event

import (
	"time"

	"github.com/Oyal2/IBGO/order"
)

// SoftDollarTiers delivers the account's pre-defined soft dollar tiers, in
// response to ReqSoftDollarTiers.
type SoftDollarTiers struct {
	ReqID int
	Tiers []order.SoftDollarTier

	Timestamp time.Time
}

// FamilyCode identifies one account family grouping, as reported by
// familyCodes.
type FamilyCode struct {
	AccountID  string
	FamilyCode string
}

// FamilyCodes delivers the account's family codes, in response to
// ReqFamilyCodes.
type FamilyCodes struct {
	Codes []FamilyCode

	Timestamp time.Time
}

// SmartComponent is one exchange entry in the SMART-routing bit map, as
// reported by smartComponents.
type SmartComponent struct {
	BitNumber      int
	Exchange       string
	ExchangeLetter string
}

// SmartComponents delivers the SMART-routing exchange bit map for a BBO
// exchange, in response to ReqSmartComponents.
type SmartComponents struct {
	ReqID      int
	Components []SmartComponent

	Timestamp time.Time
}

// PriceIncrement is one price band's tick increment, as reported by
// marketRule.
type PriceIncrement struct {
	LowEdge   float64
	Increment float64
}

// MarketRule delivers the price increment schedule for a market rule ID
// (as seen on ContractDetails' MarketRuleIds), in response to
// ReqMarketRule.
type MarketRule struct {
	RuleID     int
	Increments []PriceIncrement

	Timestamp time.Time
}
