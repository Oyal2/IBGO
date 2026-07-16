package protocol

import (
	"fmt"
	"strconv"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// This file ports the ORDERS-family protobuf encoders (tiers 203 and 204):
// client_utils.py createPlaceOrderRequestProto / createCancelOrderRequestProto
// / createGlobalCancelRequestProto (MIN_SERVER_VER_PROTOBUF_PLACE_ORDER = 203)
// and createOpenOrdersRequestProto / createAllOpenOrdersRequestProto /
// createAutoOpenOrdersRequestProto / createCompletedOrdersRequestProto
// (MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER = 204).
//
// Presence-logic conventions, mirroring the official helpers field by field.
// The official client guards each assignment with isValid{Int,Long,Float,
// Decimal}Value (false only for the UNSET sentinel) or a truthiness test:
//
//   - Plain-int Order/Contract fields whose official default is a REAL value
//     (0 or -1), e.g. clientId, permId, parentId, origin, displaySize,
//     shortSaleSlot, ocaType, triggerMethod, exemptCode, discretionaryAmt,
//     deltaNeutralConId, deltaNeutralShortSaleSlot, referenceContractId,
//     peggedChangeAmount, referenceChangeAmount, adjustableTrailingUnit,
//     conId, ratio, openClose(leg): ALWAYS emitted (isValidIntValue(0) is
//     true). IBGO's Go zero maps to the same wire bytes the official
//     defaults produce.
//   - Optional numerics whose official default is UNSET_DOUBLE/UNSET_INTEGER
//     and whose IBGO zero-value convention is "0 means unset" (see the
//     EncodePlaceOrder header comment): emitted only when != 0. This covers
//     lmtPrice, auxPrice, strike, percentOffset, trailingPercent,
//     trailStopPrice, minQty, volatility, volatilityType,
//     deltaNeutralAuxPrice, referencePriceType, the scale block, box/
//     pegged-to-stock prices, triggerPrice, lmtPriceOffset, adjustedStop*,
//     adjustedTrailingAmount, cashQty, duration, postToAts, minTradeQty,
//     minCompeteSize, competeAgainstBestOffset, midOffsetAtWhole/Half,
//     manualOrderIndicator, and per-combo-leg price. A genuine zero is
//     inexpressible for these, exactly as on the legacy path.
//   - exemptCode: IBGO's Go zero means "default"; the official default is
//     -1, so 0 is emitted as -1 (always set). Combo-leg exemptCode is
//     emitted as-is (the legacy leg encoder applies no -1 mapping).
//   - Strings: emitted when non-empty. Bools: emitted when true (proto3
//     optional bool false is the official default and is never set by the
//     official helper except via truthiness, which skips false).
//   - usePriceMgmtAlgo / routeMarketableToBbo are official tri-states
//     (None/1/0) carried as int32: IBGO's bool false maps to unset (the
//     official None default), true to 1 — same narrowing as the legacy
//     encoder.
//   - totalQuantity (Decimal): emitted as its exact wire string when set
//     (isValidDecimalValue), unset when IBGO's Decimal is Unset ("").
//   - softDollarTier, orderCancel, attachedOrders, contract, order:
//     the official helpers ALWAYS attach these sub-messages, even when
//     every field inside is at its default — an empty sub-message is
//     present on the wire (tag + zero length) and must be preserved for
//     byte parity.
//   - conditions: repeated OrderCondition with a type discriminator; the
//     conjunction is carried as bool isConjunctionConnection ("a" == true)
//     and is ALWAYS set. Numeric per-type fields (price, triggerMethod,
//     volume, percent, changePercent, conId) are always set for IBGO's
//     value types; time/exchange/symbol/secType strings when non-empty.
//     The margin condition's percent is an int32 in the proto.
//   - Order fields with no IBGO counterpart (overridePercentageConstraints,
//     orderMiscOptions, advancedErrorOverride, manualOrderTime, postOnly,
//     allowPreOpen, ignoreOpenAuction, deactivate, seekPriceImprovement,
//     whatIfType, slOrder*/ptOrder*) stay unset — identical to the official
//     defaults, and to what the legacy encoder emits for them (deprecated/
//     empty fields).
//   - hedgeMaxSize: official default is UNSET_INTEGER; same "0 means unset"
//     convention as minQty/duration/postToAts above — emitted only when
//     != 0.
//
// Marshaling uses Deterministic mode so the map<string,string> fields
// (algoParams, smartComboRoutingParams) serialize in sorted-key order,
// matching a deterministic python capture. All other fields marshal in
// field-number order on both runtimes, so byte parity holds directly.

// marshalDeterministic marshals m with deterministic map ordering.
func marshalDeterministic(m proto.Message) ([]byte, error) {
	return proto.MarshalOptions{Deterministic: true}.Marshal(m)
}

// tagValuesToProtoMap converts an ordered TagValue list to the proto map
// representation (client_utils.fillTagValueList). Returns nil for an empty
// list so the map field stays absent from the wire.
func tagValuesToProtoMap(tvs []order.TagValue) map[string]string {
	if len(tvs) == 0 {
		return nil
	}
	m := make(map[string]string, len(tvs))
	for _, tv := range tvs {
		m[tv.Tag] = tv.Value
	}
	return m
}

// contractToProto ports client_utils.createContractProto. ord carries the
// per-leg prices for BAG combo legs; pass nil when the caller has no order
// context (matching the python helpers that pass order=None).
func contractToProto(con *contract.Contract, ord *order.Order) (*protopb.Contract, error) {
	cp := &protopb.Contract{}
	cp.ConId = proto.Int32(int32(con.ConID)) // isValidIntValue: always for Go ints
	if con.Symbol != "" {
		cp.Symbol = proto.String(con.Symbol)
	}
	if con.SecType != "" {
		cp.SecType = proto.String(con.SecType)
	}
	if con.LastTradeDateOrContractMonth != "" {
		cp.LastTradeDateOrContractMonth = proto.String(con.LastTradeDateOrContractMonth)
	}
	if con.Strike != 0 { // OptFloatZero convention: 0 == UNSET_DOUBLE
		cp.Strike = proto.Float64(con.Strike)
	}
	if con.Right != "" {
		cp.Right = proto.String(con.Right)
	}
	if con.Multiplier != "" {
		f, err := strconv.ParseFloat(con.Multiplier, 64)
		if err != nil {
			return nil, fmt.Errorf("protocol: contract multiplier %q is not numeric: %w", con.Multiplier, err)
		}
		cp.Multiplier = proto.Float64(f)
	}
	if con.Exchange != "" {
		cp.Exchange = proto.String(con.Exchange)
	}
	if con.PrimaryExchange != "" {
		cp.PrimaryExch = proto.String(con.PrimaryExchange)
	}
	if con.Currency != "" {
		cp.Currency = proto.String(con.Currency)
	}
	if con.LocalSymbol != "" {
		cp.LocalSymbol = proto.String(con.LocalSymbol)
	}
	if con.TradingClass != "" {
		cp.TradingClass = proto.String(con.TradingClass)
	}
	if con.SecIDType != "" {
		cp.SecIdType = proto.String(con.SecIDType)
	}
	if con.SecID != "" {
		cp.SecId = proto.String(con.SecID)
	}
	if con.IncludeExpired {
		cp.IncludeExpired = proto.Bool(true)
	}
	if con.ComboLegsDescrip != "" {
		cp.ComboLegsDescrip = proto.String(con.ComboLegsDescrip)
	}
	if con.Description != "" {
		cp.Description = proto.String(con.Description)
	}
	if con.IssuerID != "" {
		cp.IssuerId = proto.String(con.IssuerID)
	}

	// createComboLegProtoList: per-leg price comes from the order's
	// orderComboLegs at the same index (UNSET when missing).
	if len(con.ComboLegs) > 0 {
		legs := make([]*protopb.ComboLeg, 0, len(con.ComboLegs))
		for i, leg := range con.ComboLegs {
			lp := &protopb.ComboLeg{
				ConId:          proto.Int32(int32(leg.ConID)),
				Ratio:          proto.Int32(int32(leg.Ratio)),
				OpenClose:      proto.Int32(int32(leg.OpenClose)),
				ShortSalesSlot: proto.Int32(int32(leg.ShortSaleSlot)),
				ExemptCode:     proto.Int32(int32(leg.ExemptCode)),
			}
			if leg.Action != "" {
				lp.Action = proto.String(leg.Action)
			}
			if leg.Exchange != "" {
				lp.Exchange = proto.String(leg.Exchange)
			}
			if leg.DesignatedLocation != "" {
				lp.DesignatedLocation = proto.String(leg.DesignatedLocation)
			}
			if ord != nil && i < len(ord.OrderComboLegs) && ord.OrderComboLegs[i].Price != 0 {
				lp.PerLegPrice = proto.Float64(ord.OrderComboLegs[i].Price)
			}
			legs = append(legs, lp)
		}
		cp.ComboLegs = legs
	}

	// createDeltaNeutralContractProto: attached only when present; conId/
	// delta/price always set for Go values (isValid*Value).
	if con.DeltaNeutralContract != nil {
		cp.DeltaNeutralContract = &protopb.DeltaNeutralContract{
			ConId: proto.Int32(int32(con.DeltaNeutralContract.ConID)),
			Delta: proto.Float64(con.DeltaNeutralContract.Delta),
			Price: proto.Float64(con.DeltaNeutralContract.Price),
		}
	}

	return cp, nil
}

// conditionsToProto ports client_utils.createConditionsProto and its
// per-type create*ConditionProto helpers.
func conditionsToProto(conds []order.OrderConditioner) []*protopb.OrderCondition {
	if len(conds) == 0 {
		return nil
	}
	out := make([]*protopb.OrderCondition, 0, len(conds))
	for _, c := range conds {
		p := &protopb.OrderCondition{
			Type: proto.Int32(int32(c.Type())),
			// createOrderConditionProto assigns unconditionally.
			IsConjunctionConnection: proto.Bool(c.Conjunction() == order.ConjunctionAnd),
		}
		switch cond := c.(type) {
		case order.PriceCondition:
			p.IsMore = proto.Bool(cond.IsMore)
			p.ConId = proto.Int32(int32(cond.ConID))
			if cond.Exchange != "" {
				p.Exchange = proto.String(cond.Exchange)
			}
			p.Price = proto.Float64(cond.Price)
			p.TriggerMethod = proto.Int32(int32(cond.TriggerMethod))
		case order.TimeCondition:
			p.IsMore = proto.Bool(cond.IsMore)
			if cond.Time != "" {
				p.Time = proto.String(cond.Time)
			}
		case order.MarginCondition:
			p.IsMore = proto.Bool(cond.IsMore)
			p.Percent = proto.Int32(int32(cond.Percent)) // int32 in the proto
		case order.ExecutionCondition:
			if cond.SecType != "" {
				p.SecType = proto.String(cond.SecType)
			}
			if cond.Exchange != "" {
				p.Exchange = proto.String(cond.Exchange)
			}
			if cond.Symbol != "" {
				p.Symbol = proto.String(cond.Symbol)
			}
		case order.VolumeCondition:
			p.IsMore = proto.Bool(cond.IsMore)
			p.ConId = proto.Int32(int32(cond.ConID))
			if cond.Exchange != "" {
				p.Exchange = proto.String(cond.Exchange)
			}
			p.Volume = proto.Int32(int32(cond.Volume))
		case order.PercentChangeCondition:
			p.IsMore = proto.Bool(cond.IsMore)
			p.ConId = proto.Int32(int32(cond.ConID))
			if cond.Exchange != "" {
				p.Exchange = proto.String(cond.Exchange)
			}
			p.ChangePercent = proto.Float64(cond.ChangePercent)
		default:
			// Unknown condition type: skipped, mirroring the official
			// createConditionsProto which appends nothing for it.
			continue
		}
		out = append(out, p)
	}
	return out
}

// orderToProto ports client_utils.createOrderProto in the official field
// order (assignment order does not affect the wire — protobuf serializes by
// field number — but keeping it aids review against the python source).
func orderToProto(ord *order.Order) *protopb.Order {
	op := &protopb.Order{}
	op.ClientId = proto.Int32(int32(ord.ClientID))
	op.PermId = proto.Int64(int64(ord.PermID)) // isValidLongValue: always
	op.ParentId = proto.Int32(int32(ord.ParentID))
	if ord.Action != "" {
		op.Action = proto.String(ord.Action)
	}
	if !ord.TotalQuantity.IsUnset() {
		op.TotalQuantity = proto.String(string(ord.TotalQuantity))
	}
	op.DisplaySize = proto.Int32(int32(ord.DisplaySize))
	if ord.OrderType != "" {
		op.OrderType = proto.String(ord.OrderType)
	}
	if ord.LmtPrice != 0 {
		op.LmtPrice = proto.Float64(ord.LmtPrice)
	}
	if ord.AuxPrice != 0 {
		op.AuxPrice = proto.Float64(ord.AuxPrice)
	}
	if ord.Tif != "" {
		op.Tif = proto.String(ord.Tif)
	}
	if ord.Account != "" {
		op.Account = proto.String(ord.Account)
	}
	if ord.SettlingFirm != "" {
		op.SettlingFirm = proto.String(ord.SettlingFirm)
	}
	if ord.ClearingAccount != "" {
		op.ClearingAccount = proto.String(ord.ClearingAccount)
	}
	if ord.ClearingIntent != "" {
		op.ClearingIntent = proto.String(ord.ClearingIntent)
	}
	if ord.AllOrNone {
		op.AllOrNone = proto.Bool(true)
	}
	if ord.BlockOrder {
		op.BlockOrder = proto.Bool(true)
	}
	if ord.Hidden {
		op.Hidden = proto.Bool(true)
	}
	if ord.OutsideRTH {
		op.OutsideRth = proto.Bool(true)
	}
	if ord.SweepToFill {
		op.SweepToFill = proto.Bool(true)
	}
	if ord.PercentOffset != 0 {
		op.PercentOffset = proto.Float64(ord.PercentOffset)
	}
	if ord.TrailingPercent != 0 {
		op.TrailingPercent = proto.Float64(ord.TrailingPercent)
	}
	if ord.TrailStopPrice != 0 {
		op.TrailStopPrice = proto.Float64(ord.TrailStopPrice)
	}
	if ord.MinQty != 0 {
		op.MinQty = proto.Int32(int32(ord.MinQty))
	}
	if ord.GoodAfterTime != "" {
		op.GoodAfterTime = proto.String(ord.GoodAfterTime)
	}
	if ord.GoodTillDate != "" {
		op.GoodTillDate = proto.String(ord.GoodTillDate)
	}
	if ord.OCAGroup != "" {
		op.OcaGroup = proto.String(ord.OCAGroup)
	}
	if ord.OrderRef != "" {
		op.OrderRef = proto.String(ord.OrderRef)
	}
	if ord.Rule80A != "" {
		op.Rule80A = proto.String(ord.Rule80A)
	}
	op.OcaType = proto.Int32(int32(ord.OCAType))
	op.TriggerMethod = proto.Int32(int32(ord.TriggerMethod))
	if ord.ActiveStartTime != "" {
		op.ActiveStartTime = proto.String(ord.ActiveStartTime)
	}
	if ord.ActiveStopTime != "" {
		op.ActiveStopTime = proto.String(ord.ActiveStopTime)
	}
	if ord.FAGroup != "" {
		op.FaGroup = proto.String(ord.FAGroup)
	}
	if ord.FAMethod != "" {
		op.FaMethod = proto.String(ord.FAMethod)
	}
	if ord.FAPercentage != "" {
		op.FaPercentage = proto.String(ord.FAPercentage)
	}
	if ord.Volatility != 0 {
		op.Volatility = proto.Float64(ord.Volatility)
	}
	if ord.VolatilityType != 0 {
		op.VolatilityType = proto.Int32(int32(ord.VolatilityType))
	}
	if ord.ContinuousUpdate {
		op.ContinuousUpdate = proto.Bool(true)
	}
	if ord.ReferencePriceType != 0 {
		op.ReferencePriceType = proto.Int32(int32(ord.ReferencePriceType))
	}
	if ord.DeltaNeutralOrderType != "" {
		op.DeltaNeutralOrderType = proto.String(ord.DeltaNeutralOrderType)
	}
	if ord.DeltaNeutralAuxPrice != 0 {
		op.DeltaNeutralAuxPrice = proto.Float64(ord.DeltaNeutralAuxPrice)
	}
	op.DeltaNeutralConId = proto.Int32(int32(ord.DeltaNeutralConID))
	if ord.DeltaNeutralOpenClose != "" {
		op.DeltaNeutralOpenClose = proto.String(ord.DeltaNeutralOpenClose)
	}
	if ord.DeltaNeutralShortSale {
		op.DeltaNeutralShortSale = proto.Bool(true)
	}
	op.DeltaNeutralShortSaleSlot = proto.Int32(int32(ord.DeltaNeutralShortSaleSlot))
	if ord.DeltaNeutralDesignatedLocation != "" {
		op.DeltaNeutralDesignatedLocation = proto.String(ord.DeltaNeutralDesignatedLocation)
	}
	if ord.ScaleInitLevelSize != 0 {
		op.ScaleInitLevelSize = proto.Int32(int32(ord.ScaleInitLevelSize))
	}
	if ord.ScaleSubsLevelSize != 0 {
		op.ScaleSubsLevelSize = proto.Int32(int32(ord.ScaleSubsLevelSize))
	}
	if ord.ScalePriceIncrement != 0 {
		op.ScalePriceIncrement = proto.Float64(ord.ScalePriceIncrement)
	}
	if ord.ScalePriceAdjustValue != 0 {
		op.ScalePriceAdjustValue = proto.Float64(ord.ScalePriceAdjustValue)
	}
	if ord.ScalePriceAdjustInterval != 0 {
		op.ScalePriceAdjustInterval = proto.Int32(int32(ord.ScalePriceAdjustInterval))
	}
	if ord.ScaleProfitOffset != 0 {
		op.ScaleProfitOffset = proto.Float64(ord.ScaleProfitOffset)
	}
	if ord.ScaleAutoReset {
		op.ScaleAutoReset = proto.Bool(true)
	}
	if ord.ScaleInitPosition != 0 {
		op.ScaleInitPosition = proto.Int32(int32(ord.ScaleInitPosition))
	}
	if ord.ScaleInitFillQty != 0 {
		op.ScaleInitFillQty = proto.Int32(int32(ord.ScaleInitFillQty))
	}
	if ord.ScaleRandomPercent {
		op.ScaleRandomPercent = proto.Bool(true)
	}
	if ord.ScaleTable != "" {
		op.ScaleTable = proto.String(ord.ScaleTable)
	}
	if ord.HedgeType != "" {
		op.HedgeType = proto.String(ord.HedgeType)
	}
	if ord.HedgeParam != "" {
		op.HedgeParam = proto.String(ord.HedgeParam)
	}
	if ord.HedgeMaxSize != 0 {
		op.HedgeMaxSize = proto.Int32(int32(ord.HedgeMaxSize))
	}

	if ord.AlgoStrategy != "" {
		op.AlgoStrategy = proto.String(ord.AlgoStrategy)
	}
	op.AlgoParams = tagValuesToProtoMap(ord.AlgoParams)
	if ord.AlgoID != "" {
		op.AlgoId = proto.String(ord.AlgoID)
	}

	op.SmartComboRoutingParams = tagValuesToProtoMap(ord.SmartComboRoutingParams)

	if ord.WhatIf {
		op.WhatIf = proto.Bool(true)
	}
	if ord.Transmit {
		op.Transmit = proto.Bool(true)
	}
	if ord.OpenClose != "" {
		op.OpenClose = proto.String(ord.OpenClose)
	}
	op.Origin = proto.Int32(int32(ord.Origin))
	op.ShortSaleSlot = proto.Int32(int32(ord.ShortSaleSlot))
	if ord.DesignatedLocation != "" {
		op.DesignatedLocation = proto.String(ord.DesignatedLocation)
	}
	if ord.ExemptCode == 0 {
		op.ExemptCode = proto.Int32(-1) // 0 is not a valid exempt code; -1 is the official default
	} else {
		op.ExemptCode = proto.Int32(int32(ord.ExemptCode))
	}
	if ord.DeltaNeutralSettlingFirm != "" {
		op.DeltaNeutralSettlingFirm = proto.String(ord.DeltaNeutralSettlingFirm)
	}
	if ord.DeltaNeutralClearingAccount != "" {
		op.DeltaNeutralClearingAccount = proto.String(ord.DeltaNeutralClearingAccount)
	}
	if ord.DeltaNeutralClearingIntent != "" {
		op.DeltaNeutralClearingIntent = proto.String(ord.DeltaNeutralClearingIntent)
	}
	op.DiscretionaryAmt = proto.Float64(ord.DiscretionaryAmt)
	if ord.OptOutSmartRouting {
		op.OptOutSmartRouting = proto.Bool(true)
	}
	if ord.StartingPrice != 0 {
		op.StartingPrice = proto.Float64(ord.StartingPrice)
	}
	if ord.StockRefPrice != 0 {
		op.StockRefPrice = proto.Float64(ord.StockRefPrice)
	}
	if ord.Delta != 0 {
		op.Delta = proto.Float64(ord.Delta)
	}
	if ord.StockRangeLower != 0 {
		op.StockRangeLower = proto.Float64(ord.StockRangeLower)
	}
	if ord.StockRangeUpper != 0 {
		op.StockRangeUpper = proto.Float64(ord.StockRangeUpper)
	}
	if ord.NotHeld {
		op.NotHeld = proto.Bool(true)
	}

	if ord.Solicited {
		op.Solicited = proto.Bool(true)
	}
	if ord.RandomizeSize {
		op.RandomizeSize = proto.Bool(true)
	}
	if ord.RandomizePrice {
		op.RandomizePrice = proto.Bool(true)
	}
	op.ReferenceContractId = proto.Int32(int32(ord.ReferenceContractID))
	op.PeggedChangeAmount = proto.Float64(ord.PeggedChangeAmount)
	if ord.IsPeggedChangeAmountDecrease {
		op.IsPeggedChangeAmountDecrease = proto.Bool(true)
	}
	op.ReferenceChangeAmount = proto.Float64(ord.ReferenceChangeAmount)
	if ord.ReferenceExchangeID != "" {
		op.ReferenceExchangeId = proto.String(ord.ReferenceExchangeID)
	}
	if ord.AdjustedOrderType != "" {
		op.AdjustedOrderType = proto.String(ord.AdjustedOrderType)
	}
	if ord.TriggerPrice != 0 {
		op.TriggerPrice = proto.Float64(ord.TriggerPrice)
	}
	if ord.AdjustedStopPrice != 0 {
		op.AdjustedStopPrice = proto.Float64(ord.AdjustedStopPrice)
	}
	if ord.AdjustedStopLimitPrice != 0 {
		op.AdjustedStopLimitPrice = proto.Float64(ord.AdjustedStopLimitPrice)
	}
	if ord.AdjustedTrailingAmount != 0 {
		op.AdjustedTrailingAmount = proto.Float64(ord.AdjustedTrailingAmount)
	}
	op.AdjustableTrailingUnit = proto.Int32(int32(ord.AdjustableTrailingUnit))
	if ord.LmtPriceOffset != 0 {
		op.LmtPriceOffset = proto.Float64(ord.LmtPriceOffset)
	}

	op.Conditions = conditionsToProto(ord.Conditions)
	if ord.ConditionsCancelOrder {
		op.ConditionsCancelOrder = proto.Bool(true)
	}
	if ord.ConditionsIgnoreRth {
		op.ConditionsIgnoreRth = proto.Bool(true)
	}

	if ord.ModelCode != "" {
		op.ModelCode = proto.String(ord.ModelCode)
	}
	if ord.ExtOperator != "" {
		op.ExtOperator = proto.String(ord.ExtOperator)
	}

	// createSoftDollarTierProto: the official order.softDollarTier is never
	// None, so the (possibly empty) sub-message is always attached.
	tier := &protopb.SoftDollarTier{}
	if ord.SoftDollarTier.Name != "" {
		tier.Name = proto.String(ord.SoftDollarTier.Name)
	}
	if ord.SoftDollarTier.Value != "" {
		tier.Value = proto.String(ord.SoftDollarTier.Value)
	}
	if ord.SoftDollarTier.DisplayName != "" {
		tier.DisplayName = proto.String(ord.SoftDollarTier.DisplayName)
	}
	op.SoftDollarTier = tier

	if ord.CashQty != 0 {
		op.CashQty = proto.Float64(ord.CashQty)
	}
	if ord.Mifid2DecisionMaker != "" {
		op.Mifid2DecisionMaker = proto.String(ord.Mifid2DecisionMaker)
	}
	if ord.Mifid2DecisionAlgo != "" {
		op.Mifid2DecisionAlgo = proto.String(ord.Mifid2DecisionAlgo)
	}
	if ord.Mifid2ExecutionTrader != "" {
		op.Mifid2ExecutionTrader = proto.String(ord.Mifid2ExecutionTrader)
	}
	if ord.Mifid2ExecutionAlgo != "" {
		op.Mifid2ExecutionAlgo = proto.String(ord.Mifid2ExecutionAlgo)
	}
	if ord.DontUseAutoPriceForHedge {
		op.DontUseAutoPriceForHedge = proto.Bool(true)
	}
	if ord.IsOmsContainer {
		op.IsOmsContainer = proto.Bool(true)
	}
	if ord.DiscretionaryUpToLimitPrice {
		op.DiscretionaryUpToLimitPrice = proto.Bool(true)
	}
	// Tri-state narrowed to a Go bool: false -> unset (official None
	// default), true -> 1. Same for routeMarketableToBbo below.
	if ord.UsePriceMgmtAlgo {
		op.UsePriceMgmtAlgo = proto.Int32(1)
	}
	if ord.Duration != 0 {
		op.Duration = proto.Int32(int32(ord.Duration))
	}
	if ord.PostToAts != 0 {
		op.PostToAts = proto.Int32(int32(ord.PostToAts))
	}
	if ord.MinTradeQty != 0 {
		op.MinTradeQty = proto.Int32(int32(ord.MinTradeQty))
	}
	if ord.MinCompeteSize != 0 {
		op.MinCompeteSize = proto.Int32(int32(ord.MinCompeteSize))
	}
	if ord.CompeteAgainstBestOffset != 0 {
		op.CompeteAgainstBestOffset = proto.Float64(ord.CompeteAgainstBestOffset)
	}
	if ord.MidOffsetAtWhole != 0 {
		op.MidOffsetAtWhole = proto.Float64(ord.MidOffsetAtWhole)
	}
	if ord.MidOffsetAtHalf != 0 {
		op.MidOffsetAtHalf = proto.Float64(ord.MidOffsetAtHalf)
	}
	if ord.CustomerAccount != "" {
		op.CustomerAccount = proto.String(ord.CustomerAccount)
	}
	if ord.ProfessionalCustomer {
		op.ProfessionalCustomer = proto.Bool(true)
	}
	if ord.BondAccruedInterest != "" {
		op.BondAccruedInterest = proto.String(ord.BondAccruedInterest)
	}
	if ord.IncludeOvernight {
		op.IncludeOvernight = proto.Bool(true)
	}
	if ord.ManualOrderIndicator != 0 {
		op.ManualOrderIndicator = proto.Int32(int32(ord.ManualOrderIndicator))
	}
	if ord.Submitter != "" {
		op.Submitter = proto.String(ord.Submitter)
	}
	if ord.AutoCancelParent {
		op.AutoCancelParent = proto.Bool(true)
	}
	if ord.ImbalanceOnly {
		op.ImbalanceOnly = proto.Bool(true)
	}
	if ord.RouteMarketableToBbo {
		op.RouteMarketableToBbo = proto.Int32(1)
	}

	return op
}

// EncodePlaceOrderProto builds the protobuf-framed placeOrder message used
// at serverVersion >= MinServerVerProtobufPlaceOrder (203), porting
// client_utils.createPlaceOrderRequestProto + EClient.placeOrderProtoBuf.
// See the file header for the presence-logic conventions.
func EncodePlaceOrderProto(orderID int, con contract.Contract, ord order.Order) ([]byte, error) {
	cp, err := contractToProto(&con, &ord)
	if err != nil {
		return nil, err
	}
	req := &protopb.PlaceOrderRequest{
		OrderId:  proto.Int32(int32(orderID)),
		Contract: cp,
		Order:    orderToProto(&ord),
		// createAttachedOrdersProto always attaches the sub-message; IBGO
		// has no sl/pt attached-order fields, so it is always empty.
		AttachedOrders: &protopb.AttachedOrders{},
	}
	body, err := marshalDeterministic(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal PlaceOrderRequest: %w", err)
	}
	return FrameProto(MsgPlaceOrder, body), nil
}

// EncodeCancelOrderProto builds the protobuf-framed cancelOrder message
// (client_utils.createCancelOrderRequestProto). IBGO's CancelOrder carries
// no OrderCancel parameters (the legacy encoder sends the defaults: empty
// manualOrderCancelTime/extOperator, UNSET manualOrderIndicator), so the
// attached OrderCancel sub-message is always empty — but always present,
// matching the official client cancelling with a default OrderCancel().
func EncodeCancelOrderProto(orderID int) ([]byte, error) {
	req := &protopb.CancelOrderRequest{
		OrderId:     proto.Int32(int32(orderID)),
		OrderCancel: &protopb.OrderCancel{},
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelOrderRequest: %w", err)
	}
	return FrameProto(MsgCancelOrder, body), nil
}

// EncodeReqGlobalCancelProto builds the protobuf-framed reqGlobalCancel
// message (client_utils.createGlobalCancelRequestProto), with the same
// always-present empty OrderCancel as EncodeCancelOrderProto.
func EncodeReqGlobalCancelProto() ([]byte, error) {
	req := &protopb.GlobalCancelRequest{OrderCancel: &protopb.OrderCancel{}}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal GlobalCancelRequest: %w", err)
	}
	return FrameProto(MsgReqGlobalCancel, body), nil
}

// EncodeReqOpenOrdersProto builds the protobuf-framed reqOpenOrders message
// used at serverVersion >= MinServerVerProtobufCompletedOrder (204). The
// request carries no fields (client_utils.createOpenOrdersRequestProto).
func EncodeReqOpenOrdersProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.OpenOrdersRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal OpenOrdersRequest: %w", err)
	}
	return FrameProto(MsgReqOpenOrders, body), nil
}

// EncodeReqAllOpenOrdersProto builds the protobuf-framed reqAllOpenOrders
// message (client_utils.createAllOpenOrdersRequestProto — no fields).
func EncodeReqAllOpenOrdersProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.AllOpenOrdersRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal AllOpenOrdersRequest: %w", err)
	}
	return FrameProto(MsgReqAllOpenOrders, body), nil
}

// EncodeReqAutoOpenOrdersProto builds the protobuf-framed reqAutoOpenOrders
// message (client_utils.createAutoOpenOrdersRequestProto: autoBind is set
// only when true).
func EncodeReqAutoOpenOrdersProto(autoBind bool) ([]byte, error) {
	req := &protopb.AutoOpenOrdersRequest{}
	if autoBind {
		req.AutoBind = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal AutoOpenOrdersRequest: %w", err)
	}
	return FrameProto(MsgReqAutoOpenOrders, body), nil
}

// EncodeReqCompletedOrdersProto builds the protobuf-framed
// reqCompletedOrders message (client_utils.createCompletedOrdersRequestProto:
// apiOnly is set only when true).
func EncodeReqCompletedOrdersProto(apiOnly bool) ([]byte, error) {
	req := &protopb.CompletedOrdersRequest{}
	if apiOnly {
		req.ApiOnly = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CompletedOrdersRequest: %w", err)
	}
	return FrameProto(MsgReqCompletedOrders, body), nil
}
