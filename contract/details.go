package contract

// Details holds the full contract specification returned by IB in
// response to a contract details request. It contains everything in
// the base Contract plus extensive metadata about trading rules,
// hours, and identifiers.
//
// Users typically receive Details through the client's contract
// details response channel, not by constructing it directly.
type Details struct {
	// Contract is the base contract that was matched.
	Contract Contract

	// MarketName is the market name for the instrument.
	MarketName string

	// MinTick is the minimum price increment.
	MinTick float64

	// OrderTypes is a comma-separated list of supported order types.
	OrderTypes string

	// ValidExchanges is a comma-separated list of valid exchanges.
	ValidExchanges string

	// PriceMagnifier adjusts the displayed price vs. the traded price.
	PriceMagnifier int

	// UnderConID is the contract ID of the underlying instrument.
	UnderConID int

	// LongName is the full human-readable name of the instrument.
	LongName string

	// ContractMonth is the contract month in YYYYMM format.
	ContractMonth string

	// Industry is the industry classification.
	Industry string

	// Category is the category classification.
	Category string

	// Subcategory is the subcategory classification.
	Subcategory string

	// TimeZoneID is the time zone for trading hours (e.g., "US/Eastern").
	TimeZoneID string

	// TradingHours describes the regular trading hours in a semicolon-
	// delimited format. Example:
	// "20250115:0930-20250115:1600;20250116:0930-20250116:1600"
	TradingHours string

	// LiquidHours describes the liquid (high volume) trading hours
	// in the same format as TradingHours.
	LiquidHours string

	// EVRule is the EV multiplier rule.
	EVRule string

	// EVMultiplier is the EV multiplier value.
	EVMultiplier float64

	// AggGroup is the aggregated group for display purposes.
	AggGroup int

	// UnderSymbol is the symbol of the underlying contract.
	UnderSymbol string

	// UnderSecType is the security type of the underlying contract.
	UnderSecType string

	// MarketRuleIDs is a comma-separated list of market rule IDs.
	MarketRuleIDs string

	// RealExpirationDate is the actual expiration date for derivatives.
	RealExpirationDate string

	// LastTradeTime is the last trade time for the contract.
	LastTradeTime string

	// StockType categorizes stocks: "ETF", "REIT", "COMMON", etc.
	StockType string

	// MinSize is the minimum order size.
	MinSize float64

	// SizeIncrement is the order size increment.
	SizeIncrement float64

	// SuggestedSizeIncrement is the suggested order size increment.
	SuggestedSizeIncrement float64

	// CUSIP is the CUSIP identifier (bonds).
	CUSIP string

	// Ratings is the bond rating.
	Ratings string

	// DescAppend is appended to the description for bonds.
	DescAppend string

	// BondType is the type of bond.
	BondType string

	// CouponType is the coupon type for bonds.
	CouponType string

	// Callable indicates if the bond is callable.
	Callable bool

	// Putable indicates if the bond is putable.
	Putable bool

	// Coupon is the coupon rate for bonds.
	Coupon float64

	// Convertible indicates if the bond is convertible.
	Convertible bool

	// Maturity is the bond maturity date.
	Maturity string

	// IssueDate is the bond issue date.
	IssueDate string

	// NextOptionDate is the next option date for convertible bonds.
	NextOptionDate string

	// NextOptionType is the next option type for convertible bonds.
	NextOptionType string

	// NextOptionPartial indicates partial exercise for convertible bonds.
	NextOptionPartial bool

	// Notes is free-form text from IB about the contract.
	Notes string
}
