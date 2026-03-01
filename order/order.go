// Package order defines the Order type used for submitting and managing
// orders through the IB API.
//
// An Order specifies the action, quantity, type, and execution constraints
// for trading a financial instrument. Use the builder functions [Market],
// [Limit], [Stop], [StopLimit], [TrailingStop], and [MarketOnClose] to
// construct orders with the most common defaults pre-filled.
//
// The Order type is pure data with no behavior to abstract. Users pass
// Order values (along with a Contract) to client.PlaceOrder.
package order

// Order specifies the parameters for a trade submitted to IB Gateway/TWS.
//
// At minimum, an Order requires Action, TotalQuantity, and OrderType.
// Most fields have sensible zero-value defaults. Use builder functions
// or modify fields directly after construction.
//
// For the full IB order field specification, see:
// https://interactivebrokers.github.io/tws-api/classIBApi_1_1Order.html
type Order struct {
	// --- Identification ---

	// OrderID is assigned by the client. If zero, the client will
	// auto-assign the next valid ID from IB.
	OrderID int

	// ClientID identifies which client connection placed the order.
	// Set automatically by the client; users normally don't set this.
	ClientID int

	// PermID is IB's permanent order identifier, assigned on fill.
	// Read-only; populated by IB in order status events.
	PermID int

	// --- Core order fields ---

	// Action is "BUY" or "SELL". Required.
	Action string

	// TotalQuantity is the number of units to trade. Required.
	TotalQuantity float64

	// OrderType specifies the order type. Required.
	// Common values: "MKT", "LMT", "STP", "STP LMT", "TRAIL",
	// "MOC", "LOC", "MIT", "LIT", "REL".
	OrderType string

	// LmtPrice is the limit price. Required for LMT and STP LMT orders.
	// Use 0 for market orders.
	LmtPrice float64

	// AuxPrice is the auxiliary price used for:
	//   - STP and STP LMT: stop trigger price
	//   - TRAIL: trailing amount (absolute)
	//   - REL: offset from NBBO
	AuxPrice float64

	// --- Time in force ---

	// Tif is the time in force. Default: "DAY".
	// Common values: "DAY", "GTC", "IOC", "FOK", "OPG", "GTD", "DTC".
	Tif string

	// GoodAfterTime activates the order at a specified time.
	// Format: "YYYYMMDD HH:MM:SS TMZ" or "".
	GoodAfterTime string

	// GoodTillDate expires the order at a specified time.
	// Required when Tif is "GTD".
	// Format: "YYYYMMDD HH:MM:SS TMZ" or "".
	GoodTillDate string

	// --- Execution ---

	// Transmit controls whether the order is transmitted immediately.
	// When false, the order is created but held at TWS/Gateway.
	// Default: true.
	Transmit bool

	// OutsideRTH allows order execution outside regular trading hours.
	// Default: false.
	OutsideRTH bool

	// Hidden makes the order invisible on the exchange order book.
	// Default: false.
	Hidden bool

	// DisplaySize sets the visible quantity for iceberg orders.
	// 0 means show full quantity.
	DisplaySize int

	// TriggerMethod specifies how the stop price is triggered.
	// 0 = default, 1 = double bid/ask, 2 = last, 3 = double last,
	// 4 = bid/ask, 7 = last or bid/ask, 8 = mid-point.
	TriggerMethod int

	// BlockOrder indicates this is a block order.
	BlockOrder bool

	// SweepToFill allows the order to sweep across multiple exchanges.
	SweepToFill bool

	// --- Trailing stop fields ---

	// TrailingPercent is the trailing amount as a percentage.
	// Used with TRAIL orders as an alternative to AuxPrice.
	TrailingPercent float64

	// TrailStopPrice is the initial stop price for trailing stop orders.
	TrailStopPrice float64

	// --- Adaptive / algo fields ---

	// AlgoStrategy is the algorithm name (e.g., "Adaptive", "VWAP").
	AlgoStrategy string

	// AlgoParams holds key-value parameters for the algo.
	AlgoParams []TagValue

	// --- Bracket / OCA ---

	// ParentID links this order to a parent order (bracket orders).
	// 0 means no parent.
	ParentID int

	// OCAGroup assigns the order to a One-Cancels-All group.
	OCAGroup string

	// OCAType specifies OCA behavior:
	//   1 = cancel remaining on fill
	//   2 = reduce remaining on fill
	//   3 = reduce remaining on fill with block
	OCAType int

	// --- Account / allocation ---

	// Account specifies the account for the order.
	// Required for Financial Advisor accounts.
	Account string

	// OrderRef is a free-form reference string visible in TWS.
	OrderRef string

	// --- Financial advisor allocation ---

	// FAGroup is the FA group name for allocation.
	FAGroup string

	// FAMethod is the allocation method: "EqualQuantity", "NetLiq",
	// "AvailableEquity", "PctChange".
	FAMethod string

	// FAPercentage is the allocation percentage.
	FAPercentage string

	// --- Volatility orders ---

	// Volatility is the option volatility for VOL orders.
	Volatility float64

	// VolatilityType: 1 = daily, 2 = annual.
	VolatilityType int

	// --- Conditions ---

	// Conditions is a list of conditions that must be met before
	// the order is submitted to the exchange.
	Conditions []OrderConditioner

	// ConditionsIgnoreRth when true, conditions are evaluated
	// outside regular trading hours.
	ConditionsIgnoreRth bool

	// ConditionsCancelOrder when true, cancels the order if
	// conditions are not met (vs. just holding it).
	ConditionsCancelOrder bool

	// --- Misc ---

	// WhatIf when true, returns order margin and commission
	// information without actually placing the order.
	WhatIf bool

	// MinQty sets the minimum fill quantity. 0 = no minimum.
	MinQty int

	// RandomizeSize when true, randomizes the order size slightly.
	RandomizeSize bool

	// RandomizePrice when true, randomizes the limit price slightly.
	RandomizePrice bool
}

// TagValue is a key-value pair used for algo parameters and
// smart combo routing.
type TagValue struct {
	Tag   string
	Value string
}
