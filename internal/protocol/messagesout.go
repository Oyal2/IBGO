package protocol

// This file contains builder functions for outgoing (client → TWS/Gateway)
// messages. Each function takes typed parameters, encodes them in the
// correct field order for the wire protocol, and returns a framed message
// ready to send through the transport layer.
//
// Field order for each message matches the official IB Python client:
// https://github.com/InteractiveBrokers/tws-api/blob/master/source/pythonclient/ibapi/client.py

// EncodeReqMarketData builds a reqMktData message.
//
// Wire format:
//
//	[msgType=1] [version=11] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[genericTickList] [snapshot] [regulatorySnapshot] [mktDataOptions]
func EncodeReqMarketData(reqID int, conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange, currency,
	localSymbol, tradingClass, genericTickList string,
	snapshot, regulatorySnapshot bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqMktData)
	e.Int(11) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.Float(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Int(0)     // comboLegsCount
	e.String("") // deltaNeutralContract (empty = none)
	e.String(genericTickList)
	e.Bool(snapshot)
	e.Bool(regulatorySnapshot)
	e.String("") // mktDataOptions
	return e.Frame()
}

// EncodeCancelMarketData builds a cancelMktData message.
//
// Wire format: [msgType=2] [version=2] [reqID]
func EncodeCancelMarketData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelMktData)
	e.Int(2) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodePlaceOrder builds a placeOrder message for a basic order.
//
// This is a simplified version covering the most common fields.
// Full order encoding (~80 fields) will be added in phase 2.
//
// Wire format:
//
//	[msgType=3] [orderID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[secIdType] [secId] [action] [totalQuantity] [orderType]
//	[lmtPrice] [auxPrice] [tif] [ocaGroup] ...
func EncodePlaceOrder(serverVersion int, orderID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	action string, totalQuantity float64, orderType string,
	lmtPrice, auxPrice float64, tif string,
	transmit bool) []byte {

	e := NewEncoder()
	e.Int(MsgPlaceOrder)
	e.Int(orderID)

	// Contract fields.
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.Float(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.String("") // secIdType
	e.String("") // secId

	// Order fields.
	e.String(action)
	e.Float(totalQuantity)
	e.String(orderType)
	e.OptFloat(lmtPrice)
	e.OptFloat(auxPrice)
	e.String(tif)
	e.String("") // ocaGroup
	e.String("") // account
	e.String("") // openClose
	e.Int(0)     // origin (customer)
	e.String("") // orderRef
	e.Bool(transmit)
	e.Int(0)      // parentId
	e.Bool(false) // blockOrder
	e.Bool(false) // sweepToFill
	e.Int(0)      // displaySize
	e.Int(0)      // triggerMethod
	e.Bool(false) // outsideRth
	e.Bool(false) // hidden

	// Combo legs (none for simple orders).
	e.Int(0) // comboLegsCount
	e.Int(0) // orderComboLegsCount
	e.Int(0) // smartComboRoutingParamsCount

	e.String("") // shareholder group
	e.String("") // discretionaryAmt
	e.Int(0)     // goodAfterTime
	e.String("") // goodTillDate
	e.String("") // faGroup
	e.String("") // faMethod
	e.String("") // faPercentage
	e.String("") // faProfile (deprecated)

	e.String("") // modelCode
	e.Int(0)     // shortSaleSlot
	e.String("") // designatedLocation
	e.Int(-1)    // exemptCode

	e.Int(0)      // ocaType
	e.String("")  // rule80A
	e.String("")  // settlingFirm
	e.Bool(false) // allOrNone
	e.Int(0)      // minQty (use 0 = none)
	e.OptFloat(0) // percentOffset
	e.Bool(false) // eTradeOnly (deprecated)
	e.Bool(false) // firmQuoteOnly (deprecated)
	e.OptFloat(0) // nbboPriceCap (deprecated)
	e.Int(0)      // auctionStrategy
	e.OptFloat(0) // startingPrice
	e.OptFloat(0) // stockRefPrice
	e.OptFloat(0) // delta
	e.OptFloat(0) // stockRangeLower
	e.OptFloat(0) // stockRangeUpper
	e.Bool(false) // overridePercentageConstraints
	e.OptFloat(0) // volatility
	e.Int(0)      // volatilityType
	e.String("")  // deltaNeutralOrderType
	e.OptFloat(0) // deltaNeutralAuxPrice

	e.Int(0)      // continuousUpdate
	e.Int(0)      // referencePriceType
	e.OptFloat(0) // trailStopPrice
	e.OptFloat(0) // trailingPercent

	e.Int(0)      // scaleInitLevelSize
	e.Int(0)      // scaleSubsLevelSize
	e.OptFloat(0) // scalePriceIncrement

	e.Int(0)     // scaleTable
	e.String("") // activeStartTime
	e.String("") // activeStopTime

	e.Int(0)      // hedgeType
	e.Bool(false) // optOutSmartRouting
	e.String("")  // clearingAccount
	e.String("")  // clearingIntent
	e.Bool(false) // notHeld

	e.Bool(false) // deltaNeutralContract present
	e.String("")  // algoStrategy
	e.String("")  // algoId

	e.Bool(false) // whatIf
	e.String("")  // miscOptions
	e.String("")  // solicited
	e.Bool(false) // randomizeSize
	e.Bool(false) // randomizePrice

	e.Int(0)      // peggedChangeAmountDecrease (conditions count)
	e.Bool(false) // conditionsIgnoreRth
	e.Bool(false) // conditionsCancelOrder
	e.String("")  // adjustedOrderType
	e.OptFloat(0) // triggerPrice
	e.OptFloat(0) // lmtPriceOffset
	e.OptFloat(0) // adjustedStopPrice
	e.OptFloat(0) // adjustedStopLimitPrice
	e.OptFloat(0) // adjustedTrailingAmount
	e.Int(0)      // adjustableTrailingUnit
	e.String("")  // softDollarTierName
	e.String("")  // softDollarTierVal

	e.OptFloat(0) // cashQty
	e.String("")  // mifid2DecisionMaker
	e.String("")  // mifid2DecisionAlgo
	e.String("")  // mifid2ExecutionTrader
	e.String("")  // mifid2ExecutionAlgo
	e.Bool(false) // dontUseAutoPriceForHedge
	e.Bool(false) // isOmsContainer
	e.Bool(false) // discretionaryUpToLimitPrice
	e.String("")  // autoCancelDate
	e.OptFloat(0) // filledQuantity
	e.Int(0)      // refFuturesConId
	e.Bool(false) // autoCancelParent
	e.String("")  // shareholder
	e.Bool(false) // imbalanceOnly
	e.Bool(false) // routeMarketableToBbo
	e.Int(0)      // parentPermId

	e.String("")  // advancedErrorOverride
	e.String("")  // manualOrderTime
	e.Int(0)      // minTradeQty
	e.Int(0)      // minCompeteSize
	e.OptFloat(0) // competeAgainstBestOffset
	e.OptFloat(0) // midOffsetAtWhole
	e.OptFloat(0) // midOffsetAtHalf

	return e.Frame()
}

// EncodeCancelOrder builds a cancelOrder message.
//
// Wire format: [msgType=4] [version=1] [orderID] [manualOrderCancelTime]
func EncodeCancelOrder(serverVersion int, orderID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelOrder)
	e.Int(1) // version
	e.Int(orderID)
	e.String("") // manualOrderCancelTime
	return e.Frame()
}

// EncodeReqHistoricalData builds a reqHistoricalData message.
//
// Wire format:
//
//	[msgType=20] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[includeExpired] [endDateTime] [barSizeSetting] [durationStr]
//	[useRTH] [whatToShow] [formatDate] [keepUpToDate] [chartOptions]
func EncodeReqHistoricalData(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	includeExpired bool,
	endDateTime, barSizeSetting, durationStr string,
	useRTH bool, whatToShow string,
	formatDate int, keepUpToDate bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqHistoricalData)
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.Float(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Bool(includeExpired)
	e.String(endDateTime)
	e.String(barSizeSetting)
	e.String(durationStr)
	e.Bool(useRTH)
	e.String(whatToShow)
	e.Int(formatDate)
	e.Bool(keepUpToDate)
	e.String("") // chartOptions
	return e.Frame()
}

// EncodeCancelHistoricalData builds a cancelHistoricalData message.
//
// Wire format: [msgType=25] [version=1] [reqID]
func EncodeCancelHistoricalData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelHistoricalData)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqContractDetails builds a reqContractData message.
//
// Wire format:
//
//	[msgType=9] [version=8] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[includeExpired] [secIdType] [secId] [issuerId]
func EncodeReqContractDetails(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	includeExpired bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqContractData)
	e.Int(8) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.Float(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Bool(includeExpired)
	e.String("") // secIdType
	e.String("") // secId
	e.String("") // issuerId
	return e.Frame()
}

// EncodeReqPositions builds a reqPositions message.
//
// Wire format: [msgType=61] [version=1]
func EncodeReqPositions() []byte {
	e := NewEncoder()
	e.Int(MsgReqPositions)
	e.Int(1) // version
	return e.Frame()
}

// EncodeCancelPositions builds a cancelPositions message.
//
// Wire format: [msgType=64] [version=1]
func EncodeCancelPositions() []byte {
	e := NewEncoder()
	e.Int(MsgCancelPositions)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqAccountUpdates builds a reqAccountUpdates message.
//
// Wire format: [msgType=6] [version=2] [subscribe] [acctCode]
func EncodeReqAccountUpdates(subscribe bool, acctCode string) []byte {
	e := NewEncoder()
	e.Int(MsgReqAccountData)
	e.Int(2) // version
	e.Bool(subscribe)
	e.String(acctCode)
	return e.Frame()
}

// EncodeReqCurrentTime builds a reqCurrentTime message.
//
// Wire format: [msgType=49] [version=1]
func EncodeReqCurrentTime() []byte {
	e := NewEncoder()
	e.Int(MsgReqCurrentTime)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqIDs builds a reqIds message to request the next valid order ID.
//
// Wire format: [msgType=8] [version=1] [numIds]
func EncodeReqIDs() []byte {
	e := NewEncoder()
	e.Int(MsgReqIDs)
	e.Int(1) // version
	e.Int(1) // numIds
	return e.Frame()
}

// EncodeReqOpenOrders builds a reqOpenOrders message.
//
// Wire format: [msgType=5] [version=1]
func EncodeReqOpenOrders() []byte {
	e := NewEncoder()
	e.Int(MsgReqOpenOrders)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqAllOpenOrders builds a reqAllOpenOrders message.
//
// Wire format: [msgType=16] [version=1]
func EncodeReqAllOpenOrders() []byte {
	e := NewEncoder()
	e.Int(MsgReqAllOpenOrders)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqRealTimeBars builds a reqRealTimeBars message.
//
// Wire format:
//
//	[msgType=50] [version=3] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[barSize] [whatToShow] [useRTH] [realTimeBarsOptions]
func EncodeReqRealTimeBars(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	barSize int, whatToShow string, useRTH bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqRealTimeBars)
	e.Int(3) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.Float(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Int(barSize)
	e.String(whatToShow)
	e.Bool(useRTH)
	e.String("") // realTimeBarsOptions
	return e.Frame()
}

// EncodeCancelRealTimeBars builds a cancelRealTimeBars message.
//
// Wire format: [msgType=51] [version=1] [reqID]
func EncodeCancelRealTimeBars(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelRealTimeBars)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqMatchingSymbols builds a reqMatchingSymbols message.
//
// Wire format: [msgType=104] [reqID] [pattern]
func EncodeReqMatchingSymbols(reqID int, pattern string) []byte {
	e := NewEncoder()
	e.Int(MsgReqMatchingSymbols)
	e.Int(reqID)
	e.String(pattern)
	return e.Frame()
}

// EncodeReqExecutions builds a reqExecutions message to request today's
// executions matching an optional filter. Empty filter fields match all.
func EncodeReqExecutions(reqID int, clientID int, acctCode, timeFilter, symbol, secType, exchange, side string) []byte {
	e := NewEncoder()
	e.Int(MsgReqExecutions)
	e.Int(3) // version
	e.Int(reqID)
	e.Int(clientID)
	e.String(acctCode)
	e.String(timeFilter)
	e.String(symbol)
	e.String(secType)
	e.String(exchange)
	e.String(side)
	return e.Bytes()
}

// EncodeReqAccountSummary builds a reqAccountSummary message.
// group: "All" for all accounts, or a specific group name.
// tags: comma-separated list of tags (e.g., "NetLiquidation,BuyingPower").
func EncodeReqAccountSummary(reqID int, group, tags string) []byte {
	e := NewEncoder()
	e.Int(MsgReqAccountSummary)
	e.Int(1) // version
	e.Int(reqID)
	e.String(group)
	e.String(tags)
	return e.Bytes()
}

// EncodeCancelAccountSummary builds a cancelAccountSummary message.
func EncodeCancelAccountSummary(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelAccountSummary)
	e.Int(1) // version
	e.Int(reqID)
	return e.Bytes()
}

// EncodeReqMarketDataType builds a reqMarketDataType message to switch
// between live (1), frozen (2), delayed (3), and delayed-frozen (4)
// market data.
func EncodeReqMarketDataType(marketDataType int) []byte {
	e := NewEncoder()
	e.Int(MsgReqMarketDataType)
	e.Int(1) // version
	e.Int(marketDataType)
	return e.Bytes()
}
