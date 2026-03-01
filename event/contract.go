package event

// ContractDetails represents a contract details response
// from IB Gateway/TWS in response to a ReqContractDetails request.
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
	Done           bool // True on contractDetailsEnd message.
}
