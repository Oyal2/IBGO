package dispatcher

import (
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the CONTRACT-DATA-family incoming protobuf decoders
// (tier 205): decoder.py processContractDataMsgProtoBuf,
// processBondContractDataMsgProtoBuf and processContractDataEndMsgProtoBuf,
// plus the decodeContractDetails / decodeIneligibilityReasonList /
// setLastTradeDate helpers from decoder_utils.py. Stock and bond contract
// data share the exact same wire message (protopb.ContractData /
// ContractDataProto) — only the dispatch msgID (IN_CONTRACT_DATA vs
// IN_BOND_CONTRACT_DATA) and the resulting isBond flag differ.

// handleContractDataProto mirrors decoder.py processContractDataMsgProtoBuf
// (IN 10, CONTRACT_DATA): the official handler returns early (delivering
// nothing) when the contract or contractDetails sub-message is absent.
func (md *MessageDispatcher) handleContractDataProto(body []byte) {
	var msg protopb.ContractData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ContractData proto", "err", err)
		return
	}
	if msg.GetContract() == nil || msg.GetContractDetails() == nil {
		return
	}

	evt := decodeContractDetailsProto(msg.GetContract(), msg.GetContractDetails(), false)
	if msg.ReqId != nil {
		evt.ReqID = int(msg.GetReqId())
	} else {
		evt.ReqID = -1 // NO_VALID_ID
	}

	send(md.ctx, md.ch.Contracts, evt)
}

// handleBondContractDataProto mirrors decoder.py
// processBondContractDataMsgProtoBuf (IN 18, BOND_CONTRACT_DATA). Same wire
// message as handleContractDataProto; isBond=true changes how
// lastTradeDateOrContractMonth is split (see decodeContractDetailsProto).
func (md *MessageDispatcher) handleBondContractDataProto(body []byte) {
	var msg protopb.ContractData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal (bond) ContractData proto", "err", err)
		return
	}
	if msg.GetContract() == nil || msg.GetContractDetails() == nil {
		return
	}

	evt := decodeContractDetailsProto(msg.GetContract(), msg.GetContractDetails(), true)
	if msg.ReqId != nil {
		evt.ReqID = int(msg.GetReqId())
	} else {
		evt.ReqID = -1 // NO_VALID_ID
	}

	send(md.ctx, md.ch.Contracts, evt)
}

// handleContractDataEndProto mirrors decoder.py
// processContractDataEndMsgProtoBuf (IN 52, CONTRACT_DATA_END).
func (md *MessageDispatcher) handleContractDataEndProto(body []byte) {
	var msg protopb.ContractDataEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ContractDataEnd proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.Contracts, event.ContractDetails{
		ReqID: reqID,
		Done:  true,
	})
}

// decodeContractDetailsProto mirrors decoder_utils.decodeContractDetails
// (plus decodeIneligibilityReasonList and setLastTradeDate, inlined). It
// flattens the protobuf Contract + ContractDetails sub-messages into
// IBGO's flat event.ContractDetails, following the official field order
// for ease of side-by-side review against decoder_utils.py.
func decodeContractDetailsProto(cp *protopb.Contract, dp *protopb.ContractDetails, isBond bool) event.ContractDetails {
	var evt event.ContractDetails

	// decodeContract subset: base contract identity fields.
	evt.ConID = int(cp.GetConId())
	evt.Symbol = cp.GetSymbol()
	evt.SecType = cp.GetSecType()
	evt.LastTradeDateOrContractMonth = cp.GetLastTradeDateOrContractMonth()
	evt.Strike = cp.GetStrike()
	evt.Right = cp.GetRight()
	if cp.Multiplier != nil {
		evt.Multiplier = floatMaxString(cp.GetMultiplier())
	}
	evt.Exchange = cp.GetExchange()
	evt.Currency = cp.GetCurrency()
	evt.LocalSymbol = cp.GetLocalSymbol()
	evt.TradingClass = cp.GetTradingClass()
	evt.PrimaryExchange = cp.GetPrimaryExch()
	if cp.LastTradeDate != nil {
		evt.LastTradeDate = cp.GetLastTradeDate()
	}

	if dp.MarketName != nil {
		evt.MarketName = dp.GetMarketName()
	}
	if dp.MinTick != nil {
		// contractDetails.minTick = float(contractDetailsProto.minTick):
		// the proto carries it as a decimal-formatted string.
		evt.MinTick, _ = strconv.ParseFloat(dp.GetMinTick(), 64)
	}
	if dp.PriceMagnifier != nil {
		evt.PriceMagnifier = int(dp.GetPriceMagnifier())
	}
	if dp.OrderTypes != nil {
		evt.OrderTypes = dp.GetOrderTypes()
	}
	if dp.ValidExchanges != nil {
		evt.ValidExchanges = dp.GetValidExchanges()
	}
	if dp.UnderConId != nil {
		evt.UnderConID = int(dp.GetUnderConId())
	}
	if dp.LongName != nil {
		evt.LongName = dp.GetLongName()
	}
	if dp.ContractMonth != nil {
		evt.ContractMonth = dp.GetContractMonth()
	}
	if dp.Industry != nil {
		evt.Industry = dp.GetIndustry()
	}
	if dp.Category != nil {
		evt.Category = dp.GetCategory()
	}
	if dp.Subcategory != nil {
		evt.Subcategory = dp.GetSubcategory()
	}
	if dp.TimeZoneId != nil {
		evt.TimeZoneID = dp.GetTimeZoneId()
	}
	if dp.TradingHours != nil {
		evt.TradingHours = dp.GetTradingHours()
	}
	if dp.LiquidHours != nil {
		evt.LiquidHours = dp.GetLiquidHours()
	}
	if dp.EvRule != nil {
		evt.EVRule = dp.GetEvRule()
	}
	if dp.EvMultiplier != nil {
		evt.EVMultiplier = dp.GetEvMultiplier()
	}

	// decodeTagValueList(contractDetailsProto.secIdList): map -> ordered
	// TagValue list (reusing the orders-tier helper; map key order is
	// unspecified on the wire either way).
	evt.SecIDList = protoMapToTagValues(dp.GetSecIdList())

	if dp.AggGroup != nil {
		evt.AggGroup = int(dp.GetAggGroup())
	}
	if dp.UnderSymbol != nil {
		evt.UnderSymbol = dp.GetUnderSymbol()
	}
	if dp.UnderSecType != nil {
		evt.UnderSecType = dp.GetUnderSecType()
	}
	if dp.MarketRuleIds != nil {
		evt.MarketRuleIDs = dp.GetMarketRuleIds()
	}
	if dp.RealExpirationDate != nil {
		evt.RealExpirationDate = dp.GetRealExpirationDate()
	}
	if dp.StockType != nil {
		evt.StockType = dp.GetStockType()
	}
	if dp.MinSize != nil {
		evt.MinSize = decimal.Decimal(dp.GetMinSize())
	}
	if dp.SizeIncrement != nil {
		evt.SizeIncrement = decimal.Decimal(dp.GetSizeIncrement())
	}
	if dp.SuggestedSizeIncrement != nil {
		evt.SuggestedSizeIncrement = decimal.Decimal(dp.GetSuggestedSizeIncrement())
	}
	if dp.MinAlgoSize != nil {
		evt.MinAlgoSize = decimal.Decimal(dp.GetMinAlgoSize())
	}
	if dp.LastPricePrecision != nil {
		evt.LastPricePrecision = decimal.Decimal(dp.GetLastPricePrecision())
	}
	if dp.LastSizePrecision != nil {
		evt.LastSizePrecision = decimal.Decimal(dp.GetLastSizePrecision())
	}

	// setLastTradeDate(contract.lastTradeDateOrContractMonth, ...): split
	// on '-' if present, else whitespace. Non-bond: split[0] overwrites
	// LastTradeDateOrContractMonth. Bond: split[0] becomes Maturity, and a
	// third segment (if present) overwrites TimeZoneID (set above from
	// contractDetailsProto.timeZoneId, matching the official assignment
	// order in decodeContractDetails).
	if raw := evt.LastTradeDateOrContractMonth; raw != "" {
		var split []string
		if strings.Contains(raw, "-") {
			split = strings.Split(raw, "-")
		} else {
			split = strings.Fields(raw)
		}
		if len(split) > 0 {
			if isBond {
				evt.Maturity = split[0]
			} else {
				evt.LastTradeDateOrContractMonth = split[0]
			}
		}
		if len(split) > 1 {
			evt.LastTradeTime = split[1]
		}
		if isBond && len(split) > 2 {
			evt.TimeZoneID = split[2]
		}
	}

	if dp.Cusip != nil {
		evt.CUSIP = dp.GetCusip()
	}
	if dp.Ratings != nil {
		evt.Ratings = dp.GetRatings()
	}
	if dp.DescAppend != nil {
		evt.DescAppend = dp.GetDescAppend()
	}
	if dp.BondType != nil {
		evt.BondType = dp.GetBondType()
	}
	if dp.Coupon != nil {
		evt.Coupon = dp.GetCoupon()
	}
	if dp.CouponType != nil {
		evt.CouponType = dp.GetCouponType()
	}
	if dp.Callable != nil {
		evt.Callable = dp.GetCallable()
	}
	if dp.Puttable != nil {
		evt.Putable = dp.GetPuttable()
	}
	if dp.Convertible != nil {
		evt.Convertible = dp.GetConvertible()
	}
	if dp.IssueDate != nil {
		evt.IssueDate = dp.GetIssueDate()
	}
	if dp.NextOptionDate != nil {
		evt.NextOptionDate = dp.GetNextOptionDate()
	}
	if dp.NextOptionType != nil {
		evt.NextOptionType = dp.GetNextOptionType()
	}
	if dp.NextOptionPartial != nil {
		evt.NextOptionPartial = dp.GetNextOptionPartial()
	}
	if dp.BondNotes != nil {
		evt.Notes = dp.GetBondNotes()
	}

	if dp.FundName != nil {
		evt.FundName = dp.GetFundName()
	}
	if dp.FundFamily != nil {
		evt.FundFamily = dp.GetFundFamily()
	}
	if dp.FundType != nil {
		evt.FundType = dp.GetFundType()
	}
	if dp.FundFrontLoad != nil {
		evt.FundFrontLoad = dp.GetFundFrontLoad()
	}
	if dp.FundBackLoad != nil {
		evt.FundBackLoad = dp.GetFundBackLoad()
	}
	if dp.FundBackLoadTimeInterval != nil {
		evt.FundBackLoadTimeInterval = dp.GetFundBackLoadTimeInterval()
	}
	if dp.FundManagementFee != nil {
		evt.FundManagementFee = dp.GetFundManagementFee()
	}
	if dp.FundClosed != nil {
		evt.FundClosed = dp.GetFundClosed()
	}
	if dp.FundClosedForNewInvestors != nil {
		evt.FundClosedForNewInvestors = dp.GetFundClosedForNewInvestors()
	}
	if dp.FundClosedForNewMoney != nil {
		evt.FundClosedForNewMoney = dp.GetFundClosedForNewMoney()
	}
	if dp.FundNotifyAmount != nil {
		evt.FundNotifyAmount = dp.GetFundNotifyAmount()
	}
	if dp.FundMinimumInitialPurchase != nil {
		evt.FundMinimumInitialPurchase = dp.GetFundMinimumInitialPurchase()
	}
	if dp.FundMinimumSubsequentPurchase != nil {
		evt.FundSubsequentMinimumPurchase = dp.GetFundMinimumSubsequentPurchase()
	}
	if dp.FundBlueSkyStates != nil {
		evt.FundBlueSkyStates = dp.GetFundBlueSkyStates()
	}
	if dp.FundBlueSkyTerritories != nil {
		evt.FundBlueSkyTerritories = dp.GetFundBlueSkyTerritories()
	}
	// getEnumTypeFromString(FundDistributionPolicyIndicator/FundAssetType,
	// ...): IBGO has no equivalent enum type, so the raw proto string
	// (the enum member name) is carried through as-is.
	if dp.FundDistributionPolicyIndicator != nil {
		evt.FundDistributionPolicyIndicator = dp.GetFundDistributionPolicyIndicator()
	}
	if dp.FundAssetType != nil {
		evt.FundAssetType = dp.GetFundAssetType()
	}

	if reasons := dp.GetIneligibilityReasonList(); len(reasons) > 0 {
		evt.IneligibilityReasonList = make([]event.IneligibilityReason, 0, len(reasons))
		for _, r := range reasons {
			evt.IneligibilityReasonList = append(evt.IneligibilityReasonList, event.IneligibilityReason{
				ID:          r.GetId(),
				Description: r.GetDescription(),
			})
		}
	}

	if dp.EventContract1 != nil {
		evt.EventContract1 = dp.GetEventContract1()
	}
	if dp.EventContractDescription1 != nil {
		evt.EventContractDescription1 = dp.GetEventContractDescription1()
	}
	if dp.EventContractDescription2 != nil {
		evt.EventContractDescription2 = dp.GetEventContractDescription2()
	}

	return evt
}
