package protocol

import (
	"math"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
)

// orderDecoder decodes the order-bearing portion of openOrder (and,
// later, completedOrder) messages. It is a faithful port of the official
// orderdecoder.py / EOrderDecoder: each method reads one field group in
// the exact wire order, gated on the same message version and server
// version conditions.
//
// version semantics: for servers >= 145 (ORDER_CONTAINER) the message has
// no leading VERSION field and version equals the negotiated server
// version; older servers prepend an explicit VERSION int.
type orderDecoder struct {
	d             Decoder
	contract      *contract.Contract
	order         *order.Order
	state         *order.OrderState
	version       int
	serverVersion int
}

// DecodeOpenOrder decodes an openOrder message body (after the message
// type ID has been consumed) into a Contract, Order, and OrderState,
// mirroring decoder.py processOpenOrder.
func DecodeOpenOrder(d Decoder, serverVersion int) (contract.Contract, order.Order, order.OrderState) {
	var (
		con contract.Contract
		ord order.Order
		st  order.OrderState
	)

	version := serverVersion
	if serverVersion < MinServerVerOrderContainer {
		version = d.Int()
	}

	od := &orderDecoder{
		d:             d,
		contract:      &con,
		order:         &ord,
		state:         &st,
		version:       version,
		serverVersion: serverVersion,
	}

	od.decodeOrderID()
	od.decodeContractFields()

	od.decodeAction()
	od.decodeTotalQuantity()
	od.decodeOrderType()
	od.decodeLmtPrice()
	od.decodeAuxPrice()
	od.decodeTIF()
	od.decodeOcaGroup()
	od.decodeAccount()
	od.decodeOpenClose()
	od.decodeOrigin()
	od.decodeOrderRef()
	od.decodeClientID()
	od.decodePermID()
	od.decodeOutsideRth()
	od.decodeHidden()
	od.decodeDiscretionaryAmt()
	od.decodeGoodAfterTime()
	od.skipSharesAllocation()
	od.decodeFAParams()
	od.decodeModelCode()
	od.decodeGoodTillDate()
	od.decodeRule80A()
	od.decodePercentOffset()
	od.decodeSettlingFirm()
	od.decodeShortSaleParams()
	od.decodeAuctionStrategy()
	od.decodeBoxOrderParams()
	od.decodePegToStkOrVolOrderParams()
	od.decodeDisplaySize()
	od.decodeBlockOrder()
	od.decodeSweepToFill()
	od.decodeAllOrNone()
	od.decodeMinQty()
	od.decodeOcaType()
	od.skipETradeOnly()
	od.skipFirmQuoteOnly()
	od.skipNbboPriceCap()
	od.decodeParentID()
	od.decodeTriggerMethod()
	od.decodeVolOrderParams(true)
	od.decodeTrailParams()
	od.decodeBasisPoints()
	od.decodeComboLegs()
	od.decodeSmartComboRoutingParams()
	od.decodeScaleOrderParams()
	od.decodeHedgeParams()
	od.decodeOptOutSmartRouting()
	od.decodeClearingParams()
	od.decodeNotHeld()
	od.decodeDeltaNeutral()
	od.decodeAlgoParams()
	od.decodeSolicited()
	od.decodeWhatIfInfoAndCommissionAndFees()
	od.decodeVolRandomizeFlags()
	od.decodePegToBenchParams()
	od.decodeConditions()
	od.decodeAdjustedOrderParams()
	od.decodeSoftDollarTier()
	od.decodeCashQty()
	od.decodeDontUseAutoPriceForHedge()
	od.decodeIsOmsContainer()
	od.decodeDiscretionaryUpToLimitPrice()
	od.decodeUsePriceMgmtAlgo()
	od.decodeDuration()
	od.decodePostToAts()
	od.decodeAutoCancelParent(MinServerVerAutoCancelParent)
	od.decodePegBestPegMidOrderAttributes()
	od.decodeCustomerAccount()
	od.decodeProfessionalCustomer()
	od.decodeBondAccruedInterest()
	od.decodeIncludeOvernight()
	od.decodeCMETaggingFields()
	od.decodeSubmitter()
	od.decodeImbalanceOnly(MinServerVerImbalanceOnly)

	return con, ord, st
}

// DecodeCompletedOrder decodes a completedOrder message body (after the
// message type ID has been consumed), mirroring decoder.py
// processCompletedOrder. Completed orders carry no message version; every
// version-gated group is present (the official decoder passes
// UNSET_INTEGER as the version).
func DecodeCompletedOrder(d Decoder, serverVersion int) (contract.Contract, order.Order, order.OrderState) {
	var (
		con contract.Contract
		ord order.Order
		st  order.OrderState
	)

	od := &orderDecoder{
		d:             d,
		contract:      &con,
		order:         &ord,
		state:         &st,
		version:       math.MaxInt32,
		serverVersion: serverVersion,
	}

	od.decodeContractFields()

	od.decodeAction()
	od.decodeTotalQuantity()
	od.decodeOrderType()
	od.decodeLmtPrice()
	od.decodeAuxPrice()
	od.decodeTIF()
	od.decodeOcaGroup()
	od.decodeAccount()
	od.decodeOpenClose()
	od.decodeOrigin()
	od.decodeOrderRef()
	od.decodePermID()
	od.decodeOutsideRth()
	od.decodeHidden()
	od.decodeDiscretionaryAmt()
	od.decodeGoodAfterTime()
	od.decodeFAParams()
	od.decodeModelCode()
	od.decodeGoodTillDate()
	od.decodeRule80A()
	od.decodePercentOffset()
	od.decodeSettlingFirm()
	od.decodeShortSaleParams()
	od.decodeBoxOrderParams()
	od.decodePegToStkOrVolOrderParams()
	od.decodeDisplaySize()
	od.decodeSweepToFill()
	od.decodeAllOrNone()
	od.decodeMinQty()
	od.decodeOcaType()
	od.decodeTriggerMethod()
	od.decodeVolOrderParams(false)
	od.decodeTrailParams()
	od.decodeComboLegs()
	od.decodeSmartComboRoutingParams()
	od.decodeScaleOrderParams()
	od.decodeHedgeParams()
	od.decodeClearingParams()
	od.decodeNotHeld()
	od.decodeDeltaNeutral()
	od.decodeAlgoParams()
	od.decodeSolicited()
	od.decodeOrderStatus()
	od.decodeVolRandomizeFlags()
	od.decodePegToBenchParams()
	od.decodeConditions()
	od.decodeStopPriceAndLmtPriceOffset()
	od.decodeCashQty()
	od.decodeDontUseAutoPriceForHedge()
	od.decodeIsOmsContainer()
	od.decodeAutoCancelDate()
	od.decodeFilledQuantity()
	od.decodeRefFuturesConID()
	od.decodeAutoCancelParent(MinClientVer)
	od.decodeShareholder()
	od.decodeImbalanceOnly(MinClientVer)
	od.decodeRouteMarketableToBbo()
	od.decodeParentPermID()
	od.decodeCompletedTime()
	od.decodeCompletedStatus()
	od.decodePegBestPegMidOrderAttributes()
	od.decodeCustomerAccount()
	od.decodeProfessionalCustomer()
	od.decodeSubmitter()

	return con, ord, st
}

func (od *orderDecoder) decodeOrderID() {
	od.order.OrderID = od.d.Int()
}

func (od *orderDecoder) decodeContractFields() {
	od.contract.ConID = od.d.Int()
	od.contract.Symbol = od.d.String()
	od.contract.SecType = od.d.String()
	od.contract.LastTradeDateOrContractMonth = od.d.String()
	od.contract.Strike = od.d.FloatZero()
	od.contract.Right = od.d.String()
	if od.version >= 32 {
		od.contract.Multiplier = od.d.String()
	}
	od.contract.Exchange = od.d.String()
	od.contract.Currency = od.d.String()
	od.contract.LocalSymbol = od.d.String()
	if od.version >= 32 {
		od.contract.TradingClass = od.d.String()
	}
}

func (od *orderDecoder) decodeAction() {
	od.order.Action = od.d.String()
}

func (od *orderDecoder) decodeTotalQuantity() {
	od.order.TotalQuantity = od.d.Decimal()
}

func (od *orderDecoder) decodeOrderType() {
	od.order.OrderType = od.d.String()
}

func (od *orderDecoder) decodeLmtPrice() {
	if od.version < 29 {
		od.order.LmtPrice = od.d.FloatZero()
	} else {
		od.order.LmtPrice = od.d.Float()
	}
}

func (od *orderDecoder) decodeAuxPrice() {
	if od.version < 30 {
		od.order.AuxPrice = od.d.FloatZero()
	} else {
		od.order.AuxPrice = od.d.Float()
	}
}

func (od *orderDecoder) decodeTIF() {
	od.order.Tif = od.d.String()
}

func (od *orderDecoder) decodeOcaGroup() {
	od.order.OCAGroup = od.d.String()
}

func (od *orderDecoder) decodeAccount() {
	od.order.Account = od.d.String()
}

func (od *orderDecoder) decodeOpenClose() {
	od.order.OpenClose = od.d.String()
}

func (od *orderDecoder) decodeOrigin() {
	od.order.Origin = od.d.Int()
}

func (od *orderDecoder) decodeOrderRef() {
	od.order.OrderRef = od.d.String()
}

func (od *orderDecoder) decodeClientID() {
	od.order.ClientID = od.d.Int()
}

// decodePermID reads permId. MIN_SERVER_VER_PERM_ID_AS_LONG (191) only
// widens the field on Java/C# clients (int32 -> int64); the wire format
// (a NUL-delimited ASCII decimal string) is unchanged and Go's int is
// already 64-bit, so no gate is needed here.
func (od *orderDecoder) decodePermID() {
	od.order.PermID = od.d.Int()
}

func (od *orderDecoder) decodeOutsideRth() {
	od.order.OutsideRTH = od.d.Bool()
}

func (od *orderDecoder) decodeHidden() {
	od.order.Hidden = od.d.Bool()
}

func (od *orderDecoder) decodeDiscretionaryAmt() {
	od.order.DiscretionaryAmt = od.d.FloatZero()
}

func (od *orderDecoder) decodeGoodAfterTime() {
	od.order.GoodAfterTime = od.d.String()
}

func (od *orderDecoder) skipSharesAllocation() {
	_ = od.d.String() // deprecated sharesAllocation
}

func (od *orderDecoder) decodeFAParams() {
	od.order.FAGroup = od.d.String()
	od.order.FAMethod = od.d.String()
	od.order.FAPercentage = od.d.String()
	if od.serverVersion < MinServerVerFAProfileDesupport {
		_ = od.d.String() // deprecated faProfile
	}
}

func (od *orderDecoder) decodeModelCode() {
	if od.serverVersion >= MinServerVerModelsSupport {
		od.order.ModelCode = od.d.String()
	}
}

func (od *orderDecoder) decodeGoodTillDate() {
	od.order.GoodTillDate = od.d.String()
}

func (od *orderDecoder) decodeRule80A() {
	od.order.Rule80A = od.d.String()
}

func (od *orderDecoder) decodePercentOffset() {
	od.order.PercentOffset = od.d.Float()
}

func (od *orderDecoder) decodeSettlingFirm() {
	od.order.SettlingFirm = od.d.String()
}

func (od *orderDecoder) decodeShortSaleParams() {
	od.order.ShortSaleSlot = od.d.Int()
	od.order.DesignatedLocation = od.d.String()
	// The official decoder skips one field when serverVersion == 51
	// (SSHORTX_OLD); unreachable here because IBGO's floor is v100.
	if od.version >= 23 {
		od.order.ExemptCode = od.d.Int()
	}
}

func (od *orderDecoder) decodeAuctionStrategy() {
	od.order.AuctionStrategy = od.d.Int()
}

func (od *orderDecoder) decodeBoxOrderParams() {
	od.order.StartingPrice = od.d.Float()
	od.order.StockRefPrice = od.d.Float()
	od.order.Delta = od.d.Float()
}

func (od *orderDecoder) decodePegToStkOrVolOrderParams() {
	od.order.StockRangeLower = od.d.Float()
	od.order.StockRangeUpper = od.d.Float()
}

func (od *orderDecoder) decodeDisplaySize() {
	od.order.DisplaySize = od.d.IntUnset()
}

func (od *orderDecoder) decodeBlockOrder() {
	od.order.BlockOrder = od.d.Bool()
}

func (od *orderDecoder) decodeSweepToFill() {
	od.order.SweepToFill = od.d.Bool()
}

func (od *orderDecoder) decodeAllOrNone() {
	od.order.AllOrNone = od.d.Bool()
}

func (od *orderDecoder) decodeMinQty() {
	od.order.MinQty = od.d.IntUnset()
}

func (od *orderDecoder) decodeOcaType() {
	od.order.OCAType = od.d.Int()
}

func (od *orderDecoder) skipETradeOnly() {
	_ = od.d.Bool() // deprecated
}

func (od *orderDecoder) skipFirmQuoteOnly() {
	_ = od.d.Bool() // deprecated
}

func (od *orderDecoder) skipNbboPriceCap() {
	_ = od.d.Float() // deprecated
}

func (od *orderDecoder) decodeParentID() {
	od.order.ParentID = od.d.Int()
}

func (od *orderDecoder) decodeTriggerMethod() {
	od.order.TriggerMethod = od.d.Int()
}

func (od *orderDecoder) decodeVolOrderParams(readOpenOrderAttribs bool) {
	od.order.Volatility = od.d.Float()
	od.order.VolatilityType = od.d.Int()
	od.order.DeltaNeutralOrderType = od.d.String()
	od.order.DeltaNeutralAuxPrice = od.d.Float()

	if od.version >= 27 && od.order.DeltaNeutralOrderType != "" {
		od.order.DeltaNeutralConID = od.d.Int()
		if readOpenOrderAttribs {
			od.order.DeltaNeutralSettlingFirm = od.d.String()
			od.order.DeltaNeutralClearingAccount = od.d.String()
			od.order.DeltaNeutralClearingIntent = od.d.String()
		}
	}

	if od.version >= 31 && od.order.DeltaNeutralOrderType != "" {
		if readOpenOrderAttribs {
			od.order.DeltaNeutralOpenClose = od.d.String()
		}
		od.order.DeltaNeutralShortSale = od.d.Bool()
		od.order.DeltaNeutralShortSaleSlot = od.d.Int()
		od.order.DeltaNeutralDesignatedLocation = od.d.String()
	}

	od.order.ContinuousUpdate = od.d.Bool()
	od.order.ReferencePriceType = od.d.Int()
}

func (od *orderDecoder) decodeTrailParams() {
	od.order.TrailStopPrice = od.d.Float()
	if od.version >= 30 {
		od.order.TrailingPercent = od.d.Float()
	}
}

func (od *orderDecoder) decodeBasisPoints() {
	od.order.BasisPoints = od.d.Float()
	od.order.BasisPointsType = od.d.IntUnset()
}

func (od *orderDecoder) decodeComboLegs() {
	od.contract.ComboLegsDescrip = od.d.String()

	if od.version >= 29 {
		comboLegsCount := od.d.Int()
		if comboLegsCount > 0 {
			od.contract.ComboLegs = make([]contract.ComboLeg, 0, comboLegsCount)
			for i := 0; i < comboLegsCount; i++ {
				od.contract.ComboLegs = append(od.contract.ComboLegs, contract.ComboLeg{
					ConID:              od.d.Int(),
					Ratio:              od.d.Int(),
					Action:             od.d.String(),
					Exchange:           od.d.String(),
					OpenClose:          od.d.Int(),
					ShortSaleSlot:      od.d.Int(),
					DesignatedLocation: od.d.String(),
					ExemptCode:         od.d.Int(),
				})
			}
		}

		orderComboLegsCount := od.d.Int()
		if orderComboLegsCount > 0 {
			od.order.OrderComboLegs = make([]order.OrderComboLeg, 0, orderComboLegsCount)
			for i := 0; i < orderComboLegsCount; i++ {
				od.order.OrderComboLegs = append(od.order.OrderComboLegs, order.OrderComboLeg{
					Price: od.d.Float(),
				})
			}
		}
	}
}

func (od *orderDecoder) decodeSmartComboRoutingParams() {
	if od.version >= 26 {
		count := od.d.Int()
		if count > 0 {
			od.order.SmartComboRoutingParams = make([]order.TagValue, 0, count)
			for i := 0; i < count; i++ {
				od.order.SmartComboRoutingParams = append(od.order.SmartComboRoutingParams, order.TagValue{
					Tag:   od.d.String(),
					Value: od.d.String(),
				})
			}
		}
	}
}

func (od *orderDecoder) decodeScaleOrderParams() {
	if od.version >= 20 {
		od.order.ScaleInitLevelSize = od.d.IntUnset()
		od.order.ScaleSubsLevelSize = od.d.IntUnset()
	} else {
		_ = od.d.IntUnset() // notSuppScaleNumComponents
		od.order.ScaleInitLevelSize = od.d.IntUnset()
	}

	od.order.ScalePriceIncrement = od.d.Float()

	if od.version >= 28 &&
		od.order.ScalePriceIncrement != math.MaxFloat64 &&
		od.order.ScalePriceIncrement > 0.0 {
		od.order.ScalePriceAdjustValue = od.d.Float()
		od.order.ScalePriceAdjustInterval = od.d.IntUnset()
		od.order.ScaleProfitOffset = od.d.Float()
		od.order.ScaleAutoReset = od.d.Bool()
		od.order.ScaleInitPosition = od.d.IntUnset()
		od.order.ScaleInitFillQty = od.d.IntUnset()
		od.order.ScaleRandomPercent = od.d.Bool()
	}
}

func (od *orderDecoder) decodeHedgeParams() {
	if od.version >= 24 {
		od.order.HedgeType = od.d.String()
		if od.order.HedgeType != "" {
			od.order.HedgeParam = od.d.String()
		}
	}
}

func (od *orderDecoder) decodeOptOutSmartRouting() {
	if od.version >= 25 {
		od.order.OptOutSmartRouting = od.d.Bool()
	}
}

func (od *orderDecoder) decodeClearingParams() {
	od.order.ClearingAccount = od.d.String()
	od.order.ClearingIntent = od.d.String()
}

func (od *orderDecoder) decodeNotHeld() {
	if od.version >= 22 {
		od.order.NotHeld = od.d.Bool()
	}
}

func (od *orderDecoder) decodeDeltaNeutral() {
	if od.version >= 20 {
		if od.d.Bool() { // deltaNeutralContract present
			od.contract.DeltaNeutralContract = &contract.DeltaNeutralContract{
				ConID: od.d.Int(),
				Delta: od.d.FloatZero(),
				Price: od.d.FloatZero(),
			}
		}
	}
}

func (od *orderDecoder) decodeAlgoParams() {
	if od.version >= 21 {
		od.order.AlgoStrategy = od.d.String()
		if od.order.AlgoStrategy != "" {
			count := od.d.Int()
			if count > 0 {
				od.order.AlgoParams = make([]order.TagValue, 0, count)
				for i := 0; i < count; i++ {
					od.order.AlgoParams = append(od.order.AlgoParams, order.TagValue{
						Tag:   od.d.String(),
						Value: od.d.String(),
					})
				}
			}
		}
	}
}

func (od *orderDecoder) decodeSolicited() {
	if od.version >= 33 {
		od.order.Solicited = od.d.Bool()
	}
}

func (od *orderDecoder) decodeWhatIfInfoAndCommissionAndFees() {
	od.order.WhatIf = od.d.Bool()
	od.state.Status = od.d.String()

	if od.serverVersion >= MinServerVerWhatIfExtFields {
		od.state.InitMarginBefore = od.d.String()
		od.state.MaintMarginBefore = od.d.String()
		od.state.EquityWithLoanBefore = od.d.String()
		od.state.InitMarginChange = od.d.String()
		od.state.MaintMarginChange = od.d.String()
		od.state.EquityWithLoanChange = od.d.String()
	}

	od.state.InitMarginAfter = od.d.String()
	od.state.MaintMarginAfter = od.d.String()
	od.state.EquityWithLoanAfter = od.d.String()

	od.state.CommissionAndFees = od.d.Float()
	od.state.MinCommissionAndFees = od.d.Float()
	od.state.MaxCommissionAndFees = od.d.Float()
	od.state.CommissionAndFeesCurrency = od.d.String()

	if od.serverVersion >= MinServerVerFullOrderPreview {
		od.state.MarginCurrency = od.d.String()
		od.state.InitMarginBeforeOutsideRTH = od.d.Float()
		od.state.MaintMarginBeforeOutsideRTH = od.d.Float()
		od.state.EquityWithLoanBeforeOutsideRTH = od.d.Float()
		od.state.InitMarginChangeOutsideRTH = od.d.Float()
		od.state.MaintMarginChangeOutsideRTH = od.d.Float()
		od.state.EquityWithLoanChangeOutsideRTH = od.d.Float()
		od.state.InitMarginAfterOutsideRTH = od.d.Float()
		od.state.MaintMarginAfterOutsideRTH = od.d.Float()
		od.state.EquityWithLoanAfterOutsideRTH = od.d.Float()
		od.state.SuggestedSize = od.d.Decimal()
		od.state.RejectReason = od.d.String()

		accountsCount := od.d.Int()
		if accountsCount > 0 {
			od.state.OrderAllocations = make([]order.OrderAllocation, 0, accountsCount)
			for i := 0; i < accountsCount; i++ {
				od.state.OrderAllocations = append(od.state.OrderAllocations, order.OrderAllocation{
					Account:         od.d.String(),
					Position:        od.d.Decimal(),
					PositionDesired: od.d.Decimal(),
					PositionAfter:   od.d.Decimal(),
					DesiredAllocQty: od.d.Decimal(),
					AllowedAllocQty: od.d.Decimal(),
					IsMonetary:      od.d.Bool(),
				})
			}
		}
	}

	od.state.WarningText = od.d.String()
}

func (od *orderDecoder) decodeVolRandomizeFlags() {
	if od.version >= 34 {
		od.order.RandomizeSize = od.d.Bool()
		od.order.RandomizePrice = od.d.Bool()
	}
}

// isPegBenchOrder mirrors the official utils.isPegBenchOrder.
func isPegBenchOrder(orderType string) bool {
	return orderType == "PEG BENCH" || orderType == "PEGBENCH"
}

// isPegBestOrder mirrors the official utils.isPegBestOrder.
func isPegBestOrder(orderType string) bool {
	return orderType == "PEG BEST" || orderType == "PEGBEST"
}

// isPegMidOrder mirrors the official utils.isPegMidOrder.
func isPegMidOrder(orderType string) bool {
	return orderType == "PEG MID" || orderType == "PEGMID"
}

func (od *orderDecoder) decodePegToBenchParams() {
	if od.serverVersion >= MinServerVerPeggedToBenchmark {
		if isPegBenchOrder(od.order.OrderType) {
			od.order.ReferenceContractID = od.d.Int()
			od.order.IsPeggedChangeAmountDecrease = od.d.Bool()
			od.order.PeggedChangeAmount = od.d.FloatZero()
			od.order.ReferenceChangeAmount = od.d.FloatZero()
			od.order.ReferenceExchangeID = od.d.String()
		}
	}
}

func (od *orderDecoder) decodeConditions() {
	if od.serverVersion >= MinServerVerPeggedToBenchmark {
		conditionsSize := od.d.Int()
		if conditionsSize > 0 {
			od.order.Conditions = make([]order.OrderConditioner, 0, conditionsSize)
			for i := 0; i < conditionsSize; i++ {
				condType := order.ConditionType(od.d.Int())
				if cond, ok := od.decodeCondition(condType); ok {
					od.order.Conditions = append(od.order.Conditions, cond)
				}
			}

			od.order.ConditionsIgnoreRth = od.d.Bool()
			od.order.ConditionsCancelOrder = od.d.Bool()
		}
	}
}

// decodeCondition decodes one condition body. All conditions begin with
// the conjunction connector ("a"/"o"); operator conditions add isMore and
// a value string; contract conditions add conId and exchange.
func (od *orderDecoder) decodeCondition(condType order.ConditionType) (order.OrderConditioner, bool) {
	conj := order.Conjunction(od.d.String())

	switch condType {
	case order.ConditionTypePrice:
		c := order.PriceCondition{Conj: conj}
		c.IsMore = od.d.Bool()
		c.Price = od.d.FloatZero()
		c.ConID = od.d.Int()
		c.Exchange = od.d.String()
		c.TriggerMethod = od.d.Int()
		return c, true

	case order.ConditionTypeTime:
		c := order.TimeCondition{Conj: conj}
		c.IsMore = od.d.Bool()
		c.Time = od.d.String()
		return c, true

	case order.ConditionTypeMargin:
		c := order.MarginCondition{Conj: conj}
		c.IsMore = od.d.Bool()
		c.Percent = od.d.FloatZero()
		return c, true

	case order.ConditionTypeExecution:
		c := order.ExecutionCondition{Conj: conj}
		c.SecType = od.d.String()
		c.Exchange = od.d.String()
		c.Symbol = od.d.String()
		return c, true

	case order.ConditionTypeVolume:
		c := order.VolumeCondition{Conj: conj}
		c.IsMore = od.d.Bool()
		c.Volume = od.d.Int()
		c.ConID = od.d.Int()
		c.Exchange = od.d.String()
		return c, true

	case order.ConditionTypePercentChange:
		c := order.PercentChangeCondition{Conj: conj}
		c.IsMore = od.d.Bool()
		c.ChangePercent = od.d.FloatZero()
		c.ConID = od.d.Int()
		c.Exchange = od.d.String()
		return c, true

	default:
		return nil, false
	}
}

func (od *orderDecoder) decodeAdjustedOrderParams() {
	if od.serverVersion >= MinServerVerPeggedToBenchmark {
		od.order.AdjustedOrderType = od.d.String()
		od.order.TriggerPrice = od.d.FloatZero()
		od.decodeStopPriceAndLmtPriceOffset()
		od.order.AdjustedStopPrice = od.d.FloatZero()
		od.order.AdjustedStopLimitPrice = od.d.FloatZero()
		od.order.AdjustedTrailingAmount = od.d.FloatZero()
		od.order.AdjustableTrailingUnit = od.d.Int()
	}
}

func (od *orderDecoder) decodeSoftDollarTier() {
	if od.serverVersion >= MinServerVerSoftDollarTier {
		od.order.SoftDollarTier = order.SoftDollarTier{
			Name:        od.d.String(),
			Value:       od.d.String(),
			DisplayName: od.d.String(),
		}
	}
}

func (od *orderDecoder) decodeCashQty() {
	if od.serverVersion >= MinServerVerCashQty {
		od.order.CashQty = od.d.FloatZero()
	}
}

func (od *orderDecoder) decodeDontUseAutoPriceForHedge() {
	if od.serverVersion >= MinServerVerAutoPriceForHedge {
		od.order.DontUseAutoPriceForHedge = od.d.Bool()
	}
}

func (od *orderDecoder) decodeIsOmsContainer() {
	if od.serverVersion >= MinServerVerOrderContainer {
		od.order.IsOmsContainer = od.d.Bool()
	}
}

func (od *orderDecoder) decodeDiscretionaryUpToLimitPrice() {
	if od.serverVersion >= MinServerVerDPegOrders {
		od.order.DiscretionaryUpToLimitPrice = od.d.Bool()
	}
}

func (od *orderDecoder) decodeUsePriceMgmtAlgo() {
	if od.serverVersion >= MinServerVerPriceMgmtAlgo {
		od.order.UsePriceMgmtAlgo = od.d.Bool()
	}
}

func (od *orderDecoder) decodeDuration() {
	if od.serverVersion >= MinServerVerDuration {
		od.order.Duration = od.d.IntUnset()
	}
}

func (od *orderDecoder) decodePostToAts() {
	if od.serverVersion >= MinServerVerPostToAts {
		od.order.PostToAts = od.d.IntUnset()
	}
}

func (od *orderDecoder) decodeAutoCancelParent(minVersion int) {
	if od.serverVersion >= minVersion {
		od.order.AutoCancelParent = od.d.Bool()
	}
}

func (od *orderDecoder) decodePegBestPegMidOrderAttributes() {
	if od.serverVersion >= MinServerVerPegBestPegMidOffsets {
		od.order.MinTradeQty = od.d.IntUnset()
		od.order.MinCompeteSize = od.d.IntUnset()
		od.order.CompeteAgainstBestOffset = od.d.Float()
		od.order.MidOffsetAtWhole = od.d.Float()
		od.order.MidOffsetAtHalf = od.d.Float()
	}
}

func (od *orderDecoder) decodeCustomerAccount() {
	if od.serverVersion >= MinServerVerCustomerAccount {
		od.order.CustomerAccount = od.d.String()
	}
}

func (od *orderDecoder) decodeProfessionalCustomer() {
	if od.serverVersion >= MinServerVerProfessionalCustomer {
		od.order.ProfessionalCustomer = od.d.Bool()
	}
}

func (od *orderDecoder) decodeBondAccruedInterest() {
	if od.serverVersion >= MinServerVerBondAccruedInterest {
		od.order.BondAccruedInterest = od.d.String()
	}
}

func (od *orderDecoder) decodeIncludeOvernight() {
	if od.serverVersion >= MinServerVerIncludeOvernight {
		od.order.IncludeOvernight = od.d.Bool()
	}
}

func (od *orderDecoder) decodeCMETaggingFields() {
	if od.serverVersion >= MinServerVerCmeTaggingInOpenOrd {
		od.order.ExtOperator = od.d.String()
		od.order.ManualOrderIndicator = od.d.IntUnset()
	}
}

func (od *orderDecoder) decodeSubmitter() {
	if od.serverVersion >= MinServerVerSubmitter {
		od.order.Submitter = od.d.String()
	}
}

func (od *orderDecoder) decodeOrderStatus() {
	od.state.Status = od.d.String()
}

func (od *orderDecoder) decodeStopPriceAndLmtPriceOffset() {
	od.order.TrailStopPrice = od.d.FloatZero()
	od.order.LmtPriceOffset = od.d.FloatZero()
}

func (od *orderDecoder) decodeAutoCancelDate() {
	od.order.AutoCancelDate = od.d.String()
}

func (od *orderDecoder) decodeFilledQuantity() {
	od.order.FilledQuantity = od.d.Decimal()
}

func (od *orderDecoder) decodeRefFuturesConID() {
	od.order.RefFuturesConID = od.d.Int()
}

func (od *orderDecoder) decodeShareholder() {
	od.order.Shareholder = od.d.String()
}

func (od *orderDecoder) decodeImbalanceOnly(minVersion int) {
	if od.serverVersion >= minVersion {
		od.order.ImbalanceOnly = od.d.Bool()
	}
}

func (od *orderDecoder) decodeRouteMarketableToBbo() {
	od.order.RouteMarketableToBbo = od.d.Bool()
}

func (od *orderDecoder) decodeParentPermID() {
	od.order.ParentPermID = od.d.Int64()
}

func (od *orderDecoder) decodeCompletedTime() {
	od.state.CompletedTime = od.d.String()
}

func (od *orderDecoder) decodeCompletedStatus() {
	od.state.CompletedStatus = od.d.String()
}
