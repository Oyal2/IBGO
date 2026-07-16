// Package twsconfig defines the types used by Client.ReqConfig and
// Client.UpdateConfig to read and write TWS/Gateway's own application
// settings remotely (server version >= 219/221 respectively). This is a
// TWS administration feature, distinct from client.Config (IBGO's own
// connection parameters).
//
// Unlike every other protobuf-gated message in IBGO, ReqConfig/UpdateConfig
// have no legacy (non-protobuf) wire encoding at all in the official
// client — they were introduced after protobuf support existed.
//
// Bool fields follow this codebase's established convention: the Go zero
// value (false) means "omit this field from the request" rather than
// "explicitly set to false". This matches how every other boolean field is
// encoded throughout IBGO (see order.Order), but means UpdateConfig cannot
// explicitly turn OFF a setting whose IBGO-side zero value is its "off"
// state — the field is simply never sent, leaving TWS's current value
// unchanged.
package twsconfig

// LockAndExit configures TWS's auto-logoff behavior.
type LockAndExit struct {
	AutoLogoffTime   string
	AutoLogoffPeriod string
	AutoLogoffType   string
}

// Message describes one of TWS's suppressible warning/confirmation dialogs.
type Message struct {
	ID            int
	Title         string
	Message       string
	DefaultAction string
	Enabled       bool
}

// ApiPrecautions maps the "bypass" checkboxes under API precautions.
type ApiPrecautions struct {
	BypassOrderPrecautions            bool
	BypassBondWarning                 bool
	BypassNegativeYieldConfirmation   bool
	BypassCalledBondWarning           bool
	BypassSameActionPairTradeWarning  bool
	BypassFlaggedAccountsWarning      bool
	BypassPriceBasedVolatilityWarning bool
	BypassRedirectOrderWarning        bool
	BypassNoOverfillProtection        bool
	BypassRouteMarketableToBBO        bool
}

// ApiSettings maps the general API settings page.
type ApiSettings struct {
	ReadOnlyApi                             bool
	TotalQuantityForMutualFunds             bool
	DownloadOpenOrdersOnConnection          bool
	IncludeVirtualFxPositions               bool
	PrepareDailyPnL                         bool
	SendStatusUpdatesForVolatilityOrders    bool
	EncodeApiMessages                       string
	SocketPort                              int
	UseNegativeAutoRange                    bool
	CreateApiMessageLogFile                 bool
	IncludeMarketDataInLogFile              bool
	ExposeTradingScheduleToApi              bool
	SplitInsuredDepositFromCashBalance      bool
	SendZeroPositionsForTodayOnly           bool
	LetApiAccountRequestsSwitchSubscription bool
	UseAccountGroupsWithAllocationMethods   bool
	LoggingLevel                            string
	MasterClientID                          int
	BulkDataTimeout                         int
	ComponentExchSeparator                  string
	ShowForexDataIn1_10Pips                 bool
	AllowForexTradingIn1_10Pips             bool
	RoundAccountValuesToNearestWholeNumber  bool
	SendMarketDataInLotsForUsStocks         bool
	ShowAdvancedOrderRejectInUI             bool
	RejectMessagesAboveMaxRate              bool
	MaintainConnectionOnIncorrectFields     bool
	CompatibilityModeNasdaqStocks           bool
	SendInstrumentTimezone                  string
	SendForexDataInCompatibilityMode        bool
	MaintainAndResubmitOrdersOnReconnect    bool
	HistoricalDataMaxSize                   int
	AutoReportNettingEventContractTrades    bool
	OptionExerciseRequestType               string
	AllowLocalhostOnly                      bool
	TrustedIPs                              []string
}

// Api groups the two API configuration sub-pages.
type Api struct {
	Precautions ApiPrecautions
	Settings    ApiSettings
}

// SmartRouting configures order smart-routing behavior.
type SmartRouting struct {
	SeekPriceImprovement  bool
	PreOpenReroute        bool
	DoNotRouteToDarkPools bool
	DefaultAlgorithm      string
}

// Orders groups order-related configuration.
type Orders struct {
	SmartRouting SmartRouting
}

// Settings is the full TWS configuration payload, shared by ReqConfig's
// response and UpdateConfig's request (the sub-message you're not
// updating should be left as its zero value / nil).
type Settings struct {
	LockAndExit *LockAndExit
	Messages    []Message
	Api         *Api
	Orders      *Orders
}

// Warning describes a warning TWS raised in response to an UpdateConfig
// request; AcceptedWarnings (by MessageID) can be passed back on a retry
// to proceed despite it.
type Warning struct {
	MessageID int
	Title     string
	Message   string
}

// UpdateResult is the response to an UpdateConfig request.
type UpdateResult struct {
	Status        string
	Message       string
	ChangedFields []string
	Errors        []string
	Warnings      []Warning
}
