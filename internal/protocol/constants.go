// Package protocol handles encoding and decoding of the TWS wire format.
// This package is pure computation — no I/O, no state, fully unit-testable.
package protocol

// Supported client version range for the v100+ handshake.
const (
	MinClientVer = 100
	MaxClientVer = 223 // TWS API v10.45.1 (MIN_SERVER_VER_HEDGE_MAX_SIZE)
)

// Server-version feature gates. Values match the official API's
// MIN_SERVER_VER_* constants (source/pythonclient/ibapi/server_versions.py).
// Gates at or below MinClientVer (100) are always satisfied and are not
// listed; encoders emit those fields unconditionally.
const (
	MinServerVerFractionalPositions            = 101
	MinServerVerPeggedToBenchmark              = 102
	MinServerVerModelsSupport                  = 103
	MinServerVerExtOperator                    = 105
	MinServerVerSoftDollarTier                 = 106
	MinServerVerReqFamilyCodes                 = 107
	MinServerVerMdSizeMultiplier               = 110
	MinServerVerCashQty                        = 111
	MinServerVerReqMktDepthExchanges           = 112
	MinServerVerReqSmartComponents             = 114
	MinServerVerAggGroup                       = 121
	MinServerVerServiceDataType                = 120
	MinServerVerUnderlyingInfo                 = 122
	MinServerVerMarketRules                    = 126
	MinServerVerNewsQueryOrigins               = 128
	MinServerVerUnrealizedPnL                  = 129
	MinServerVerHistoricalTicks                = 130
	MinServerVerRealExpirationDate             = 134
	MinServerVerRealizedPnL                    = 135
	MinServerVerTickByTick                     = 137
	MinServerVerTickByTickIgnoreSize           = 140
	MinServerVerDecisionMaker                  = 138
	MinServerVerMifidExecution                 = 139
	MinServerVerAutoPriceForHedge              = 141
	MinServerVerWhatIfExtFields                = 142
	MinServerVerScannerGenericOpts             = 143
	MinServerVerOrderContainer                 = 145
	MinServerVerSmartDepth                     = 146
	MinServerVerDPegOrders                     = 148
	MinServerVerMktDepthPrimExchange           = 149
	MinServerVerPriceMgmtAlgo                  = 151
	MinServerVerStockType                      = 152
	MinServerVerPriceBasedVolatility           = 156
	MinServerVerReplaceFAEnd                   = 157
	MinServerVerDuration                       = 158
	MinServerVerPostToAts                      = 160
	MinServerVerAutoCancelParent               = 162
	MinServerVerFractionalSizeSupport          = 163
	MinServerVerSizeRules                      = 164
	MinServerVerAdvancedOrderReject            = 166
	MinServerVerManualOrderTime                = 169
	MinServerVerPegBestPegMidOffsets           = 170
	MinServerVerWshEventDataFilters            = 171
	MinServerVerWshEventDataFiltersDate        = 173
	MinServerVerBondIssuerID                   = 176
	MinServerVerFAProfileDesupport             = 177
	MinServerVerPendingPriceRevision           = 178
	MinServerVerFundDataFields                 = 179
	MinServerVerManualOrderTimeExerciseOptions = 180
	MinServerVerLastTradeDate                  = 182
	MinServerVerCustomerAccount                = 183
	MinServerVerProfessionalCustomer           = 184
	MinServerVerBondAccruedInterest            = 185
	MinServerVerIneligibilityReasons           = 186
	MinServerVerRfqFields                      = 187
	MinServerVerBondTradingHours               = 188
	MinServerVerIncludeOvernight               = 189
	MinServerVerUndoRfqFields                  = 190
	// MinServerVerPermIDAsLong (191) is a no-op for IBGO: the wire format
	// (a NUL-delimited ASCII decimal string) never depended on the source
	// client's declared field width, and Go's int is already 64-bit on all
	// supported build targets. No gate is needed.
	MinServerVerCmeTaggingFields             = 192
	MinServerVerCmeTaggingInOpenOrd          = 193
	MinServerVerErrorTime                    = 194
	MinServerVerFullOrderPreview             = 195
	MinServerVerHistoricalDataEnd            = 196
	MinServerVerCurrentTimeInMillis          = 197
	MinServerVerSubmitter                    = 198
	MinServerVerImbalanceOnly                = 199
	MinServerVerParametrizedDaysOfExecutions = 200
)

// Wire literals for IB's "unset" sentinels. The official clients emit
// some unset numeric fields verbatim (str(UNSET_DOUBLE)/str(UNSET_INTEGER))
// rather than as empty fields; these match Python's formatting exactly.
const (
	UnsetDoubleStr = "1.7976931348623157e+308"
	UnsetIntStr    = "2147483647"
)

// Outgoing message type IDs (client → TWS/Gateway).
const (
	MsgReqMktData                 = 1
	MsgCancelMktData              = 2
	MsgPlaceOrder                 = 3
	MsgCancelOrder                = 4
	MsgReqOpenOrders              = 5
	MsgReqAccountData             = 6
	MsgReqExecutions              = 7
	MsgReqIDs                     = 8
	MsgReqContractData            = 9
	MsgReqMktDepth                = 10
	MsgCancelMktDepth             = 11
	MsgReqNewsBulletins           = 12
	MsgCancelNewsBulletins        = 13
	MsgSetServerLogLevel          = 14
	MsgReqAutoOpenOrders          = 15
	MsgReqAllOpenOrders           = 16
	MsgReqManagedAccts            = 17
	MsgReqFA                      = 18
	MsgReplaceFA                  = 19
	MsgReqHistoricalData          = 20
	MsgExerciseOptions            = 21
	MsgReqScannerSub              = 22
	MsgCancelScannerSub           = 23
	MsgReqScannerParams           = 24
	MsgCancelHistoricalData       = 25
	MsgReqCurrentTime             = 49
	MsgReqRealTimeBars            = 50
	MsgCancelRealTimeBars         = 51
	MsgReqFundamentalData         = 52
	MsgCancelFundamentalData      = 53
	MsgReqCalcImpliedVolat        = 54
	MsgReqCalcOptionPrice         = 55
	MsgCancelCalcImpliedVolat     = 56
	MsgCancelCalcOptionPrice      = 57
	MsgReqGlobalCancel            = 58
	MsgReqMarketDataType          = 59
	MsgReqPositions               = 61
	MsgReqAccountSummary          = 62
	MsgCancelAccountSummary       = 63
	MsgCancelPositions            = 64
	MsgVerifyRequest              = 65
	MsgVerifyMessage              = 66
	MsgQueryDisplayGroups         = 67
	MsgSubscribeToGroupEvents     = 68
	MsgUpdateDisplayGroup         = 69
	MsgUnsubscribeFromGroupEvents = 70
	MsgStartAPI                   = 71
	MsgVerifyAndAuthRequest       = 72
	MsgVerifyAndAuthMessage       = 73
	MsgReqPositionsMulti          = 74
	MsgCancelPositionsMulti       = 75
	MsgReqAccountUpdatesMulti     = 76
	MsgCancelAccountUpdatesMulti  = 77
	MsgReqSecDefOptParams         = 78
	MsgReqSoftDollarTiers         = 79
	MsgReqFamilyCodes             = 80
	MsgReqMatchingSymbols         = 81
	MsgReqMktDepthExchanges       = 82
	MsgReqSmartComponents         = 83
	MsgReqNewsArticle             = 84
	MsgReqNewsProviders           = 85
	MsgReqHistoricalNews          = 86
	MsgReqHeadTimestamp           = 87
	MsgReqHistogramData           = 88
	MsgCancelHistogramData        = 89
	MsgCancelHeadTimestamp        = 90
	MsgReqMarketRule              = 91
	MsgReqPnL                     = 92
	MsgCancelPnL                  = 93
	MsgReqPnLSingle               = 94
	MsgCancelPnLSingle            = 95
	MsgReqHistoricalTicks         = 96
	MsgReqTickByTickData          = 97
	MsgCancelTickByTickData       = 98
	MsgReqCompletedOrders         = 99
	MsgReqWshMetaData             = 100
	MsgCancelWshMetaData          = 101
	MsgReqWshEventData            = 102
	MsgCancelWshEventData         = 103
	MsgReqUserInfo                = 104
	MsgReqCurrentTimeInMillis     = 105
	MsgReqConfig                  = 108
	MsgUpdateConfig               = 109
)

// Incoming message type IDs (TWS/Gateway → client).
const (
	InTickPrice               = 1
	InTickSize                = 2
	InOrderStatus             = 3
	InErrMsg                  = 4
	InOpenOrder               = 5
	InAcctValue               = 6
	InPortfolioValue          = 7
	InAcctUpdateTime          = 8
	InNextValidID             = 9
	InContractData            = 10
	InExecutionData           = 11
	InMarketDepth             = 12
	InMarketDepthL2           = 13
	InNewsBulletins           = 14
	InManagedAccts            = 15
	InReceiveFA               = 16
	InHistoricalData          = 17
	InBondContractData        = 18
	InScannerParameters       = 19
	InScannerData             = 20
	InTickOptionComputation   = 21
	InTickGeneric             = 45
	InTickString              = 46
	InTickEFP                 = 47
	InCurrentTime             = 49
	InRealTimeBars            = 50
	InFundamentalData         = 51
	InContractDataEnd         = 52
	InOpenOrderEnd            = 53
	InAcctDownloadEnd         = 54
	InExecDetailsEnd          = 55
	InDeltaNeutralValidation  = 56
	InTickSnapshotEnd         = 57
	InMarketDataType          = 58
	InCommissionReport        = 59
	InPositionData            = 61
	InPositionEnd             = 62
	InAccountSummary          = 63
	InAccountSummaryEnd       = 64
	InVerifyMessageAPI        = 65
	InVerifyCompleted         = 66
	InDisplayGroupList        = 67
	InDisplayGroupUpdated     = 68
	InVerifyAndAuthMessageAPI = 69
	InVerifyAndAuthCompleted  = 70
	InPositionMulti           = 71
	InPositionMultiEnd        = 72
	InAccountUpdateMulti      = 73
	InAccountUpdateMultiEnd   = 74
	InSecurityDefOptParams    = 75
	InSecurityDefOptParamsEnd = 76
	InSoftDollarTiers         = 77
	InFamilyCodes             = 78
	InMatchingSymbol          = 79
	InMktDepthExchanges       = 80
	InTickReqParams           = 81
	InSmartComponents         = 82
	InNewsArticle             = 83
	InTickNews                = 84
	InNewsProviders           = 85
	InHistoricalNews          = 86
	InHistoricalNewsEnd       = 87
	InHeadTimestamp           = 88
	InHistogramData           = 89
	InHistoricalDataUpdate    = 90
	InRerouteMktDataReq       = 91
	InRerouteMktDepthReq      = 92
	InMarketRule              = 93
	InPnL                     = 94
	InPnLSingle               = 95
	InHistoricalTicks         = 96
	InHistoricalTicksBidAsk   = 97
	InHistoricalTicksLast     = 98
	InTickByTick              = 99
	InOrderBound              = 100
	InCompletedOrder          = 101
	InCompletedOrdersEnd      = 102
	InReplaceFAEnd            = 103
	InWshMetaData             = 104
	InWshEventData            = 105
	InHistoricalSchedule      = 106
	InUserInfo                = 107
	InHistoricalDataEnd       = 108
	InCurrentTimeInMillis     = 109
	InConfigResponse          = 110
	InUpdateConfigResponse    = 111
)

// NUL is the field delimiter in the TWS wire protocol.
const NUL = byte(0)
