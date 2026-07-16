package dispatcher

import (
	"math"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// This file ports the ORDERS-family incoming protobuf decoders: decoder.py
// processOrderStatusMsgProtoBuf, processOpenOrderMsgProtoBuf,
// processOpenOrdersEndMsgProtoBuf, processCompletedOrderMsgProtoBuf and
// processCompletedOrdersEndMsgProtoBuf, plus the decodeContract /
// decodeOrder / decodeOrderState helpers from decoder_utils.py.
//
// Absent-field conventions: a proto3 optional field the server did not set
// maps to the same value the legacy NUL-delimited decoder produces for an
// empty wire field (so events are indistinguishable between the two paths):
// order.UnsetFloat for fields the legacy orderDecoder reads with d.Float(),
// order.UnsetInt for d.IntUnset() fields, -1 for exemptCode (the official
// default), and plain Go zero values everywhere else. These match the
// official Order()/OrderState() python defaults that decoder_utils leaves
// in place when HasField is false.

// handleOrderStatusProto mirrors decoder.py processOrderStatusMsgProtoBuf
// (IN 3, ORDER_STATUS). The legacy handler discards parentId and
// mktCapPrice; so does this one.
func (md *MessageDispatcher) handleOrderStatusProto(body []byte) {
	var msg protopb.OrderStatus
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal OrderStatus proto", "err", err)
		return
	}

	status := msg.GetStatus()
	evt := event.Order{
		Type:      classifyOrderStatus(status),
		OrderID:   int(msg.GetOrderId()),
		ClientID:  int(msg.GetClientId()),
		PermID:    int(msg.GetPermId()),
		Status:    status,
		Filled:    decimal.Decimal(msg.GetFilled()),    // absent -> Unset ("")
		Remaining: decimal.Decimal(msg.GetRemaining()), // absent -> Unset ("")
		WhyHeld:   msg.GetWhyHeld(),
		Timestamp: time.Now(),
	}
	// The legacy handler reads these with dec.Float(): empty -> UnsetFloat.
	evt.AvgFillPrice = protoFloat(msg.AvgFillPrice)
	evt.LastFillPrice = protoFloat(msg.LastFillPrice)

	send(md.ctx, md.ch.Orders, evt)
}

// handleOpenOrderProto mirrors decoder.py processOpenOrderMsgProtoBuf
// (IN 5, OPEN_ORDER): the official handler returns early (delivering
// nothing) when the contract, order, or orderState sub-message is absent.
func (md *MessageDispatcher) handleOpenOrderProto(body []byte) {
	var msg protopb.OpenOrder
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal OpenOrder proto", "err", err)
		return
	}
	if msg.GetContract() == nil || msg.GetOrder() == nil || msg.GetOrderState() == nil {
		return
	}

	con := decodeContractProto(msg.GetContract())
	ord := decodeOrderProto(int(msg.GetOrderId()), msg.GetContract(), msg.GetOrder())
	st := decodeOrderStateProto(msg.GetOrderState())

	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeOpened,
		OrderID:   ord.OrderID,
		ClientID:  ord.ClientID,
		PermID:    ord.PermID,
		Status:    st.Status,
		Timestamp: time.Now(),
		Contract:  &con,
		Order:     &ord,
		State:     &st,
	})
}

// handleOpenOrderEndProto mirrors decoder.py processOpenOrdersEndMsgProtoBuf
// (IN 53, OPEN_ORDER_END): the message carries no fields.
func (md *MessageDispatcher) handleOpenOrderEndProto(body []byte) {
	var msg protopb.OpenOrdersEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal OpenOrdersEnd proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Orders, event.Order{
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleCompletedOrderProto mirrors decoder.py
// processCompletedOrderMsgProtoBuf (IN 101, COMPLETED_ORDER). Completed
// orders carry no top-level orderId (the official decoder passes
// UNSET_INTEGER, which decodeOrder ignores).
func (md *MessageDispatcher) handleCompletedOrderProto(body []byte) {
	var msg protopb.CompletedOrder
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal CompletedOrder proto", "err", err)
		return
	}
	if msg.GetContract() == nil || msg.GetOrder() == nil || msg.GetOrderState() == nil {
		return
	}

	con := decodeContractProto(msg.GetContract())
	ord := decodeOrderProto(0, msg.GetContract(), msg.GetOrder())
	st := decodeOrderStateProto(msg.GetOrderState())

	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeCompleted,
		OrderID:   ord.OrderID,
		ClientID:  ord.ClientID,
		PermID:    ord.PermID,
		Status:    st.Status,
		Timestamp: time.Now(),
		Contract:  &con,
		Order:     &ord,
		State:     &st,
	})
}

// handleCompletedOrdersEndProto mirrors decoder.py
// processCompletedOrdersEndMsgProtoBuf (IN 102, COMPLETED_ORDERS_END).
func (md *MessageDispatcher) handleCompletedOrdersEndProto(body []byte) {
	var msg protopb.CompletedOrdersEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal CompletedOrdersEnd proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeCompleted,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// ---------------------------------------------------------------------------
// decoder_utils.py ports
// ---------------------------------------------------------------------------

// protoFloat maps an optional proto double to the legacy d.Float()
// convention: absent -> UnsetFloat (math.MaxFloat64).
func protoFloat(f *float64) float64 {
	if f == nil {
		return order.UnsetFloat
	}
	return *f
}

// protoIntUnset maps an optional proto int32 to the legacy d.IntUnset()
// convention: absent -> UnsetInt (math.MaxInt32).
func protoIntUnset(v *int32) int {
	if v == nil {
		return order.UnsetInt
	}
	return int(*v)
}

// floatMaxString mirrors ibapi.utils.floatMaxString: fixed 8-decimal
// formatting with trailing zeros (and a trailing point) stripped. Used for
// the contract multiplier, which the proto carries as a double but the
// legacy path carries as a string.
func floatMaxString(v float64) string {
	if v == math.MaxFloat64 {
		return ""
	}
	s := strconv.FormatFloat(v, 'f', 8, 64)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}

// marginString formats a proto margin double as the string IBGO's
// OrderState carries (the legacy wire delivers these fields as strings;
// decoder_utils.decodeOrderState converts via decimalMaxString). Absent
// fields stay "".
func marginString(f *float64) string {
	if f == nil {
		return ""
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

// decodeContractProto mirrors decoder_utils.decodeContract for the
// order-flow messages (openOrder/completedOrder).
func decodeContractProto(cp *protopb.Contract) contract.Contract {
	var con contract.Contract
	con.ConID = int(cp.GetConId())
	con.Symbol = cp.GetSymbol()
	con.SecType = cp.GetSecType()
	con.LastTradeDateOrContractMonth = cp.GetLastTradeDateOrContractMonth()
	con.Strike = cp.GetStrike() // legacy FloatZero: absent -> 0
	con.Right = cp.GetRight()
	if cp.Multiplier != nil {
		con.Multiplier = floatMaxString(cp.GetMultiplier())
	}
	con.Exchange = cp.GetExchange()
	con.Currency = cp.GetCurrency()
	con.LocalSymbol = cp.GetLocalSymbol()
	con.TradingClass = cp.GetTradingClass()
	con.ComboLegsDescrip = cp.GetComboLegsDescrip()
	con.PrimaryExchange = cp.GetPrimaryExch()
	con.IssuerID = cp.GetIssuerId()
	con.Description = cp.GetDescription()

	if legs := cp.GetComboLegs(); len(legs) > 0 {
		con.ComboLegs = make([]contract.ComboLeg, 0, len(legs))
		for _, lp := range legs {
			con.ComboLegs = append(con.ComboLegs, contract.ComboLeg{
				ConID:              int(lp.GetConId()),
				Ratio:              int(lp.GetRatio()),
				Action:             lp.GetAction(),
				Exchange:           lp.GetExchange(),
				OpenClose:          int(lp.GetOpenClose()),
				ShortSaleSlot:      int(lp.GetShortSalesSlot()),
				DesignatedLocation: lp.GetDesignatedLocation(),
				ExemptCode:         int(lp.GetExemptCode()),
			})
		}
	}

	if dnc := cp.GetDeltaNeutralContract(); dnc != nil {
		con.DeltaNeutralContract = &contract.DeltaNeutralContract{
			ConID: int(dnc.GetConId()),
			Delta: dnc.GetDelta(), // legacy FloatZero: absent -> 0
			Price: dnc.GetPrice(),
		}
	}

	return con
}

// decodeOrderProto mirrors decoder_utils.decodeOrder. orderID is the
// message-level orderId (openOrder); pass 0 for completedOrder, whose
// official decoder passes UNSET_INTEGER (ignored) and leaves the python
// default 0 in place.
func decodeOrderProto(orderID int, cp *protopb.Contract, op *protopb.Order) order.Order {
	var ord order.Order

	// Absent-field sentinels, matching what the legacy orderDecoder
	// produces for empty wire fields (see file header).
	ord.LmtPrice = order.UnsetFloat
	ord.AuxPrice = order.UnsetFloat
	ord.PercentOffset = order.UnsetFloat
	ord.TrailStopPrice = order.UnsetFloat
	ord.TrailingPercent = order.UnsetFloat
	ord.StartingPrice = order.UnsetFloat
	ord.StockRefPrice = order.UnsetFloat
	ord.Delta = order.UnsetFloat
	ord.StockRangeLower = order.UnsetFloat
	ord.StockRangeUpper = order.UnsetFloat
	ord.Volatility = order.UnsetFloat
	ord.DeltaNeutralAuxPrice = order.UnsetFloat
	ord.BasisPoints = order.UnsetFloat
	ord.ScalePriceIncrement = order.UnsetFloat
	ord.ScalePriceAdjustValue = order.UnsetFloat
	ord.ScaleProfitOffset = order.UnsetFloat
	ord.CompeteAgainstBestOffset = order.UnsetFloat
	ord.MidOffsetAtWhole = order.UnsetFloat
	ord.MidOffsetAtHalf = order.UnsetFloat
	ord.DisplaySize = order.UnsetInt
	ord.MinQty = order.UnsetInt
	ord.BasisPointsType = order.UnsetInt
	ord.ScaleInitLevelSize = order.UnsetInt
	ord.ScaleSubsLevelSize = order.UnsetInt
	ord.ScalePriceAdjustInterval = order.UnsetInt
	ord.ScaleInitPosition = order.UnsetInt
	ord.ScaleInitFillQty = order.UnsetInt
	ord.Duration = order.UnsetInt
	ord.PostToAts = order.UnsetInt
	ord.MinTradeQty = order.UnsetInt
	ord.MinCompeteSize = order.UnsetInt
	ord.ManualOrderIndicator = order.UnsetInt
	ord.ExemptCode = -1

	ord.OrderID = orderID
	if op.OrderId != nil {
		ord.OrderID = int(op.GetOrderId())
	}
	ord.Action = op.GetAction()
	if op.TotalQuantity != nil {
		ord.TotalQuantity = decimal.Decimal(op.GetTotalQuantity())
	}
	ord.OrderType = op.GetOrderType()
	if op.LmtPrice != nil {
		ord.LmtPrice = op.GetLmtPrice()
	}
	if op.AuxPrice != nil {
		ord.AuxPrice = op.GetAuxPrice()
	}
	ord.Tif = op.GetTif()
	ord.OCAGroup = op.GetOcaGroup()
	ord.Account = op.GetAccount()
	ord.OpenClose = op.GetOpenClose()
	ord.Origin = int(op.GetOrigin())
	ord.OrderRef = op.GetOrderRef()
	ord.ClientID = int(op.GetClientId())
	ord.PermID = int(op.GetPermId())
	ord.OutsideRTH = op.GetOutsideRth()
	ord.Hidden = op.GetHidden()
	ord.DiscretionaryAmt = op.GetDiscretionaryAmt() // legacy FloatZero
	ord.GoodAfterTime = op.GetGoodAfterTime()
	ord.FAGroup = op.GetFaGroup()
	ord.FAMethod = op.GetFaMethod()
	ord.FAPercentage = op.GetFaPercentage()
	ord.ModelCode = op.GetModelCode()
	ord.GoodTillDate = op.GetGoodTillDate()
	ord.Rule80A = op.GetRule80A()
	if op.PercentOffset != nil {
		ord.PercentOffset = op.GetPercentOffset()
	}
	ord.SettlingFirm = op.GetSettlingFirm()
	ord.ShortSaleSlot = int(op.GetShortSaleSlot())
	ord.DesignatedLocation = op.GetDesignatedLocation()
	if op.ExemptCode != nil {
		ord.ExemptCode = int(op.GetExemptCode())
	}
	if op.StartingPrice != nil {
		ord.StartingPrice = op.GetStartingPrice()
	}
	if op.StockRefPrice != nil {
		ord.StockRefPrice = op.GetStockRefPrice()
	}
	if op.Delta != nil {
		ord.Delta = op.GetDelta()
	}
	if op.StockRangeLower != nil {
		ord.StockRangeLower = op.GetStockRangeLower()
	}
	if op.StockRangeUpper != nil {
		ord.StockRangeUpper = op.GetStockRangeUpper()
	}
	if op.DisplaySize != nil {
		ord.DisplaySize = int(op.GetDisplaySize())
	}
	ord.BlockOrder = op.GetBlockOrder()
	ord.SweepToFill = op.GetSweepToFill()
	ord.AllOrNone = op.GetAllOrNone()
	if op.MinQty != nil {
		ord.MinQty = int(op.GetMinQty())
	}
	ord.OCAType = int(op.GetOcaType())
	ord.ParentID = int(op.GetParentId())
	ord.TriggerMethod = int(op.GetTriggerMethod())
	if op.Volatility != nil {
		ord.Volatility = op.GetVolatility()
	}
	ord.VolatilityType = int(op.GetVolatilityType())
	ord.DeltaNeutralOrderType = op.GetDeltaNeutralOrderType()
	if op.DeltaNeutralAuxPrice != nil {
		ord.DeltaNeutralAuxPrice = op.GetDeltaNeutralAuxPrice()
	}
	ord.DeltaNeutralConID = int(op.GetDeltaNeutralConId())
	ord.DeltaNeutralSettlingFirm = op.GetDeltaNeutralSettlingFirm()
	ord.DeltaNeutralClearingAccount = op.GetDeltaNeutralClearingAccount()
	ord.DeltaNeutralClearingIntent = op.GetDeltaNeutralClearingIntent()
	ord.DeltaNeutralOpenClose = op.GetDeltaNeutralOpenClose()
	ord.DeltaNeutralShortSale = op.GetDeltaNeutralShortSale()
	ord.DeltaNeutralShortSaleSlot = int(op.GetDeltaNeutralShortSaleSlot())
	ord.DeltaNeutralDesignatedLocation = op.GetDeltaNeutralDesignatedLocation()
	ord.ContinuousUpdate = op.GetContinuousUpdate()
	ord.ReferencePriceType = int(op.GetReferencePriceType())
	if op.TrailStopPrice != nil {
		ord.TrailStopPrice = op.GetTrailStopPrice()
	}
	if op.TrailingPercent != nil {
		ord.TrailingPercent = op.GetTrailingPercent()
	}

	// decodeOrderComboLegs: per-leg prices ride on the contract's combo
	// legs; a leg without perLegPrice yields UnsetFloat (legacy d.Float).
	if legs := cp.GetComboLegs(); len(legs) > 0 {
		ord.OrderComboLegs = make([]order.OrderComboLeg, 0, len(legs))
		for _, lp := range legs {
			ord.OrderComboLegs = append(ord.OrderComboLegs, order.OrderComboLeg{
				Price: protoFloat(lp.PerLegPrice),
			})
		}
	}

	ord.SmartComboRoutingParams = protoMapToTagValues(op.GetSmartComboRoutingParams())

	if op.ScaleInitLevelSize != nil {
		ord.ScaleInitLevelSize = int(op.GetScaleInitLevelSize())
	}
	if op.ScaleSubsLevelSize != nil {
		ord.ScaleSubsLevelSize = int(op.GetScaleSubsLevelSize())
	}
	if op.ScalePriceIncrement != nil {
		ord.ScalePriceIncrement = op.GetScalePriceIncrement()
	}
	if op.ScalePriceAdjustValue != nil {
		ord.ScalePriceAdjustValue = op.GetScalePriceAdjustValue()
	}
	if op.ScalePriceAdjustInterval != nil {
		ord.ScalePriceAdjustInterval = int(op.GetScalePriceAdjustInterval())
	}
	if op.ScaleProfitOffset != nil {
		ord.ScaleProfitOffset = op.GetScaleProfitOffset()
	}
	ord.ScaleAutoReset = op.GetScaleAutoReset()
	if op.ScaleInitPosition != nil {
		ord.ScaleInitPosition = int(op.GetScaleInitPosition())
	}
	if op.ScaleInitFillQty != nil {
		ord.ScaleInitFillQty = int(op.GetScaleInitFillQty())
	}
	ord.ScaleRandomPercent = op.GetScaleRandomPercent()
	ord.HedgeType = op.GetHedgeType()
	// decodeOrder guards hedgeParam on a non-empty hedgeType.
	if op.GetHedgeType() != "" {
		ord.HedgeParam = op.GetHedgeParam()
	}
	// decodeOrder guards hedgeMaxSize on HasField(hedgeType) AND
	// HasField(hedgeMaxSize) both being present (decoder_utils.py:220).
	if op.HedgeType != nil && op.HedgeMaxSize != nil {
		ord.HedgeMaxSize = int(op.GetHedgeMaxSize())
	}
	ord.OptOutSmartRouting = op.GetOptOutSmartRouting()
	ord.ClearingAccount = op.GetClearingAccount()
	ord.ClearingIntent = op.GetClearingIntent()
	ord.NotHeld = op.GetNotHeld()

	// decodeOrder reads algoParams only when algoStrategy is set.
	if op.GetAlgoStrategy() != "" {
		ord.AlgoStrategy = op.GetAlgoStrategy()
		ord.AlgoParams = protoMapToTagValues(op.GetAlgoParams())
	}

	ord.Solicited = op.GetSolicited()
	ord.WhatIf = op.GetWhatIf()
	ord.RandomizeSize = op.GetRandomizeSize()
	ord.RandomizePrice = op.GetRandomizePrice()
	ord.ReferenceContractID = int(op.GetReferenceContractId())
	ord.IsPeggedChangeAmountDecrease = op.GetIsPeggedChangeAmountDecrease()
	ord.PeggedChangeAmount = op.GetPeggedChangeAmount() // legacy FloatZero
	ord.ReferenceChangeAmount = op.GetReferenceChangeAmount()
	ord.ReferenceExchangeID = op.GetReferenceExchangeId()

	if conds := decodeConditionsProto(op.GetConditions()); len(conds) > 0 {
		ord.Conditions = conds
	}
	ord.ConditionsIgnoreRth = op.GetConditionsIgnoreRth()
	ord.ConditionsCancelOrder = op.GetConditionsCancelOrder()

	ord.AdjustedOrderType = op.GetAdjustedOrderType()
	ord.TriggerPrice = op.GetTriggerPrice() // legacy FloatZero
	ord.LmtPriceOffset = op.GetLmtPriceOffset()
	ord.AdjustedStopPrice = op.GetAdjustedStopPrice()
	ord.AdjustedStopLimitPrice = op.GetAdjustedStopLimitPrice()
	ord.AdjustedTrailingAmount = op.GetAdjustedTrailingAmount()
	ord.AdjustableTrailingUnit = int(op.GetAdjustableTrailingUnit())

	if tier := op.GetSoftDollarTier(); tier != nil {
		ord.SoftDollarTier = order.SoftDollarTier{
			Name:        tier.GetName(),
			Value:       tier.GetValue(),
			DisplayName: tier.GetDisplayName(),
		}
	}

	ord.CashQty = op.GetCashQty() // legacy FloatZero
	ord.Mifid2DecisionMaker = op.GetMifid2DecisionMaker()
	ord.Mifid2DecisionAlgo = op.GetMifid2DecisionAlgo()
	ord.Mifid2ExecutionTrader = op.GetMifid2ExecutionTrader()
	ord.Mifid2ExecutionAlgo = op.GetMifid2ExecutionAlgo()
	ord.DontUseAutoPriceForHedge = op.GetDontUseAutoPriceForHedge()
	ord.IsOmsContainer = op.GetIsOmsContainer()
	ord.DiscretionaryUpToLimitPrice = op.GetDiscretionaryUpToLimitPrice()
	// Tri-state int narrowed to the Go bool exactly as the legacy decoder
	// does (d.Bool(): non-zero -> true).
	ord.UsePriceMgmtAlgo = op.GetUsePriceMgmtAlgo() != 0
	if op.Duration != nil {
		ord.Duration = int(op.GetDuration())
	}
	if op.PostToAts != nil {
		ord.PostToAts = int(op.GetPostToAts())
	}
	ord.AutoCancelParent = op.GetAutoCancelParent()
	if op.MinTradeQty != nil {
		ord.MinTradeQty = int(op.GetMinTradeQty())
	}
	if op.MinCompeteSize != nil {
		ord.MinCompeteSize = int(op.GetMinCompeteSize())
	}
	if op.CompeteAgainstBestOffset != nil {
		ord.CompeteAgainstBestOffset = op.GetCompeteAgainstBestOffset()
	}
	if op.MidOffsetAtWhole != nil {
		ord.MidOffsetAtWhole = op.GetMidOffsetAtWhole()
	}
	if op.MidOffsetAtHalf != nil {
		ord.MidOffsetAtHalf = op.GetMidOffsetAtHalf()
	}
	ord.CustomerAccount = op.GetCustomerAccount()
	ord.ProfessionalCustomer = op.GetProfessionalCustomer()
	ord.BondAccruedInterest = op.GetBondAccruedInterest()
	ord.IncludeOvernight = op.GetIncludeOvernight()
	ord.ExtOperator = op.GetExtOperator()
	if op.ManualOrderIndicator != nil {
		ord.ManualOrderIndicator = int(op.GetManualOrderIndicator())
	}
	ord.Submitter = op.GetSubmitter()
	ord.ImbalanceOnly = op.GetImbalanceOnly()
	ord.AutoCancelDate = op.GetAutoCancelDate()
	if op.FilledQuantity != nil {
		ord.FilledQuantity = decimal.Decimal(op.GetFilledQuantity())
	}
	ord.RefFuturesConID = int(op.GetRefFuturesConId())
	ord.Shareholder = op.GetShareholder()
	ord.RouteMarketableToBbo = op.GetRouteMarketableToBbo() != 0
	ord.ParentPermID = op.GetParentPermId()
	ord.ActiveStartTime = op.GetActiveStartTime()
	ord.ActiveStopTime = op.GetActiveStopTime()

	return ord
}

// protoMapToTagValues mirrors decoder_utils.decodeTagValueList. Proto map
// iteration order is unspecified; sort by tag for a deterministic list
// (python dict iteration over a parsed proto map is also key-ordered).
func protoMapToTagValues(m map[string]string) []order.TagValue {
	if len(m) == 0 {
		return nil
	}
	tags := make([]string, 0, len(m))
	for tag := range m {
		tags = append(tags, tag)
	}
	// Insertion sort: n is tiny (algo params are a handful of entries).
	for i := 1; i < len(tags); i++ {
		for j := i; j > 0 && tags[j] < tags[j-1]; j-- {
			tags[j], tags[j-1] = tags[j-1], tags[j]
		}
	}
	out := make([]order.TagValue, 0, len(m))
	for _, tag := range tags {
		out = append(out, order.TagValue{Tag: tag, Value: m[tag]})
	}
	return out
}

// decodeConditionsProto mirrors decoder_utils.decodeConditions and its
// create*Condition helpers. The conjunction bool maps back to "a"/"o".
func decodeConditionsProto(conds []*protopb.OrderCondition) []order.OrderConditioner {
	if len(conds) == 0 {
		return nil
	}
	out := make([]order.OrderConditioner, 0, len(conds))
	for _, cp := range conds {
		conj := order.ConjunctionOr
		if cp.GetIsConjunctionConnection() {
			conj = order.ConjunctionAnd
		}
		switch order.ConditionType(cp.GetType()) {
		case order.ConditionTypePrice:
			out = append(out, order.PriceCondition{
				Conj:          conj,
				IsMore:        cp.GetIsMore(),
				ConID:         int(cp.GetConId()),
				Exchange:      cp.GetExchange(),
				Price:         cp.GetPrice(),
				TriggerMethod: int(cp.GetTriggerMethod()),
			})
		case order.ConditionTypeTime:
			out = append(out, order.TimeCondition{
				Conj:   conj,
				IsMore: cp.GetIsMore(),
				Time:   cp.GetTime(),
			})
		case order.ConditionTypeMargin:
			out = append(out, order.MarginCondition{
				Conj:    conj,
				IsMore:  cp.GetIsMore(),
				Percent: float64(cp.GetPercent()),
			})
		case order.ConditionTypeExecution:
			out = append(out, order.ExecutionCondition{
				Conj:     conj,
				SecType:  cp.GetSecType(),
				Exchange: cp.GetExchange(),
				Symbol:   cp.GetSymbol(),
			})
		case order.ConditionTypeVolume:
			out = append(out, order.VolumeCondition{
				Conj:     conj,
				IsMore:   cp.GetIsMore(),
				ConID:    int(cp.GetConId()),
				Exchange: cp.GetExchange(),
				Volume:   int(cp.GetVolume()),
			})
		case order.ConditionTypePercentChange:
			out = append(out, order.PercentChangeCondition{
				Conj:          conj,
				IsMore:        cp.GetIsMore(),
				ConID:         int(cp.GetConId()),
				Exchange:      cp.GetExchange(),
				ChangePercent: cp.GetChangePercent(),
			})
		default:
			// Unknown type: dropped, as in the official decodeConditions.
		}
	}
	return out
}

// decodeOrderStateProto mirrors decoder_utils.decodeOrderState. The proto
// carries the margin fields as doubles; IBGO's OrderState (like the legacy
// wire) carries them as strings, so present values are formatted and
// absent ones stay "". Commission and outside-RTH fields follow the legacy
// d.Float() convention (absent -> UnsetFloat).
func decodeOrderStateProto(sp *protopb.OrderState) order.OrderState {
	var st order.OrderState

	st.CommissionAndFees = order.UnsetFloat
	st.MinCommissionAndFees = order.UnsetFloat
	st.MaxCommissionAndFees = order.UnsetFloat
	st.InitMarginBeforeOutsideRTH = order.UnsetFloat
	st.MaintMarginBeforeOutsideRTH = order.UnsetFloat
	st.EquityWithLoanBeforeOutsideRTH = order.UnsetFloat
	st.InitMarginChangeOutsideRTH = order.UnsetFloat
	st.MaintMarginChangeOutsideRTH = order.UnsetFloat
	st.EquityWithLoanChangeOutsideRTH = order.UnsetFloat
	st.InitMarginAfterOutsideRTH = order.UnsetFloat
	st.MaintMarginAfterOutsideRTH = order.UnsetFloat
	st.EquityWithLoanAfterOutsideRTH = order.UnsetFloat

	st.Status = sp.GetStatus()
	st.InitMarginBefore = marginString(sp.InitMarginBefore)
	st.MaintMarginBefore = marginString(sp.MaintMarginBefore)
	st.EquityWithLoanBefore = marginString(sp.EquityWithLoanBefore)
	st.InitMarginChange = marginString(sp.InitMarginChange)
	st.MaintMarginChange = marginString(sp.MaintMarginChange)
	st.EquityWithLoanChange = marginString(sp.EquityWithLoanChange)
	st.InitMarginAfter = marginString(sp.InitMarginAfter)
	st.MaintMarginAfter = marginString(sp.MaintMarginAfter)
	st.EquityWithLoanAfter = marginString(sp.EquityWithLoanAfter)
	st.CommissionAndFees = protoFloat(sp.CommissionAndFees)
	st.MinCommissionAndFees = protoFloat(sp.MinCommissionAndFees)
	st.MaxCommissionAndFees = protoFloat(sp.MaxCommissionAndFees)
	st.CommissionAndFeesCurrency = sp.GetCommissionAndFeesCurrency()
	st.WarningText = sp.GetWarningText()
	st.MarginCurrency = sp.GetMarginCurrency()
	st.InitMarginBeforeOutsideRTH = protoFloat(sp.InitMarginBeforeOutsideRTH)
	st.MaintMarginBeforeOutsideRTH = protoFloat(sp.MaintMarginBeforeOutsideRTH)
	st.EquityWithLoanBeforeOutsideRTH = protoFloat(sp.EquityWithLoanBeforeOutsideRTH)
	st.InitMarginChangeOutsideRTH = protoFloat(sp.InitMarginChangeOutsideRTH)
	st.MaintMarginChangeOutsideRTH = protoFloat(sp.MaintMarginChangeOutsideRTH)
	st.EquityWithLoanChangeOutsideRTH = protoFloat(sp.EquityWithLoanChangeOutsideRTH)
	st.InitMarginAfterOutsideRTH = protoFloat(sp.InitMarginAfterOutsideRTH)
	st.MaintMarginAfterOutsideRTH = protoFloat(sp.MaintMarginAfterOutsideRTH)
	st.EquityWithLoanAfterOutsideRTH = protoFloat(sp.EquityWithLoanAfterOutsideRTH)
	if sp.SuggestedSize != nil {
		st.SuggestedSize = decimal.Decimal(sp.GetSuggestedSize())
	}
	st.RejectReason = sp.GetRejectReason()

	if allocs := sp.GetOrderAllocations(); len(allocs) > 0 {
		st.OrderAllocations = make([]order.OrderAllocation, 0, len(allocs))
		for _, ap := range allocs {
			st.OrderAllocations = append(st.OrderAllocations, order.OrderAllocation{
				Account:         ap.GetAccount(),
				Position:        decimal.Decimal(ap.GetPosition()),
				PositionDesired: decimal.Decimal(ap.GetPositionDesired()),
				PositionAfter:   decimal.Decimal(ap.GetPositionAfter()),
				DesiredAllocQty: decimal.Decimal(ap.GetDesiredAllocQty()),
				AllowedAllocQty: decimal.Decimal(ap.GetAllowedAllocQty()),
				IsMonetary:      ap.GetIsMonetary(),
			})
		}
	}

	st.CompletedTime = sp.GetCompletedTime()
	st.CompletedStatus = sp.GetCompletedStatus()

	return st
}
