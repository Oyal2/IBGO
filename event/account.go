package event

// Account represents a single account data update
// (e.g., NetLiquidation, BuyingPower, etc.).
type Account struct {
	Key      string
	Value    string
	Currency string
	Account  string
	Done     bool // True on accountDownloadEnd message.
}

// AccountSummary represents a single value from an account summary request.
// Unlike Account (from reqAccountUpdates which streams all ~80 keys),
// AccountSummary comes from reqAccountSummary which lets you select
// specific tags across multiple accounts.
type AccountSummary struct {
	ReqID    int
	Account  string
	Tag      string
	Value    string
	Currency string
	Done     bool // True on accountSummaryEnd message.
}
