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

import "github.com/Oyal2/IBGO/decimal"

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
	// Decimal because IB supports fractional-share quantities.
	TotalQuantity decimal.Decimal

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

	// AlgoID is an optional client-assigned identifier for the algo order.
	AlgoID string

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

	// MinQty sets the minimum fill quantity. UnsetInt = no minimum.
	MinQty int

	// RandomizeSize when true, randomizes the order size slightly.
	RandomizeSize bool

	// RandomizePrice when true, randomizes the limit price slightly.
	RandomizePrice bool

	// --- Fields below mirror the remainder of the official Order class.
	// They are populated when IB reports orders back through the
	// openOrder/completedOrder callbacks and may be set when submitting.
	// Numeric fields use UnsetFloat/UnsetInt as their "no value" sentinel,
	// matching the official UNSET_DOUBLE/UNSET_INTEGER convention. ---

	// OpenClose is "O" (open) or "C" (close); institutional accounts only.
	OpenClose string

	// Origin: 0 = customer, 1 = firm.
	Origin int

	// DiscretionaryAmt is the discretionary offset from the limit price.
	DiscretionaryAmt float64

	// ModelCode routes the order to a specific model portfolio.
	ModelCode string

	// Rule80A order classification (e.g. "I" individual, "A" agency).
	Rule80A string

	// PercentOffset is the ELECTRONIC REL order offset.
	PercentOffset float64

	// SettlingFirm for institutional orders.
	SettlingFirm string

	// ShortSaleSlot: 0 retail, 1 clearing broker, 2 third party.
	ShortSaleSlot int

	// DesignatedLocation is used when ShortSaleSlot is 2.
	DesignatedLocation string

	// ExemptCode is the short-sale exempt code; -1 = not applicable.
	ExemptCode int

	// AuctionStrategy: 0 unset, 1 match, 2 improvement, 3 transparent.
	AuctionStrategy int

	// StartingPrice, StockRefPrice, and Delta parameterize BOX orders.
	StartingPrice float64
	StockRefPrice float64
	Delta         float64

	// StockRangeLower/Upper bound pegged-to-stock and VOL orders.
	StockRangeLower float64
	StockRangeUpper float64

	// AllOrNone requires the order to fill completely or not at all.
	AllOrNone bool

	// --- Volatility order extensions ---

	// DeltaNeutralOrderType and its companion fields describe the hedge
	// order IB submits for VOL orders with delta hedging.
	DeltaNeutralOrderType          string
	DeltaNeutralAuxPrice           float64
	DeltaNeutralConID              int
	DeltaNeutralSettlingFirm       string
	DeltaNeutralClearingAccount    string
	DeltaNeutralClearingIntent     string
	DeltaNeutralOpenClose          string
	DeltaNeutralShortSale          bool
	DeltaNeutralShortSaleSlot      int
	DeltaNeutralDesignatedLocation string

	// ContinuousUpdate recomputes the VOL order price on underlying moves.
	ContinuousUpdate bool

	// ReferencePriceType for VOL orders: 1 = NBBO average, 2 = NBB or NBO.
	ReferencePriceType int

	// --- EFP order fields ---

	BasisPoints     float64
	BasisPointsType int

	// --- Combo order fields ---

	// OrderComboLegs carries per-leg prices for BAG orders.
	OrderComboLegs []OrderComboLeg

	// SmartComboRoutingParams holds combo routing tag-values.
	SmartComboRoutingParams []TagValue

	// --- Scale order fields ---

	ScaleInitLevelSize       int
	ScaleSubsLevelSize       int
	ScalePriceIncrement      float64
	ScalePriceAdjustValue    float64
	ScalePriceAdjustInterval int
	ScaleProfitOffset        float64
	ScaleAutoReset           bool
	ScaleInitPosition        int
	ScaleInitFillQty         int
	ScaleRandomPercent       bool
	ScaleTable               string
	ActiveStartTime          string
	ActiveStopTime           string

	// --- Hedge orders ---

	// HedgeType: "D" delta, "B" beta, "F" FX, "P" pair.
	HedgeType string

	// HedgeParam is the beta/ratio value depending on HedgeType.
	HedgeParam string

	// HedgeMaxSize is the maximum size IB will hedge for this order.
	// Requires server version >= MIN_SERVER_VER_HEDGE_MAX_SIZE (223) and is
	// only sent/decoded when HedgeType is also set.
	HedgeMaxSize int

	// --- Clearing ---

	OptOutSmartRouting bool
	ClearingAccount    string
	ClearingIntent     string

	// NotHeld marks the order as not held (IBDARK routing).
	NotHeld bool

	// Solicited marks the order as solicited by the broker.
	Solicited bool

	// --- Pegged-to-benchmark fields ---

	ReferenceContractID          int
	IsPeggedChangeAmountDecrease bool
	PeggedChangeAmount           float64
	ReferenceChangeAmount        float64
	ReferenceExchangeID          string

	// --- Adjustable stop fields ---

	AdjustedOrderType      string
	TriggerPrice           float64
	LmtPriceOffset         float64
	AdjustedStopPrice      float64
	AdjustedStopLimitPrice float64
	AdjustedTrailingAmount float64
	AdjustableTrailingUnit int

	// SoftDollarTier assigns the order to a soft-dollar tier.
	SoftDollarTier SoftDollarTier

	// CashQty is the order size in cash terms (forex CFDs, crypto).
	CashQty float64

	// --- MiFID II fields ---

	Mifid2DecisionMaker   string
	Mifid2DecisionAlgo    string
	Mifid2ExecutionTrader string
	Mifid2ExecutionAlgo   string

	DontUseAutoPriceForHedge    bool
	IsOmsContainer              bool
	DiscretionaryUpToLimitPrice bool
	UsePriceMgmtAlgo            bool

	// Duration and PostToAts are exchange-specific attributes.
	Duration  int
	PostToAts int

	// --- IBKRATS / PEG BEST / PEG MID fields ---

	MinTradeQty              int
	MinCompeteSize           int
	CompeteAgainstBestOffset float64
	MidOffsetAtWhole         float64
	MidOffsetAtHalf          float64

	// --- Read-only fields populated by IB in openOrder/completedOrder ---

	AutoCancelDate       string
	FilledQuantity       decimal.Decimal
	RefFuturesConID      int
	AutoCancelParent     bool
	Shareholder          string
	ImbalanceOnly        bool
	RouteMarketableToBbo bool
	ParentPermID         int64

	// --- Institutional / regulatory tagging ---

	ExtOperator          string
	ManualOrderIndicator int
	CustomerAccount      string
	ProfessionalCustomer bool
	BondAccruedInterest  string
	IncludeOvernight     bool
	Submitter            string
}

// TagValue is a key-value pair used for algo parameters and
// smart combo routing.
type TagValue struct {
	Tag   string
	Value string
}

// OrderComboLeg carries the per-leg price of a BAG (combo) order.
type OrderComboLeg struct {
	// Price is the leg price; UnsetFloat when not set.
	Price float64
}

// SoftDollarTier identifies a soft-dollar tier as reported by IB.
type SoftDollarTier struct {
	Name        string
	Value       string
	DisplayName string
}
