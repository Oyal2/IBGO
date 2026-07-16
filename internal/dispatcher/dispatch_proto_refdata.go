package dispatcher

import (
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// This file ports the reference-data-family incoming protobuf decoders
// (tier 212): decoder.py processSecurityDefinitionOptionParameterMsgProtoBuf,
// processSecurityDefinitionOptionParameterEndMsgProtoBuf,
// processSoftDollarTiersMsgProtoBuf, processFamilyCodesMsgProtoBuf,
// processSymbolSamplesMsgProtoBuf, processSmartComponentsMsgProtoBuf,
// processMarketRuleMsgProtoBuf, and processUserInfoMsgProtoBuf (the last is
// the response to the tier-212 reqUserInfo request, decoded here for
// completeness even though it rides IN 107 rather than a tier-212-specific
// message ID).
//
// Absent-reqId convention: several of these messages mirror decoder.py's
// `reqId if HasField('reqId') else NO_VALID_ID` (-1); this file uses -1
// directly rather than importing a NO_VALID_ID constant, matching
// dispatch_proto_fa.go's handleReplaceFAEndProto.

// handleSecurityDefOptParamsProto mirrors decoder.py
// processSecurityDefinitionOptionParameterMsgProtoBuf (IN 75,
// SECURITY_DEFINITION_OPTION_PARAMETER). The official decoder dedups
// expirations/strikes into Python set()s; this preserves IBGO's existing
// plain []string/[]float64 event shape (event.OptionChainParams, unchanged
// from the legacy decoder) and only dedups the values, keeping first-seen
// order for determinism.
func (md *MessageDispatcher) handleSecurityDefOptParamsProto(body []byte) {
	var msg protopb.SecDefOptParameter
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal SecDefOptParameter proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	evt := event.OptionChainParams{
		ReqID:           reqID,
		Exchange:        msg.GetExchange(),
		UnderlyingConID: int(msg.GetUnderlyingConId()),
		TradingClass:    msg.GetTradingClass(),
		Multiplier:      msg.GetMultiplier(),
		Timestamp:       time.Now(),
	}

	if exps := msg.GetExpirations(); len(exps) > 0 {
		seen := make(map[string]struct{}, len(exps))
		evt.Expirations = make([]string, 0, len(exps))
		for _, e := range exps {
			if _, ok := seen[e]; ok {
				continue
			}
			seen[e] = struct{}{}
			evt.Expirations = append(evt.Expirations, e)
		}
	}
	if strikes := msg.GetStrikes(); len(strikes) > 0 {
		seen := make(map[float64]struct{}, len(strikes))
		evt.Strikes = make([]float64, 0, len(strikes))
		for _, s := range strikes {
			if _, ok := seen[s]; ok {
				continue
			}
			seen[s] = struct{}{}
			evt.Strikes = append(evt.Strikes, s)
		}
	}

	send(md.ctx, md.ch.OptionChains, evt)
}

// handleSecurityDefOptParamsEndProto mirrors decoder.py
// processSecurityDefinitionOptionParameterEndMsgProtoBuf (IN 76,
// SECURITY_DEFINITION_OPTION_PARAMETER_END).
func (md *MessageDispatcher) handleSecurityDefOptParamsEndProto(body []byte) {
	var msg protopb.SecDefOptParameterEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal SecDefOptParameterEnd proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	send(md.ctx, md.ch.OptionChains, event.OptionChainParams{
		ReqID:     reqID,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleSoftDollarTiersProto mirrors decoder.py
// processSoftDollarTiersMsgProtoBuf (IN 77, SOFT_DOLLAR_TIERS) +
// decoder_utils.decodeSoftDollarTier. decodeSoftDollarTier only returns nil
// for a nil *SoftDollarTierProto input, which never occurs for an entry
// already present in the repeated field, so every tier is kept (the
// official `if tier is not None` guard is unreachable here for the same
// reason).
func (md *MessageDispatcher) handleSoftDollarTiersProto(body []byte) {
	var msg protopb.SoftDollarTiers
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal SoftDollarTiers proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	tiers := make([]order.SoftDollarTier, 0, len(msg.GetSoftDollarTiers()))
	for _, tp := range msg.GetSoftDollarTiers() {
		tiers = append(tiers, order.SoftDollarTier{
			Name:        tp.GetName(),
			Value:       tp.GetValue(),
			DisplayName: tp.GetDisplayName(),
		})
	}

	send(md.ctx, md.ch.SoftDollarTiers, event.SoftDollarTiers{
		ReqID:     reqID,
		Tiers:     tiers,
		Timestamp: time.Now(),
	})
}

// handleFamilyCodesProto mirrors decoder.py processFamilyCodesMsgProtoBuf
// (IN 78, FAMILY_CODES) + decoder_utils.decodeFamilyCode. Proto fields
// accountId/familyCode map onto event.FamilyCode's existing AccountID/
// FamilyCode fields (matching the legacy handler's field names exactly).
func (md *MessageDispatcher) handleFamilyCodesProto(body []byte) {
	var msg protopb.FamilyCodes
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal FamilyCodes proto", "err", err)
		return
	}
	codes := make([]event.FamilyCode, 0, len(msg.GetFamilyCodes()))
	for _, fp := range msg.GetFamilyCodes() {
		codes = append(codes, event.FamilyCode{
			AccountID:  fp.GetAccountId(),
			FamilyCode: fp.GetFamilyCode(),
		})
	}
	send(md.ctx, md.ch.FamilyCodes, event.FamilyCodes{
		Codes:     codes,
		Timestamp: time.Now(),
	})
}

// handleSymbolSamplesProto mirrors decoder.py processSymbolSamplesMsgProtoBuf
// (IN 79, SYMBOL_SAMPLES): a 2-level nested repeated structure
// (contractDescriptions, each with its own repeated derivativeSecTypes and
// an embedded Contract). Reuses decodeContractProto (dispatch_proto_orders.go)
// rather than hand-rolling a partial contract decode.
func (md *MessageDispatcher) handleSymbolSamplesProto(body []byte) {
	var msg protopb.SymbolSamples
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal SymbolSamples proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	descs := msg.GetContractDescriptions()
	descriptions := make([]event.ContractDescription, 0, len(descs))
	for _, cdp := range descs {
		var desc event.ContractDescription
		if cp := cdp.GetContract(); cp != nil {
			desc.Contract = decodeContractProto(cp)
		}
		if types := cdp.GetDerivativeSecTypes(); len(types) > 0 {
			desc.DerivativeSecTypes = append([]string(nil), types...)
		}
		descriptions = append(descriptions, desc)
	}

	send(md.ctx, md.ch.SymbolSamples, event.SymbolSamples{
		ReqID:        reqID,
		Descriptions: descriptions,
		Timestamp:    time.Now(),
	})
}

// handleSmartComponentsProto mirrors decoder.py
// processSmartComponentsMsgProtoBuf (IN 82, SMART_COMPONENTS) +
// decoder_utils.decodeSmartComponents. The official helper builds a
// map[bitNumber](exchange, exchangeLetter) — decodeSmartComponentsProto
// below reproduces that exactly, including the exchangeLetter " " (single
// space, not "") default sentinel for an absent field. For channel-shape
// parity with IBGO's existing (Phase 3) legacy SmartComponents decoder —
// which, like the official non-proto processSmartComponents, delivers a
// plain ordered []event.SmartComponent — the map is then flattened into a
// slice sorted by bitNumber (deterministic; map iteration order is not).
func (md *MessageDispatcher) handleSmartComponentsProto(body []byte) {
	var msg protopb.SmartComponents
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal SmartComponents proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	m := decodeSmartComponentsProto(msg.GetSmartComponents())
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	components := make([]event.SmartComponent, 0, len(m))
	for _, k := range keys {
		components = append(components, m[k])
	}

	send(md.ctx, md.ch.SmartComponents, event.SmartComponents{
		ReqID:      reqID,
		Components: components,
		Timestamp:  time.Now(),
	})
}

// decodeSmartComponentsProto mirrors decoder_utils.decodeSmartComponents
// exactly: a map keyed by bitNumber, later entries for a duplicate
// bitNumber overwriting earlier ones (Python dict-assignment semantics).
// Absent bitNumber defaults to 0 and absent exchange to "" — both already
// the proto3 zero value returned by Get*, so no explicit presence check is
// needed for them. Absent exchangeLetter is the trap: it defaults to a
// single space " ", NOT "", and DOES need an explicit presence check since
// the proto3 zero value for a string is "".
func decodeSmartComponentsProto(components []*protopb.SmartComponent) map[int32]event.SmartComponent {
	m := make(map[int32]event.SmartComponent, len(components))
	for _, cp := range components {
		bitNumber := cp.GetBitNumber()
		sc := event.SmartComponent{
			BitNumber:      int(bitNumber),
			Exchange:       cp.GetExchange(),
			ExchangeLetter: " ",
		}
		if cp.ExchangeLetter != nil {
			sc.ExchangeLetter = cp.GetExchangeLetter()
		}
		m[bitNumber] = sc
	}
	return m
}

// handleMarketRuleProto mirrors decoder.py processMarketRuleMsgProtoBuf
// (IN 93, MARKET_RULE) + decoder_utils.decodePriceIncrement. marketRuleId
// (absent -> 0, matching the official `if HasField else 0`) is the
// correlation key; there is no reqId on this message (same as the legacy
// wire and the outgoing EncodeReqMarketRuleProto).
func (md *MessageDispatcher) handleMarketRuleProto(body []byte) {
	var msg protopb.MarketRule
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal MarketRule proto", "err", err)
		return
	}
	ruleID := 0
	if msg.MarketRuleId != nil {
		ruleID = int(msg.GetMarketRuleId())
	}

	increments := make([]event.PriceIncrement, 0, len(msg.GetPriceIncrements()))
	for _, pp := range msg.GetPriceIncrements() {
		increments = append(increments, event.PriceIncrement{
			LowEdge:   pp.GetLowEdge(),
			Increment: pp.GetIncrement(),
		})
	}

	send(md.ctx, md.ch.MarketRules, event.MarketRule{
		RuleID:     ruleID,
		Increments: increments,
		Timestamp:  time.Now(),
	})
}

// handleUserInfoProto mirrors decoder.py processUserInfoMsgProtoBuf
// (IN 107, USER_INFO), the response to the tier-212 reqUserInfo request.
func (md *MessageDispatcher) handleUserInfoProto(body []byte) {
	var msg protopb.UserInfo
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal UserInfo proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	send(md.ctx, md.ch.System, event.System{
		Type:      event.SystemTypeUserInfo,
		ReqID:     reqID,
		Message:   msg.GetWhiteBrandingId(),
		Timestamp: time.Now(),
	})
}
