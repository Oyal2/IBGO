// Package contract defines the Contract type used by every IB API request
// that references a tradeable instrument.
//
// A Contract identifies a specific financial instrument on the IB system.
// Some fields are required (Symbol, SecType, Currency, Exchange) while
// others narrow the match when IB's symbol is ambiguous. Use the builder
// functions [Stock], [Option], [Future], [Forex], [Index], [CFD], and
// [Bond] to construct contracts with the most common defaults pre-filled.
//
// Naming follows Go standard library conventions:
//   - Type names are plain nouns (Contract, ComboLeg, Details).
//   - No "Contract" prefix on fields; the type already provides context.
//   - Builder functions return concrete types, not interfaces.
//     Contract is pure data with no behavior to abstract.
package contract

// Contract identifies a financial instrument for IB API requests.
//
// At minimum, IB requires Symbol + SecType + Currency + Exchange to
// resolve a contract. ConID alone is sufficient if known.
//
// For a full description of each field, see:
// https://interactivebrokers.github.io/tws-api/classIBApi_1_1Contract.html
type Contract struct {
	// ConID is IB's unique contract identifier. When set, most other
	// fields are optional because IB can resolve the instrument from
	// ConID alone.
	ConID int

	// Symbol is the underlying ticker symbol. For options and futures
	// this is the underlying, not the derivative symbol.
	Symbol string

	// SecType is the security type. Common values: STK, OPT, FUT,
	// CASH, IND, CFD, BOND, COMBO. Use the typed constants in the
	// enum package for compile-time safety.
	SecType string

	// LastTradeDateOrContractMonth identifies the contract expiry.
	// Format: "YYYYMMDD" for a specific date, or "YYYYMM" for a
	// contract month. Required for derivatives (OPT, FUT, FOP).
	LastTradeDateOrContractMonth string

	// Strike is the option strike price. Required for SecType "OPT".
	Strike float64

	// Right is the option right: "C" for call, "P" for put.
	// Required for SecType "OPT".
	Right string

	// Multiplier is the contract multiplier for derivatives.
	// For example, "100" for standard US equity options.
	Multiplier string

	// Exchange is the destination exchange or routing instruction.
	// "SMART" routes to the best available exchange. Specific exchanges
	// include "NYSE", "NASDAQ", "GLOBEX", "IDEALPRO", etc.
	Exchange string

	// PrimaryExchange disambiguates when Symbol is listed on multiple
	// exchanges. For example, "NASDAQ" for AAPL. Not used with SMART
	// routing but recommended for clarity.
	PrimaryExchange string

	// Currency is the contract's trading currency. "USD", "EUR", "GBP", etc.
	Currency string

	// LocalSymbol is the exchange-native ticker. When set, it overrides
	// Symbol + LastTradeDate + Strike + Right. Useful for futures where
	// the local symbol encodes the expiry (e.g., "ESH5").
	LocalSymbol string

	// TradingClass distinguishes contracts that share the same
	// underlying but have different product classes.
	TradingClass string

	// SecIDType is a securities identifier type: "CUSIP", "SEDOL",
	// "ISIN", or "RIC". Used with SecID for lookup by identifier.
	SecIDType string

	// SecID is the securities identifier value corresponding to SecIDType.
	SecID string

	// IncludeExpired, when true, allows queries to return data for
	// expired contracts. Only relevant for historical data requests.
	IncludeExpired bool

	// ComboLegs defines the legs for a combination/spread order.
	// Only used when SecType is "COMBO".
	ComboLegs []ComboLeg

	// Description is IB's human-readable instrument description,
	// populated on contracts reported back by IB (e.g. symbol samples).
	Description string

	// IssuerID identifies the bond issuer (server >= 176).
	IssuerID string

	// ComboLegsDescrip is IB's human-readable description of the combo
	// legs, populated on orders reported back by IB.
	ComboLegsDescrip string

	// DeltaNeutralContract describes the hedge contract attached to a
	// delta-neutral combo order. Nil when not present.
	DeltaNeutralContract *DeltaNeutralContract
}

// DeltaNeutralContract is the underlying hedge component of a
// delta-neutral order.
type DeltaNeutralContract struct {
	ConID int
	Delta float64
	Price float64
}

// ComboLeg defines one leg of a combination/spread contract.
type ComboLeg struct {
	// ConID is the contract ID of the leg instrument.
	ConID int

	// Ratio is the relative number of contracts for this leg.
	Ratio int

	// Action is "BUY" or "SELL" for this leg.
	Action string

	// Exchange is the destination exchange for this leg.
	Exchange string

	// OpenClose indicates whether this leg opens or closes a position.
	// 0 = same as the parent, 1 = open, 2 = close.
	OpenClose int

	// ShortSaleSlot: 0 = default, 1 = clearing broker, 2 = third party.
	ShortSaleSlot int

	// DesignatedLocation is used when ShortSaleSlot is 2.
	DesignatedLocation string

	// ExemptCode is the short sale exempt code. -1 = not applicable.
	ExemptCode int
}
