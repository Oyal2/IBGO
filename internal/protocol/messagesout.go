package protocol

import (
	"math"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
	"github.com/Oyal2/IBGO/scanner"
)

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
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	if secType == "BAG" { // ← changed
		e.Int(0) // comboLegsCount
	}
	e.Bool(false) // ← changed (was e.String(""))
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

// emitOptInt writes an optional integer field using the official
// UNSET_INTEGER / make_field_handle_empty convention. IBGO narrows the
// tri-state (value / unset) to a plain int: a Go zero maps to an empty
// field (unset), any other value encodes verbatim. Used for the fields
// whose official default is UNSET_INTEGER: minQty, volatilityType,
// referencePriceType, scaleInitLevelSize, scaleSubsLevelSize,
// scalePriceAdjustInterval, scaleInitPosition, scaleInitFillQty,
// minTradeQty and minCompeteSize.
func emitOptInt(e *FieldEncoder, v int) {
	if v == 0 {
		e.String("")
		return
	}
	e.Int(v)
}

// emitUnsetDoubleOrFloat writes a float field the official client encodes
// via plain make_field of a UNSET_DOUBLE-defaulted value (NOT
// make_field_handle_empty): the unset default is emitted verbatim as the
// UNSET_DOUBLE wire literal. IBGO maps a Go zero to that literal and any
// other value to the formatted float. Used for triggerPrice,
// lmtPriceOffset, adjustedStopPrice, adjustedStopLimitPrice,
// adjustedTrailingAmount and cashQty.
func emitUnsetDoubleOrFloat(e *FieldEncoder, v float64) {
	if v == 0 {
		e.String(UnsetDoubleStr)
		return
	}
	e.Float(v)
}

// emitCondition writes one order condition, mirroring the official
// order_condition.py make_fields exactly (and the inverse of
// orderdecoder.go decodeCondition): the conjunction connector ("a"/"o")
// first, then the per-type fields in wire order.
func emitCondition(e *FieldEncoder, c order.OrderConditioner) {
	e.String(string(c.Conjunction()))
	switch cond := c.(type) {
	case order.PriceCondition:
		e.Bool(cond.IsMore)
		e.Float(cond.Price)
		e.Int(cond.ConID)
		e.String(cond.Exchange)
		e.Int(cond.TriggerMethod)
	case order.TimeCondition:
		e.Bool(cond.IsMore)
		e.String(cond.Time)
	case order.MarginCondition:
		e.Bool(cond.IsMore)
		e.Float(cond.Percent)
	case order.ExecutionCondition:
		e.String(cond.SecType)
		e.String(cond.Exchange)
		e.String(cond.Symbol)
	case order.VolumeCondition:
		e.Bool(cond.IsMore)
		e.Int(cond.Volume)
		e.Int(cond.ConID)
		e.String(cond.Exchange)
	case order.PercentChangeCondition:
		e.Bool(cond.IsMore)
		e.Float(cond.ChangePercent)
		e.Int(cond.ConID)
		e.String(cond.Exchange)
	}
}

// EncodePlaceOrder builds a placeOrder message, porting client.py
// placeOrder faithfully: every field of the official Order/Contract is
// sourced from ord/con, with optional blocks emitted exactly when the
// official client emits them. It is organized as the Python code is:
// message header, contract block, main+extended order fields, the BAG
// combo-leg blocks, the long shared field list, the delta-neutral / scale
// / hedge / algo / pegged-to-benchmark / conditions blocks, and finally
// the server-version-gated tail. All existing serverVersion gates are
// preserved; for the negotiated v100..176 range the "old" gates (< 100)
// are always satisfied.
//
// Zero-value → wire mapping conventions (IBGO narrows the official
// tri-state sentinels to plain Go zero values):
//   - con.Strike / ord.LmtPrice / ord.AuxPrice and every optional float
//     the official encodes via make_field_handle_empty (percentOffset,
//     startingPrice, stockRefPrice, delta, stockRange*, volatility,
//     deltaNeutralAuxPrice, trailStopPrice, trailingPercent,
//     scalePriceIncrement + scale-adjust floats, competeAgainstBestOffset,
//     midOffset*, order-combo-leg price): Go 0 → empty field, else value
//     (OptFloatZero). A genuine 0.0 is therefore inexpressible for these.
//   - Optional ints whose official default is UNSET_INTEGER (minQty,
//     volatilityType, referencePriceType, scale sizes/interval/position/
//     fillQty, minTradeQty, minCompeteSize): Go 0 → empty (emitOptInt).
//   - triggerPrice / lmtPriceOffset / adjustedStop* / adjustedTrailingAmount
//     / cashQty (plain make_field of UNSET_DOUBLE): Go 0 → UNSET_DOUBLE
//     literal, else value (emitUnsetDoubleOrFloat).
//   - duration / postToAts / CME manualOrderIndicator (plain make_field of
//     UNSET_INTEGER): Go 0 → UNSET_INTEGER literal, else value.
//   - exemptCode: Go 0 → -1 (0 is not a valid exempt code; -1 is the
//     official default).
//   - usePriceMgmtAlgo: the official field is a tri-state (unset/1/0); a Go
//     bool cannot express unset, so false → "" (the default, unset) and
//     true → "1".
//   - ord.Transmit is emitted as-is. The official default is true but the
//     Go zero is false; literal Order{} construction MUST set Transmit
//     explicitly (the order.Market/Limit/... builders already do).
//   - discretionaryAmt / peggedChangeAmount / referenceChangeAmount /
//     deltaNeutralContract delta+price are plain make_field floats: a Go
//     zero formats as "0" (the official emits "0.0" for a float-typed
//     zero, so integer-valued floats can differ — callers use fractional
//     values, as the golden battery does).
func EncodePlaceOrder(serverVersion int, orderID int, con contract.Contract, ord order.Order) []byte {
	e := NewEncoder()
	e.Int(MsgPlaceOrder)
	if serverVersion < MinServerVerOrderContainer {
		// VERSION is 27 below NOT_HELD (< 100) else 45; always 45 here.
		e.Int(45) // message VERSION, dropped for server >= 145
	}
	e.Int(orderID)

	// Contract fields (PLACE_ORDER_CONID / TRADING_CLASS / SEC_ID_TYPE
	// gates are all < 100, so every field below is unconditional).
	e.Int(con.ConID)
	e.String(con.Symbol)
	e.String(con.SecType)
	e.String(con.LastTradeDateOrContractMonth)
	e.OptFloatZero(con.Strike)
	e.String(con.Right)
	e.String(con.Multiplier)
	e.String(con.Exchange)
	e.String(con.PrimaryExchange)
	e.String(con.Currency)
	e.String(con.LocalSymbol)
	e.String(con.TradingClass)
	e.String(con.SecIDType)
	e.String(con.SecID)

	// Main order fields.
	e.String(ord.Action)
	if serverVersion >= MinServerVerFractionalPositions {
		e.String(ord.TotalQuantity.String())
	} else {
		e.Int(int(ord.TotalQuantity.Float64()))
	}
	e.String(ord.OrderType)
	// ORDER_COMBO_LEGS_PRICE / TRAILING_PERCENT gates are < 100, so
	// lmtPrice/auxPrice always use the handle_empty path, and the extended
	// order fields below are always emitted.
	e.OptFloatZero(ord.LmtPrice)
	e.OptFloatZero(ord.AuxPrice)

	// Extended order fields.
	e.String(ord.Tif)
	e.String(ord.OCAGroup)
	e.String(ord.Account)
	e.String(ord.OpenClose)
	e.Int(ord.Origin)
	e.String(ord.OrderRef)
	e.Bool(ord.Transmit)
	e.Int(ord.ParentID)
	e.Bool(ord.BlockOrder)
	e.Bool(ord.SweepToFill)
	e.Int(ord.DisplaySize)
	e.Int(ord.TriggerMethod)
	e.Bool(ord.OutsideRTH)
	e.Bool(ord.Hidden)

	// Combo-leg blocks are only present on the wire for BAG contracts;
	// TWS parses positionally, so emitting them for other secTypes shifts
	// every following field (official clients gate identically).
	if con.SecType == "BAG" {
		e.Int(len(con.ComboLegs)) // comboLegsCount
		for _, leg := range con.ComboLegs {
			e.Int(leg.ConID)
			e.Int(leg.Ratio)
			e.String(leg.Action)
			e.String(leg.Exchange)
			e.Int(leg.OpenClose)
			e.Int(leg.ShortSaleSlot) // SSHORTX_OLD gate < 100
			e.String(leg.DesignatedLocation)
			e.Int(leg.ExemptCode) // SSHORTX_OLD gate < 100
		}
	}
	if con.SecType == "BAG" {
		e.Int(len(ord.OrderComboLegs)) // orderComboLegsCount
		for _, leg := range ord.OrderComboLegs {
			e.OptFloatZero(leg.Price) // handle_empty; UNSET_DOUBLE default
		}
	}
	if con.SecType == "BAG" {
		e.Int(len(ord.SmartComboRoutingParams)) // smartComboRoutingParamsCount
		for _, tv := range ord.SmartComboRoutingParams {
			e.String(tv.Tag)
			e.String(tv.Value)
		}
	}

	// Shared field list, in the exact order of client.py placeOrder.
	e.String("")                  // sharesAllocation (deprecated)
	e.Float(ord.DiscretionaryAmt) // official default is int 0 -> "0"
	e.String(ord.GoodAfterTime)
	e.String(ord.GoodTillDate)
	e.String(ord.FAGroup)
	e.String(ord.FAMethod)
	e.String(ord.FAPercentage)
	if serverVersion < MinServerVerFAProfileDesupport {
		e.String("") // faProfile (deprecated)
	}
	if serverVersion >= MinServerVerModelsSupport {
		e.String(ord.ModelCode)
	}

	e.Int(ord.ShortSaleSlot)
	e.String(ord.DesignatedLocation)
	if ord.ExemptCode == 0 {
		e.Int(-1) // 0 is not a valid exempt code; -1 is the default
	} else {
		e.Int(ord.ExemptCode)
	}

	e.Int(ord.OCAType)
	e.String(ord.Rule80A)
	e.String(ord.SettlingFirm)
	e.Bool(ord.AllOrNone)
	emitOptInt(e, ord.MinQty)
	e.OptFloatZero(ord.PercentOffset)
	e.Bool(false) // eTradeOnly (deprecated)
	e.Bool(false) // firmQuoteOnly (deprecated)
	e.String("")  // nbboPriceCap = handle_empty(UNSET_DOUBLE)
	e.Int(ord.AuctionStrategy)
	e.OptFloatZero(ord.StartingPrice)
	e.OptFloatZero(ord.StockRefPrice)
	e.OptFloatZero(ord.Delta)
	e.OptFloatZero(ord.StockRangeLower)
	e.OptFloatZero(ord.StockRangeUpper)
	e.Bool(false) // overridePercentageConstraints (no Order field; default)
	e.OptFloatZero(ord.Volatility)
	emitOptInt(e, ord.VolatilityType)
	e.String(ord.DeltaNeutralOrderType)
	e.OptFloatZero(ord.DeltaNeutralAuxPrice)

	// Delta-neutral conId/openClose blocks (DELTA_NEUTRAL_CONID /
	// DELTA_NEUTRAL_OPEN_CLOSE gates < 100) are sent only when a
	// deltaNeutralOrderType is set.
	if ord.DeltaNeutralOrderType != "" {
		e.Int(ord.DeltaNeutralConID)
		e.String(ord.DeltaNeutralSettlingFirm)
		e.String(ord.DeltaNeutralClearingAccount)
		e.String(ord.DeltaNeutralClearingIntent)
	}
	if ord.DeltaNeutralOrderType != "" {
		e.String(ord.DeltaNeutralOpenClose)
		e.Bool(ord.DeltaNeutralShortSale)
		e.Int(ord.DeltaNeutralShortSaleSlot)
		e.String(ord.DeltaNeutralDesignatedLocation)
	}

	e.Bool(ord.ContinuousUpdate)
	emitOptInt(e, ord.ReferencePriceType)
	e.OptFloatZero(ord.TrailStopPrice)
	e.OptFloatZero(ord.TrailingPercent) // TRAILING_PERCENT gate < 100

	// SCALE orders (SCALE_ORDERS2 gate < 100).
	emitOptInt(e, ord.ScaleInitLevelSize)
	emitOptInt(e, ord.ScaleSubsLevelSize)
	e.OptFloatZero(ord.ScalePriceIncrement)
	if ord.ScalePriceIncrement > 0 {
		// SCALE_ORDERS3 gate < 100; adjust block only for a set increment.
		e.OptFloatZero(ord.ScalePriceAdjustValue)
		emitOptInt(e, ord.ScalePriceAdjustInterval)
		e.OptFloatZero(ord.ScaleProfitOffset)
		e.Bool(ord.ScaleAutoReset)
		emitOptInt(e, ord.ScaleInitPosition)
		emitOptInt(e, ord.ScaleInitFillQty)
		e.Bool(ord.ScaleRandomPercent)
	}
	// SCALE_TABLE gate < 100.
	e.String(ord.ScaleTable)
	e.String(ord.ActiveStartTime)
	e.String(ord.ActiveStopTime)

	// HEDGE orders (HEDGE_ORDERS gate < 100).
	e.String(ord.HedgeType)
	if ord.HedgeType != "" {
		e.String(ord.HedgeParam)
	}

	e.Bool(ord.OptOutSmartRouting) // OPT_OUT_SMART_ROUTING gate < 100

	// PTA_ORDERS gate < 100.
	e.String(ord.ClearingAccount)
	e.String(ord.ClearingIntent)

	e.Bool(ord.NotHeld) // NOT_HELD gate < 100

	// deltaNeutralContract (DELTA_NEUTRAL gate < 100).
	if con.DeltaNeutralContract != nil {
		e.Bool(true)
		e.Int(con.DeltaNeutralContract.ConID)
		e.Float(con.DeltaNeutralContract.Delta)
		e.Float(con.DeltaNeutralContract.Price)
	} else {
		e.Bool(false)
	}

	// ALGO orders (ALGO_ORDERS gate < 100).
	e.String(ord.AlgoStrategy)
	if ord.AlgoStrategy != "" {
		e.Int(len(ord.AlgoParams))
		for _, tv := range ord.AlgoParams {
			e.String(tv.Tag)
			e.String(tv.Value)
		}
	}
	e.String(ord.AlgoID) // ALGO_ID gate < 100

	e.Bool(ord.WhatIf)
	e.String("") // orderMiscOptions (LINKING gate < 100)
	e.Bool(ord.Solicited)
	e.Bool(ord.RandomizeSize)
	e.Bool(ord.RandomizePrice)

	if serverVersion >= MinServerVerPeggedToBenchmark {
		if isPegBenchOrder(ord.OrderType) {
			e.Int(ord.ReferenceContractID)
			e.Bool(ord.IsPeggedChangeAmountDecrease)
			e.Float(ord.PeggedChangeAmount)
			e.Float(ord.ReferenceChangeAmount)
			e.String(ord.ReferenceExchangeID)
		}

		e.Int(len(ord.Conditions))
		if len(ord.Conditions) > 0 {
			for _, cond := range ord.Conditions {
				e.Int(int(cond.Type()))
				emitCondition(e, cond)
			}
			e.Bool(ord.ConditionsIgnoreRth)
			e.Bool(ord.ConditionsCancelOrder)
		}

		e.String(ord.AdjustedOrderType)
		emitUnsetDoubleOrFloat(e, ord.TriggerPrice)
		emitUnsetDoubleOrFloat(e, ord.LmtPriceOffset)
		emitUnsetDoubleOrFloat(e, ord.AdjustedStopPrice)
		emitUnsetDoubleOrFloat(e, ord.AdjustedStopLimitPrice)
		emitUnsetDoubleOrFloat(e, ord.AdjustedTrailingAmount)
		e.Int(ord.AdjustableTrailingUnit)
	}
	if serverVersion >= MinServerVerExtOperator {
		e.String(ord.ExtOperator)
	}
	if serverVersion >= MinServerVerSoftDollarTier {
		e.String(ord.SoftDollarTier.Name)
		e.String(ord.SoftDollarTier.Value)
	}
	if serverVersion >= MinServerVerCashQty {
		emitUnsetDoubleOrFloat(e, ord.CashQty)
	}
	if serverVersion >= MinServerVerDecisionMaker {
		e.String(ord.Mifid2DecisionMaker)
		e.String(ord.Mifid2DecisionAlgo)
	}
	if serverVersion >= MinServerVerMifidExecution {
		e.String(ord.Mifid2ExecutionTrader)
		e.String(ord.Mifid2ExecutionAlgo)
	}
	if serverVersion >= MinServerVerAutoPriceForHedge {
		e.Bool(ord.DontUseAutoPriceForHedge)
	}
	if serverVersion >= MinServerVerOrderContainer {
		e.Bool(ord.IsOmsContainer)
	}
	if serverVersion >= MinServerVerDPegOrders {
		e.Bool(ord.DiscretionaryUpToLimitPrice)
	}
	if serverVersion >= MinServerVerPriceMgmtAlgo {
		// Tri-state narrowed to a Go bool: false -> "" (unset default),
		// true -> "1".
		if ord.UsePriceMgmtAlgo {
			e.String("1")
		} else {
			e.String("")
		}
	}
	if serverVersion >= MinServerVerDuration {
		if ord.Duration == 0 {
			e.String(UnsetIntStr)
		} else {
			e.Int(ord.Duration)
		}
	}
	if serverVersion >= MinServerVerPostToAts {
		if ord.PostToAts == 0 {
			e.String(UnsetIntStr)
		} else {
			e.Int(ord.PostToAts)
		}
	}
	if serverVersion >= MinServerVerAutoCancelParent {
		e.Bool(ord.AutoCancelParent)
	}
	if serverVersion >= MinServerVerAdvancedOrderReject {
		e.String("") // advancedErrorOverride (no Order field; default)
	}
	if serverVersion >= MinServerVerManualOrderTime {
		e.String("") // manualOrderTime (no Order field; default)
	}
	if serverVersion >= MinServerVerPegBestPegMidOffsets {
		// minTradeQty only applies to IBKRATS; compete/mid offsets only
		// to PEG BEST / PEG MID order types.
		sendMidOffsets := false
		if con.Exchange == "IBKRATS" {
			emitOptInt(e, ord.MinTradeQty)
		}
		switch {
		case isPegBestOrder(ord.OrderType):
			emitOptInt(e, ord.MinCompeteSize)
			e.OptFloatZero(ord.CompeteAgainstBestOffset)
			if math.IsInf(ord.CompeteAgainstBestOffset, 1) {
				// COMPETE_AGAINST_BEST_OFFSET_UP_TO_MID.
				sendMidOffsets = true
			}
		case isPegMidOrder(ord.OrderType):
			sendMidOffsets = true
		}
		if sendMidOffsets {
			e.OptFloatZero(ord.MidOffsetAtWhole)
			e.OptFloatZero(ord.MidOffsetAtHalf)
		}
	}
	if serverVersion >= MinServerVerCustomerAccount {
		e.String(ord.CustomerAccount)
	}
	if serverVersion >= MinServerVerProfessionalCustomer {
		e.Bool(ord.ProfessionalCustomer)
	}
	if serverVersion >= MinServerVerRfqFields && serverVersion < MinServerVerUndoRfqFields {
		e.String("")          // externalUserId (RFQ era only)
		e.String(UnsetIntStr) // manualOrderIndicator (RFQ era only)
	}
	if serverVersion >= MinServerVerIncludeOvernight {
		e.Bool(ord.IncludeOvernight)
	}
	if serverVersion >= MinServerVerCmeTaggingFields {
		if ord.ManualOrderIndicator == 0 {
			e.String(UnsetIntStr) // manualOrderIndicator (UNSET_INTEGER default)
		} else {
			e.Int(ord.ManualOrderIndicator)
		}
	}
	if serverVersion >= MinServerVerImbalanceOnly {
		e.Bool(ord.ImbalanceOnly)
	}

	return e.Frame()
}

// EncodeCancelOrder builds a cancelOrder message (client.py cancelOrder).
//
// Wire format below CME_TAGGING_FIELDS (192):
//
//	[msgType=4] [version=1] [orderID] [manualOrderCancelTime]
//	[""] [""] [UNSET_INTEGER]  (RFQ_FIELDS..UNDO_RFQ_FIELDS window, [187,190))
//
// Wire format at/above CME_TAGGING_FIELDS (192): the leading VERSION field
// is dropped and extOperator/manualOrderIndicator are appended instead:
//
//	[msgType=4] [orderID] [manualOrderCancelTime] [extOperator] [manualOrderIndicator]
func EncodeCancelOrder(serverVersion int, orderID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelOrder)
	if serverVersion < MinServerVerCmeTaggingFields {
		e.Int(1) // version
	}
	e.Int(orderID)
	e.String("") // manualOrderCancelTime (MANUAL_ORDER_TIME gate always satisfied at this repo's floor)
	if serverVersion >= MinServerVerRfqFields && serverVersion < MinServerVerUndoRfqFields {
		e.String("")          // deprecated RFQ field
		e.String("")          // deprecated RFQ field
		e.String(UnsetIntStr) // deprecated RFQ field (UNSET_INTEGER)
	}
	if serverVersion >= MinServerVerCmeTaggingFields {
		e.String("")          // extOperator
		e.String(UnsetIntStr) // manualOrderIndicator
	}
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
	e.OptFloatZero(strike)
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
	e.OptFloatZero(strike)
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

// EncodeReqManagedAccts builds a reqManagedAccts message requesting the
// list of managed accounts (delivered on the managedAccounts callback).
//
// Wire format: [msgType=17] [version=1]
func EncodeReqManagedAccts() []byte {
	e := NewEncoder()
	e.Int(MsgReqManagedAccts)
	e.Int(1) // version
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

// EncodeReqCurrentTimeInMillis builds a reqCurrentTimeInMillis message.
// Requires server >= 197 (CURRENT_TIME_IN_MILLIS); callers are responsible
// for checking ServerVersion before sending (client.py raises no local
// error either — it emits an UPDATE_TWS wrapper error instead).
//
// Wire format: [msgType=105] (no version, no body)
func EncodeReqCurrentTimeInMillis() []byte {
	e := NewEncoder()
	e.Int(MsgReqCurrentTimeInMillis)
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
	e.OptFloatZero(strike)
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
//
// At/above PARAMETRIZED_DAYS_OF_EXECUTIONS (200), the filter gains
// lastNDays and specificDates fields (client.py reqExecutions). lastNDays
// of 0 is treated as unset (UNSET_INTEGER on the wire, IB's own default);
// specificDates is encoded as a count followed by each date, or a bare
// count of 0 when empty/nil.
func EncodeReqExecutions(serverVersion int, reqID int, clientID int, acctCode, timeFilter, symbol, secType, exchange, side string, lastNDays int, specificDates []int) []byte {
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
	if serverVersion >= MinServerVerParametrizedDaysOfExecutions {
		if lastNDays == 0 {
			e.String(UnsetIntStr) // UNSET_INTEGER
		} else {
			e.Int(lastNDays)
		}
		e.Int(len(specificDates))
		for _, d := range specificDates {
			e.Int(d)
		}
	}
	return e.Frame()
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
	return e.Frame()
}

// EncodeCancelAccountSummary builds a cancelAccountSummary message.
func EncodeCancelAccountSummary(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelAccountSummary)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqMarketDataType builds a reqMarketDataType message to switch
// between live (1), frozen (2), delayed (3), and delayed-frozen (4)
// market data.
func EncodeReqMarketDataType(marketDataType int) []byte {
	e := NewEncoder()
	e.Int(MsgReqMarketDataType)
	e.Int(1) // version
	e.Int(marketDataType)
	return e.Frame()
}

// EncodeReqMktDepth builds a reqMktDepth message subscribing to the
// order book for a contract. Depth requests must be direct-routed to an
// exchange (or use isSmartDepth for aggregated SMART depth).
//
// Wire format (server >= 149):
//
//	[msgType=10] [version=5] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[numRows] [isSmartDepth] [mktDepthOptions]
func EncodeReqMktDepth(serverVersion int, reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	numRows int, isSmartDepth bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqMktDepth)
	e.Int(5) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	if serverVersion >= MinServerVerMktDepthPrimExchange {
		e.String(primaryExchange)
	}
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Int(numRows)
	if serverVersion >= MinServerVerSmartDepth {
		e.Bool(isSmartDepth)
	}
	e.String("") // mktDepthOptions
	return e.Frame()
}

// EncodeCancelMktDepth builds a cancelMktDepth message.
//
// Wire format: [msgType=11] [version=1] [reqID] [isSmartDepth]
func EncodeCancelMktDepth(serverVersion int, reqID int, isSmartDepth bool) []byte {
	e := NewEncoder()
	e.Int(MsgCancelMktDepth)
	e.Int(1) // version
	e.Int(reqID)
	if serverVersion >= MinServerVerSmartDepth {
		e.Bool(isSmartDepth)
	}
	return e.Frame()
}

// EncodeReqMktDepthExchanges builds a reqMktDepthExchanges message.
//
// Wire format: [msgType=82]
func EncodeReqMktDepthExchanges() []byte {
	e := NewEncoder()
	e.Int(MsgReqMktDepthExchanges)
	return e.Frame()
}

// EncodeReqTickByTickData builds a reqTickByTickData message.
// tickType is "Last", "AllLast", "BidAsk", or "MidPoint".
//
// Wire format (server >= 140):
//
//	[msgType=97] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[tickType] [numberOfTicks] [ignoreSize]
func EncodeReqTickByTickData(serverVersion int, reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	tickType string, numberOfTicks int, ignoreSize bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqTickByTickData)
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.String(tickType)
	if serverVersion >= MinServerVerTickByTickIgnoreSize {
		e.Int(numberOfTicks)
		e.Bool(ignoreSize)
	}
	return e.Frame()
}

// EncodeCancelTickByTickData builds a cancelTickByTickData message.
//
// Wire format: [msgType=98] [reqID]
func EncodeCancelTickByTickData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelTickByTickData)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqHistoricalTicks builds a reqHistoricalTicks message. Exactly
// one of startDateTime/endDateTime must be set; whatToShow is "TRADES",
// "BID_ASK", or "MIDPOINT".
//
// Wire format:
//
//	[msgType=96] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [primaryExchange] [currency] [localSymbol] [tradingClass]
//	[includeExpired] [startDateTime] [endDateTime] [numberOfTicks]
//	[whatToShow] [useRTH] [ignoreSize] [miscOptions]
func EncodeReqHistoricalTicks(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string, includeExpired bool,
	startDateTime, endDateTime string, numberOfTicks int,
	whatToShow string, useRTH bool, ignoreSize bool) []byte {

	e := NewEncoder()
	e.Int(MsgReqHistoricalTicks)
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Bool(includeExpired)
	e.String(startDateTime)
	e.String(endDateTime)
	e.Int(numberOfTicks)
	e.String(whatToShow)
	e.Bool(useRTH)
	e.Bool(ignoreSize)
	e.String("") // miscOptions
	return e.Frame()
}

// encodeCalcContract writes the 12-field contract block shared by the
// option-calculation requests. Strike is written verbatim (a required
// option strike, not an optional field).
func encodeCalcContract(e *FieldEncoder,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string) {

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
}

// EncodeReqCalcImpliedVolatility builds a calculateImpliedVolatility
// message: given an option price and underlying price, IB returns the
// implied volatility via tickOptionComputation.
//
// Wire format:
//
//	[msgType=54] [version=3] [reqID] [<12 contract fields>]
//	[optionPrice] [underPrice] [implVolOptions]
func EncodeReqCalcImpliedVolatility(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	optionPrice, underPrice float64) []byte {

	e := NewEncoder()
	e.Int(MsgReqCalcImpliedVolat)
	e.Int(3) // version
	e.Int(reqID)
	encodeCalcContract(e, conID, symbol, secType, lastTradeDate, strike,
		right, multiplier, exchange, primaryExchange, currency, localSymbol, tradingClass)
	e.Float(optionPrice)
	e.Float(underPrice)
	e.String("") // implVolOptions
	return e.Frame()
}

// EncodeCancelCalcImpliedVolatility builds a cancelCalculateImpliedVolatility message.
//
// Wire format: [msgType=56] [version=1] [reqID]
func EncodeCancelCalcImpliedVolatility(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelCalcImpliedVolat)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqCalcOptionPrice builds a calculateOptionPrice message: given a
// volatility and underlying price, IB returns the option price via
// tickOptionComputation.
//
// Wire format:
//
//	[msgType=55] [version=3] [reqID] [<12 contract fields>]
//	[volatility] [underPrice] [optPrcOptions]
func EncodeReqCalcOptionPrice(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	volatility, underPrice float64) []byte {

	e := NewEncoder()
	e.Int(MsgReqCalcOptionPrice)
	e.Int(3) // version
	e.Int(reqID)
	encodeCalcContract(e, conID, symbol, secType, lastTradeDate, strike,
		right, multiplier, exchange, primaryExchange, currency, localSymbol, tradingClass)
	e.Float(volatility)
	e.Float(underPrice)
	e.String("") // optPrcOptions
	return e.Frame()
}

// EncodeCancelCalcOptionPrice builds a cancelCalculateOptionPrice message.
//
// Wire format: [msgType=57] [version=1] [reqID]
func EncodeCancelCalcOptionPrice(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelCalcOptionPrice)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqSecDefOptParams builds a reqSecDefOptParams message requesting
// the option chain parameters (expirations and strikes) for an underlying.
// futFopExchange is "" for all exchanges.
//
// Wire format:
//
//	[msgType=78] [reqID] [underlyingSymbol] [futFopExchange]
//	[underlyingSecType] [underlyingConID]
func EncodeReqSecDefOptParams(reqID int,
	underlyingSymbol, futFopExchange, underlyingSecType string,
	underlyingConID int) []byte {

	e := NewEncoder()
	e.Int(MsgReqSecDefOptParams)
	e.Int(reqID)
	e.String(underlyingSymbol)
	e.String(futFopExchange)
	e.String(underlyingSecType)
	e.Int(underlyingConID)
	return e.Frame()
}

// EncodeReqHeadTimestamp builds a reqHeadTimestamp message requesting the
// earliest available data point for a contract.
//
// Wire format:
//
//	[msgType=87] [reqID] [<12 contract fields>] [includeExpired]
//	[useRTH] [whatToShow] [formatDate]
func EncodeReqHeadTimestamp(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string, includeExpired bool,
	useRTH bool, whatToShow string, formatDate int) []byte {

	e := NewEncoder()
	e.Int(MsgReqHeadTimestamp)
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Bool(includeExpired)
	e.Bool(useRTH)
	e.String(whatToShow)
	e.Int(formatDate)
	return e.Frame()
}

// EncodeCancelHeadTimestamp builds a cancelHeadTimestamp message.
//
// Wire format: [msgType=90] [reqID]
func EncodeCancelHeadTimestamp(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelHeadTimestamp)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqHistogramData builds a reqHistogramData message requesting a
// price/size histogram over timePeriod (e.g. "3 days").
//
// Wire format:
//
//	[msgType=88] [reqID] [<12 contract fields>] [includeExpired]
//	[useRTH] [timePeriod]
func EncodeReqHistogramData(reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string, includeExpired bool,
	useRTH bool, timePeriod string) []byte {

	e := NewEncoder()
	e.Int(MsgReqHistogramData)
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Bool(includeExpired)
	e.Bool(useRTH)
	e.String(timePeriod)
	return e.Frame()
}

// EncodeCancelHistogramData builds a cancelHistogramData message.
//
// Wire format: [msgType=89] [reqID]
func EncodeCancelHistogramData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelHistogramData)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqScannerSubscription builds a reqScannerSubscription message.
// Unset numeric filters (zero values) encode as empty fields, matching
// the official client's UNSET_DOUBLE/UNSET_INTEGER handling. An unset
// NumberOfRows encodes as -1 (the official NO_ROW_NUMBER_SPECIFIED).
//
// Wire format (server >= 143 SCANNER_GENERIC_OPTS):
//
//	[msgType=22] [reqID] [numberOfRows] [instrument] [locationCode]
//	[scanCode] [abovePrice] [belowPrice] [aboveVolume] [marketCapAbove]
//	[marketCapBelow] [moodyRatingAbove] [moodyRatingBelow] [spRatingAbove]
//	[spRatingBelow] [maturityDateAbove] [maturityDateBelow]
//	[couponRateAbove] [couponRateBelow] [excludeConvertible]
//	[averageOptionVolumeAbove] [scannerSettingPairs] [stockTypeFilter]
//	[scannerSubscriptionFilterOptions] [scannerSubscriptionOptions]
//
// For older servers a leading [version=4] field is sent and the
// filter-options field is omitted.
func EncodeReqScannerSubscription(serverVersion int, reqID int, sub scanner.Subscription) []byte {
	e := NewEncoder()
	e.Int(MsgReqScannerSub)
	if serverVersion < MinServerVerScannerGenericOpts {
		e.Int(4) // version
	}
	e.Int(reqID)
	if sub.NumberOfRows <= 0 {
		e.Int(-1) // NO_ROW_NUMBER_SPECIFIED
	} else {
		e.Int(sub.NumberOfRows)
	}
	e.String(sub.Instrument)
	e.String(sub.LocationCode)
	e.String(sub.ScanCode)
	e.OptFloatZero(sub.AbovePrice)
	e.OptFloatZero(sub.BelowPrice)
	if sub.AboveVolume <= 0 {
		e.String("")
	} else {
		e.Int(sub.AboveVolume)
	}
	e.OptFloatZero(sub.MarketCapAbove)
	e.OptFloatZero(sub.MarketCapBelow)
	e.String(sub.MoodyRatingAbove)
	e.String(sub.MoodyRatingBelow)
	e.String(sub.SPRatingAbove)
	e.String(sub.SPRatingBelow)
	e.String(sub.MaturityDateAbove)
	e.String(sub.MaturityDateBelow)
	e.OptFloatZero(sub.CouponRateAbove)
	e.OptFloatZero(sub.CouponRateBelow)
	e.Bool(sub.ExcludeConvertible)
	if sub.AverageOptionVolumeAbove <= 0 {
		e.String("")
	} else {
		e.Int(sub.AverageOptionVolumeAbove)
	}
	e.String(sub.ScannerSettingPairs)
	e.String(sub.StockTypeFilter)
	if serverVersion >= MinServerVerScannerGenericOpts {
		e.String("") // scannerSubscriptionFilterOptions
	}
	e.String("") // scannerSubscriptionOptions
	return e.Frame()
}

// EncodeCancelScannerSubscription builds a cancelScannerSubscription message.
//
// Wire format: [msgType=23] [version=1] [reqID]
func EncodeCancelScannerSubscription(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelScannerSub)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqScannerParameters builds a reqScannerParameters message
// requesting the scanner parameters XML document.
//
// Wire format: [msgType=24] [version=1]
func EncodeReqScannerParameters() []byte {
	e := NewEncoder()
	e.Int(MsgReqScannerParams)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqPositionsMulti builds a reqPositionsMulti message subscribing to
// positions for a given account and/or model. Results are delivered via
// positionMulti/positionMultiEnd.
//
// Wire format: [msgType=74] [version=1] [reqID] [account] [modelCode]
func EncodeReqPositionsMulti(reqID int, account, modelCode string) []byte {
	e := NewEncoder()
	e.Int(MsgReqPositionsMulti)
	e.Int(1) // version
	e.Int(reqID)
	e.String(account)
	e.String(modelCode)
	return e.Frame()
}

// EncodeCancelPositionsMulti builds a cancelPositionsMulti message.
//
// Wire format: [msgType=75] [version=1] [reqID]
func EncodeCancelPositionsMulti(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelPositionsMulti)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqAccountUpdatesMulti builds a reqAccountUpdatesMulti message
// subscribing to account value updates for a given account and/or model.
//
// Wire format: [msgType=76] [version=1] [reqID] [account] [modelCode] [ledgerAndNLV]
func EncodeReqAccountUpdatesMulti(reqID int, account, modelCode string, ledgerAndNLV bool) []byte {
	e := NewEncoder()
	e.Int(MsgReqAccountUpdatesMulti)
	e.Int(1) // version
	e.Int(reqID)
	e.String(account)
	e.String(modelCode)
	e.Bool(ledgerAndNLV)
	return e.Frame()
}

// EncodeCancelAccountUpdatesMulti builds a cancelAccountUpdatesMulti message.
//
// Wire format: [msgType=77] [version=1] [reqID]
func EncodeCancelAccountUpdatesMulti(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelAccountUpdatesMulti)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqAutoOpenOrders builds a reqAutoOpenOrders message. When
// autoBind is true, newly created TWS orders are implicitly associated
// with this client and fed back through openOrder/orderStatus. Only
// valid for a client with clientId 0.
//
// Wire format: [msgType=15] [version=1] [autoBind]
func EncodeReqAutoOpenOrders(autoBind bool) []byte {
	e := NewEncoder()
	e.Int(MsgReqAutoOpenOrders)
	e.Int(1) // version
	e.Bool(autoBind)
	return e.Frame()
}

// EncodeReqGlobalCancel builds a reqGlobalCancel message, cancelling all
// open orders globally (both API and TWS orders).
//
// Wire format (server < CME_TAGGING_FIELDS): [msgType=58] [version=1]
//
// For server >= MinServerVerCmeTaggingFields (192, above this repo's
// v100+ handshake ceiling of 176) the official client instead sends
// [extOperator] [manualOrderIndicator] with no version field; the gate
// is implemented here for forward compatibility even though it can
// never fire within the negotiated version range this client supports.
func EncodeReqGlobalCancel(serverVersion int) []byte {
	e := NewEncoder()
	e.Int(MsgReqGlobalCancel)
	if serverVersion < MinServerVerCmeTaggingFields {
		e.Int(1) // version
	}
	if serverVersion >= MinServerVerCmeTaggingFields {
		e.String("")          // extOperator
		e.String(UnsetIntStr) // manualOrderIndicator
	}
	return e.Frame()
}

// EncodeExerciseOptions builds an exerciseOptions message.
// exerciseAction: 1 = exercise, 2 = lapse. override: 0 = no, 1 = yes.
//
// Wire format:
//
//	[msgType=21] [version=2] [reqID] [conID] [symbol] [secType]
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [currency] [localSymbol] [tradingClass]
//	[exerciseAction] [exerciseQuantity] [account] [override]
//
// Unlike most contract-bearing requests, exerciseOptions omits
// primaryExchange from the contract block (client.py exerciseOptions).
// Fields gated above this repo's v100+ ceiling of 176 — manualOrderTime
// (MIN_SERVER_VER_MANUAL_ORDER_TIME_EXERCISE_OPTIONS=180), customerAccount
// (MIN_SERVER_VER_CUSTOMER_ACCOUNT=183), and professionalCustomer
// (MIN_SERVER_VER_PROFESSIONAL_CUSTOMER=184) — are gated here for
// forward compatibility but never fire for a negotiated version <= 176.
func EncodeExerciseOptions(serverVersion int, reqID int,
	conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, currency,
	localSymbol, tradingClass string,
	exerciseAction, exerciseQuantity int, account string, override int) []byte {

	e := NewEncoder()
	e.Int(MsgExerciseOptions)
	e.Int(2) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(lastTradeDate)
	e.OptFloatZero(strike)
	e.String(right)
	e.String(multiplier)
	e.String(exchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(tradingClass)
	e.Int(exerciseAction)
	e.Int(exerciseQuantity)
	e.String(account)
	e.Int(override)
	if serverVersion >= MinServerVerManualOrderTimeExerciseOptions {
		e.String("") // manualOrderTime
	}
	if serverVersion >= MinServerVerCustomerAccount {
		e.String("") // customerAccount
	}
	if serverVersion >= MinServerVerProfessionalCustomer {
		e.Bool(false) // professionalCustomer
	}
	return e.Frame()
}

// EncodeSetServerLogLevel builds a setServerLogLevel message. The default
// detail level is ERROR; see IB's API Logging documentation for the
// available levels.
//
// Wire format: [msgType=14] [version=1] [logLevel]
func EncodeSetServerLogLevel(logLevel int) []byte {
	e := NewEncoder()
	e.Int(MsgSetServerLogLevel)
	e.Int(1) // version
	e.Int(logLevel)
	return e.Frame()
}

// EncodeReqUserInfo builds a reqUserInfo message. The result arrives via
// the userInfo callback (IN 107), carrying the account's white-branding ID.
//
// Wire format: [msgType=104] [reqID]
func EncodeReqUserInfo(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgReqUserInfo)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqPnL builds a reqPnL message subscribing to account-level
// daily/unrealized/realized PnL updates.
//
// Wire format: [msgType=92] [reqID] [account] [modelCode]
func EncodeReqPnL(reqID int, account, modelCode string) []byte {
	e := NewEncoder()
	e.Int(MsgReqPnL)
	e.Int(reqID)
	e.String(account)
	e.String(modelCode)
	return e.Frame()
}

// EncodeCancelPnL builds a cancelPnL message.
//
// Wire format: [msgType=93] [reqID]
func EncodeCancelPnL(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelPnL)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqPnLSingle builds a reqPnLSingle message subscribing to PnL
// updates for a single position.
//
// Wire format: [msgType=94] [reqID] [account] [modelCode] [conID]
func EncodeReqPnLSingle(reqID int, account, modelCode string, conID int) []byte {
	e := NewEncoder()
	e.Int(MsgReqPnLSingle)
	e.Int(reqID)
	e.String(account)
	e.String(modelCode)
	e.Int(conID)
	return e.Frame()
}

// EncodeCancelPnLSingle builds a cancelPnLSingle message.
//
// Wire format: [msgType=95] [reqID]
func EncodeCancelPnLSingle(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelPnLSingle)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqCompletedOrders builds a reqCompletedOrders message.
// When apiOnly is true, only orders placed through the API are returned.
//
// Wire format: [msgType=99] [apiOnly]
func EncodeReqCompletedOrders(apiOnly bool) []byte {
	e := NewEncoder()
	e.Int(MsgReqCompletedOrders)
	e.Bool(apiOnly)
	return e.Frame()
}

// EncodeReqFundamentalData builds a reqFundamentalData message.
//
// Wire format (unlike most contract-bearing requests, fundamental data
// takes only a 7-field contract description — no expiry/strike/right/
// multiplier/tradingClass):
//
//	[msgType=52] [version=2] [reqID] [conID] [symbol] [secType]
//	[exchange] [primaryExchange] [currency] [localSymbol]
//	[reportType] [tagValuesCount] [fundamentalDataOptions]
//
// reportType values: "ReportSnapshot", "ReportsFinSummary",
// "ReportsFinStatements", "ReportsOwnership", "RESC", "CalendarReport".
//
// Requires a Refinitiv fundamental data subscription on the IB account.
func EncodeReqFundamentalData(reqID int,
	conID int, symbol, secType, exchange, primaryExchange,
	currency, localSymbol string,
	reportType string) []byte {

	e := NewEncoder()
	e.Int(MsgReqFundamentalData)
	e.Int(2) // version
	e.Int(reqID)
	e.Int(conID)
	e.String(symbol)
	e.String(secType)
	e.String(exchange)
	e.String(primaryExchange)
	e.String(currency)
	e.String(localSymbol)
	e.String(reportType)
	e.Int(0)     // tagValuesCount
	e.String("") // fundamentalDataOptions
	return e.Frame()
}

// EncodeCancelFundamentalData builds a cancelFundamentalData message.
//
// Wire format: [msgType=53] [version=1] [reqID]
func EncodeCancelFundamentalData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelFundamentalData)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// ---------------------------------------------------------------------------
// News
// ---------------------------------------------------------------------------

// EncodeReqNewsBulletins builds a reqNewsBulletins message. When allMsgs is
// true, all of the current day's existing bulletins are returned in
// addition to new ones; when false, only new bulletins are returned.
// Results arrive via updateNewsBulletin (IN 14).
//
// Wire format: [msgType=12] [version=1] [allMsgs]
func EncodeReqNewsBulletins(allMsgs bool) []byte {
	e := NewEncoder()
	e.Int(MsgReqNewsBulletins)
	e.Int(1) // version
	e.Bool(allMsgs)
	return e.Frame()
}

// EncodeCancelNewsBulletins builds a cancelNewsBulletins message.
//
// Wire format: [msgType=13] [version=1]
func EncodeCancelNewsBulletins() []byte {
	e := NewEncoder()
	e.Int(MsgCancelNewsBulletins)
	e.Int(1) // version
	return e.Frame()
}

// EncodeReqNewsProviders builds a reqNewsProviders message requesting the
// list of available news providers. Results arrive via newsProviders
// (IN 85). Unlike most requests this carries no fields at all — not even
// a version — matching client.py's sendMsg(OUT.REQ_NEWS_PROVIDERS, "").
//
// Wire format: [msgType=85]
func EncodeReqNewsProviders() []byte {
	e := NewEncoder()
	e.Int(MsgReqNewsProviders)
	return e.Frame()
}

// EncodeReqNewsArticle builds a reqNewsArticle message requesting the body
// of a specific article. Results arrive via newsArticle (IN 83). The
// trailing newsArticleOptions field (server >= 128, NEWS_QUERY_ORIGINS) is
// always encoded empty — IBGO does not expose tag/value options here.
//
// Wire format: [msgType=84] [reqID] [providerCode] [articleID] [newsArticleOptions?]
func EncodeReqNewsArticle(serverVersion int, reqID int, providerCode, articleID string) []byte {
	e := NewEncoder()
	e.Int(MsgReqNewsArticle)
	e.Int(reqID)
	e.String(providerCode)
	e.String(articleID)
	if serverVersion >= MinServerVerNewsQueryOrigins {
		e.String("") // newsArticleOptions
	}
	return e.Frame()
}

// EncodeReqHistoricalNews builds a reqHistoricalNews message. Results
// arrive as a sequence of historicalNews rows (IN 86) followed by a
// historicalNewsEnd (IN 87). The trailing historicalNewsOptions field
// (server >= 128, NEWS_QUERY_ORIGINS) is always encoded empty.
//
// Wire format:
//
//	[msgType=86] [reqID] [conID] [providerCodes] [startDateTime]
//	[endDateTime] [totalResults] [historicalNewsOptions?]
func EncodeReqHistoricalNews(serverVersion int, reqID int, conID int,
	providerCodes, startDateTime, endDateTime string, totalResults int) []byte {

	e := NewEncoder()
	e.Int(MsgReqHistoricalNews)
	e.Int(reqID)
	e.Int(conID)
	e.String(providerCodes)
	e.String(startDateTime)
	e.String(endDateTime)
	e.Int(totalResults)
	if serverVersion >= MinServerVerNewsQueryOrigins {
		e.String("") // historicalNewsOptions
	}
	return e.Frame()
}

// ---------------------------------------------------------------------------
// Wall Street Horizon (WSH) events
// ---------------------------------------------------------------------------

// EncodeReqWshMetaData builds a reqWshMetaData message requesting the WSH
// event-types metadata document. The result arrives via wshMetaData (IN 104).
//
// Wire format: [msgType=100] [reqID]
func EncodeReqWshMetaData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgReqWshMetaData)
	e.Int(reqID)
	return e.Frame()
}

// EncodeCancelWshMetaData builds a cancelWshMetaData message.
//
// Wire format: [msgType=101] [reqID]
func EncodeCancelWshMetaData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelWshMetaData)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqWshEventData builds a reqWshEventData message requesting
// corporate-event data for a contract. The result arrives via wshEventData
// (IN 105). Neither this function nor the official client emits a version
// field.
//
// The filter/fillWatchlist/fillPortfolio/fillCompetitors fields are gated
// on server >= 171 (WSH_EVENT_DATA_FILTERS); startDate/endDate/totalLimit
// are gated on server >= 173 (WSH_EVENT_DATA_FILTERS_DATE). totalLimit <= 0
// is treated as unset and encoded as the official UNSET_INTEGER sentinel
// (client.py's WshEventData defaults totalLimit to UNSET_INTEGER and always
// emits it verbatim via make_field, never as an empty field).
//
// Wire format (server >= 173):
//
//	[msgType=102] [reqID] [conID] [filter] [fillWatchlist] [fillPortfolio]
//	[fillCompetitors] [startDate] [endDate] [totalLimit]
func EncodeReqWshEventData(serverVersion int, reqID int, conID int,
	filter string, fillWatchlist, fillPortfolio, fillCompetitors bool,
	startDate, endDate string, totalLimit int) []byte {

	e := NewEncoder()
	e.Int(MsgReqWshEventData)
	e.Int(reqID)
	e.Int(conID)
	if serverVersion >= MinServerVerWshEventDataFilters {
		e.String(filter)
		e.Bool(fillWatchlist)
		e.Bool(fillPortfolio)
		e.Bool(fillCompetitors)
	}
	if serverVersion >= MinServerVerWshEventDataFiltersDate {
		e.String(startDate)
		e.String(endDate)
		if totalLimit > 0 {
			e.Int(totalLimit)
		} else {
			e.String(UnsetIntStr)
		}
	}
	return e.Frame()
}

// EncodeCancelWshEventData builds a cancelWshEventData message.
//
// Wire format: [msgType=103] [reqID]
func EncodeCancelWshEventData(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgCancelWshEventData)
	e.Int(reqID)
	return e.Frame()
}

// ---------------------------------------------------------------------------
// Financial Advisor (FA)
// ---------------------------------------------------------------------------

// EncodeReqFA builds a requestFA message requesting Financial Advisor
// configuration data from TWS. The result arrives via receiveFA (IN 16).
// faDataType is 1 (GROUPS) or 3 (ACCOUNT ALIASES); 2 (PROFILES) was
// desupported at server >= 177 (FA_PROFILE_DESUPPORT) and is not gated
// here — callers are responsible for not requesting it against newer
// servers, matching client.py's own best-effort wrapper.error() check.
//
// Wire format: [msgType=18] [version=1] [faDataType]
func EncodeReqFA(faDataType int) []byte {
	e := NewEncoder()
	e.Int(MsgReqFA)
	e.Int(1) // version
	e.Int(faDataType)
	return e.Frame()
}

// EncodeReplaceFA builds a replaceFA message that modifies Financial
// Advisor configuration data. The result arrives via replaceFAEnd (IN 103).
// The trailing reqID field was added at server >= 157
// (MIN_SERVER_VER_REPLACE_FA_END, REPLACE_FA_END).
//
// Wire format: [msgType=19] [version=1] [faDataType] [xml] [reqID?]
func EncodeReplaceFA(serverVersion int, reqID int, faDataType int, xml string) []byte {
	e := NewEncoder()
	e.Int(MsgReplaceFA)
	e.Int(1) // version
	e.Int(faDataType)
	e.String(xml)
	if serverVersion >= MinServerVerReplaceFAEnd {
		e.Int(reqID)
	}
	return e.Frame()
}

// ---------------------------------------------------------------------------
// Reference data
// ---------------------------------------------------------------------------

// EncodeReqSoftDollarTiers builds a reqSoftDollarTiers message requesting
// the account's pre-defined soft dollar tiers. The result arrives via
// softDollarTiers (IN 77). No version field.
//
// Wire format: [msgType=79] [reqID]
func EncodeReqSoftDollarTiers(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgReqSoftDollarTiers)
	e.Int(reqID)
	return e.Frame()
}

// EncodeReqFamilyCodes builds a reqFamilyCodes message requesting the
// account's family codes. The result arrives via familyCodes (IN 78).
// Carries no fields at all — not even a version — matching client.py's
// sendMsg(OUT.REQ_FAMILY_CODES, "").
//
// Wire format: [msgType=80]
func EncodeReqFamilyCodes() []byte {
	e := NewEncoder()
	e.Int(MsgReqFamilyCodes)
	return e.Frame()
}

// EncodeReqSmartComponents builds a reqSmartComponents message resolving
// the exchange bit-map for a BBO exchange. The result arrives via
// smartComponents (IN 82). No version field.
//
// Wire format: [msgType=83] [reqID] [bboExchange]
func EncodeReqSmartComponents(reqID int, bboExchange string) []byte {
	e := NewEncoder()
	e.Int(MsgReqSmartComponents)
	e.Int(reqID)
	e.String(bboExchange)
	return e.Frame()
}

// EncodeReqMarketRule builds a reqMarketRule message requesting the price
// increment schedule for a market rule ID (as seen on ContractDetails'
// MarketRuleIds). The result arrives via marketRule (IN 93). No version
// field.
//
// Wire format: [msgType=91] [marketRuleID]
func EncodeReqMarketRule(marketRuleID int) []byte {
	e := NewEncoder()
	e.Int(MsgReqMarketRule)
	e.Int(marketRuleID)
	return e.Frame()
}

// ---------------------------------------------------------------------------
// Display groups (TWS window linking)
// ---------------------------------------------------------------------------

// EncodeQueryDisplayGroups builds a queryDisplayGroups message requesting
// the set of TWS color-grouped windows (display groups) available. The
// result arrives via displayGroupList (IN 67).
//
// Wire format: [msgType=67] [version=1] [reqID]
func EncodeQueryDisplayGroups(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgQueryDisplayGroups)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// EncodeSubscribeToGroupEvents builds a subscribeToGroupEvents message
// subscribing to updates for a TWS display group. The result arrives via
// displayGroupUpdated (IN 68), once immediately and again whenever the
// group's selected contract changes.
//
// Wire format: [msgType=68] [version=1] [reqID] [groupID]
func EncodeSubscribeToGroupEvents(reqID int, groupID int) []byte {
	e := NewEncoder()
	e.Int(MsgSubscribeToGroupEvents)
	e.Int(1) // version
	e.Int(reqID)
	e.Int(groupID)
	return e.Frame()
}

// EncodeUpdateDisplayGroup builds an updateDisplayGroup message setting the
// contract selected in a subscribed TWS display group. contractInfo is the
// encoded contract selector: "" for no selection, "conID@exchange" for a
// non-combination contract, or "combo" for a combo selection.
//
// Wire format: [msgType=69] [version=1] [reqID] [contractInfo]
func EncodeUpdateDisplayGroup(reqID int, contractInfo string) []byte {
	e := NewEncoder()
	e.Int(MsgUpdateDisplayGroup)
	e.Int(1) // version
	e.Int(reqID)
	e.String(contractInfo)
	return e.Frame()
}

// EncodeUnsubscribeFromGroupEvents builds an unsubscribeFromGroupEvents
// message canceling a display group subscription started with
// SubscribeToGroupEvents.
//
// Wire format: [msgType=70] [version=1] [reqID]
func EncodeUnsubscribeFromGroupEvents(reqID int) []byte {
	e := NewEncoder()
	e.Int(MsgUnsubscribeFromGroupEvents)
	e.Int(1) // version
	e.Int(reqID)
	return e.Frame()
}

// ---------------------------------------------------------------------------
// Verify/auth (third-party ISV vendor verification)
// ---------------------------------------------------------------------------
//
// These four messages support IB's internal ISV (independent software
// vendor) verification handshake for third-party programs. The official
// client.py refuses to send verifyRequest/verifyAndAuthRequest unless
// self.extraAuth was set (an intent-to-authenticate flag expressed during
// the initial connect request); IBGO implements only the wire encode/decode
// here and leaves that state-machine gating to the caller.

// EncodeVerifyRequest builds a verifyRequest message. The result arrives
// via verifyMessageAPI (IN 65).
//
// Wire format: [msgType=65] [version=1] [apiName] [apiVersion]
func EncodeVerifyRequest(apiName string, apiVersion string) []byte {
	e := NewEncoder()
	e.Int(MsgVerifyRequest)
	e.Int(1) // version
	e.String(apiName)
	e.String(apiVersion)
	return e.Frame()
}

// EncodeVerifyMessage builds a verifyMessage message. The result arrives
// via verifyCompleted (IN 66).
//
// Wire format: [msgType=66] [version=1] [apiData]
func EncodeVerifyMessage(apiData string) []byte {
	e := NewEncoder()
	e.Int(MsgVerifyMessage)
	e.Int(1) // version
	e.String(apiData)
	return e.Frame()
}

// EncodeVerifyAndAuthRequest builds a verifyAndAuthRequest message. The
// result arrives via verifyAndAuthMessageAPI (IN 69).
//
// Wire format: [msgType=72] [version=1] [apiName] [apiVersion] [opaqueIsvKey]
func EncodeVerifyAndAuthRequest(apiName string, apiVersion string, opaqueIsvKey string) []byte {
	e := NewEncoder()
	e.Int(MsgVerifyAndAuthRequest)
	e.Int(1) // version
	e.String(apiName)
	e.String(apiVersion)
	e.String(opaqueIsvKey)
	return e.Frame()
}

// EncodeVerifyAndAuthMessage builds a verifyAndAuthMessage message. The
// result arrives via verifyAndAuthCompleted (IN 70).
//
// Wire format: [msgType=73] [version=1] [apiData] [xyzResponse]
func EncodeVerifyAndAuthMessage(apiData string, xyzResponse string) []byte {
	e := NewEncoder()
	e.Int(MsgVerifyAndAuthMessage)
	e.Int(1) // version
	e.String(apiData)
	e.String(xyzResponse)
	return e.Frame()
}
