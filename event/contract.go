package event

import (
	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/order"
)

// ContractDetails represents a contract details response
// from IB Gateway/TWS in response to a ReqContractDetails request.
//
// Field coverage: the legacy (non-protobuf) decode path
// (dispatch.go handleContractData/handleBondContractData) reads many wire
// fields but historically discarded most of them, populating only the
// subset below the "protobuf-tier-205 additions" marker were absent for.
// The fields below that marker were added for protobuf tier 205
// (MIN_SERVER_VER_PROTOBUF_CONTRACT_DATA) and mirror the official
// ibapi.contract.ContractDetails class field-for-field; they are
// populated by the protobuf decode path (dispatch_proto_contractdata.go).
// Some of them (minAlgoSize, lastPricePrecision, lastSizePrecision,
// eventContract1/eventContractDescription1/eventContractDescription2) have
// no legacy wire representation at all and are protobuf-only regardless of
// server version. Others (the fund fields, ineligibilityReasonList,
// minSize/sizeIncrement/suggestedSizeIncrement, ...) ARE present on the
// legacy wire at a high enough server version, but the legacy decoder in
// this codebase currently reads-and-discards them — see the comment above
// handleContractData for the known gap; fixing that decoder is out of
// scope for this tier.
type ContractDetails struct {
	ReqID          int
	Symbol         string
	SecType        string
	Exchange       string
	Currency       string
	LocalSymbol    string
	TradingClass   string
	ConID          int
	MinTick        float64
	MarketName     string
	LongName       string
	OrderTypes     string
	ValidExchanges string
	TimeZoneID     string
	TradingHours   string
	LiquidHours    string

	// LastTradeDate is populated only for server >= 182 (LAST_TRADE_DATE).
	// This is the Contract-level lastTradeDate field, distinct from
	// LastTradeDateOrContractMonth/LastTradeTime below (which derive from
	// splitting the contract's lastTradeDateOrContractMonth).
	LastTradeDate string

	Done bool // True on contractDetailsEnd message.

	// --- protobuf-tier-205 additions -----------------------------------

	// Right, Strike, Multiplier, PrimaryExchange are additional base
	// contract identity fields carried on the protobuf ContractData
	// message's Contract sub-message.
	Right           string
	Strike          float64
	Multiplier      string
	PrimaryExchange string

	// LastTradeDateOrContractMonth is the contract's expiration date or
	// contract month (e.g. "20250620" or "202506"), after
	// decoder_utils.setLastTradeDate splits off any trailing time/timezone
	// segment into LastTradeTime (and, for bonds, TimeZoneID).
	LastTradeDateOrContractMonth string

	// LastTradeTime is the trade time split from the raw
	// lastTradeDateOrContractMonth value, when present.
	LastTradeTime string

	PriceMagnifier int
	UnderConID     int
	ContractMonth  string
	Industry       string
	Category       string
	Subcategory    string

	EVRule       string
	EVMultiplier float64

	AggGroup int

	UnderSymbol  string
	UnderSecType string

	MarketRuleIDs      string
	RealExpirationDate string
	StockType          string

	// MinSize, SizeIncrement, SuggestedSizeIncrement describe order-size
	// trading rules (server >= SIZE_RULES on the legacy wire).
	MinSize                decimal.Decimal
	SizeIncrement          decimal.Decimal
	SuggestedSizeIncrement decimal.Decimal

	// MinAlgoSize, LastPricePrecision, LastSizePrecision are
	// protobuf-only fields with no legacy wire representation.
	MinAlgoSize        decimal.Decimal
	LastPricePrecision decimal.Decimal
	LastSizePrecision  decimal.Decimal

	// SecIDList carries the contract's security identifier tag/value
	// pairs (e.g. ISIN, CUSIP).
	SecIDList []order.TagValue

	// Bond-specific fields (from BondContractData / bondContractDetails).
	CUSIP      string
	Ratings    string
	DescAppend string
	BondType   string
	CouponType string
	Coupon     float64

	Convertible bool
	Callable    bool
	Putable     bool

	// Maturity is the bond maturity date, split from the raw
	// lastTradeDateOrContractMonth value when isBond is true (mirrors
	// LastTradeDateOrContractMonth's role for non-bond contracts).
	Maturity  string
	IssueDate string

	NextOptionDate    string
	NextOptionType    string
	NextOptionPartial bool

	// Notes is free-form text from IB about the contract (bond notes).
	Notes string

	// Fund-specific fields (secType == "FUND", server >= FUND_DATA_FIELDS
	// on the legacy wire).
	FundName                        string
	FundFamily                      string
	FundType                        string
	FundFrontLoad                   string
	FundBackLoad                    string
	FundBackLoadTimeInterval        string
	FundManagementFee               string
	FundClosed                      bool
	FundClosedForNewInvestors       bool
	FundClosedForNewMoney           bool
	FundNotifyAmount                string
	FundMinimumInitialPurchase      string
	FundSubsequentMinimumPurchase   string
	FundBlueSkyStates               string
	FundBlueSkyTerritories          string
	FundDistributionPolicyIndicator string
	FundAssetType                   string

	// IneligibilityReasonList lists the reasons, if any, the contract is
	// ineligible for trading (server >= INELIGIBILITY_REASONS on the
	// legacy wire).
	IneligibilityReasonList []IneligibilityReason

	// EventContract1/EventContractDescription1/EventContractDescription2
	// describe an associated event contract. Protobuf-only; no legacy
	// wire representation.
	EventContract1            string
	EventContractDescription1 string
	EventContractDescription2 string
}

// IneligibilityReason is one entry of ContractDetails.IneligibilityReasonList
// (decoder_utils.decodeIneligibilityReasonList / ibapi IneligibilityReason).
type IneligibilityReason struct {
	ID          string
	Description string
}
