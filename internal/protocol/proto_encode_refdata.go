package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the reference-data-family protobuf encoders (tier 212,
// MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_2 = 212): client_utils.py
// createSecDefOptParamsRequestProto, createSoftDollarTiersRequestProto,
// createFamilyCodesRequestProto, createMatchingSymbolsRequestProto,
// createSmartComponentsRequestProto, createMarketRuleRequestProto,
// createUserInfoRequestProto.
//
// Presence logic, matching each create*Proto helper field-by-field:
//   - reqId/underlyingConId/groupId/marketRuleId: isValidIntValue-gated.
//   - underlyingSymbol/futFopExchange/underlyingSecType/pattern/bboExchange:
//     emitted when non-empty.
//   - createSecDefOptParamsRequestProto builds discrete scalar fields, NOT
//     a Contract sub-message (unlike most other contract-bearing requests) —
//     it takes underlyingSymbol/futFopExchange/underlyingSecType/
//     underlyingConId directly, matching IBGO's existing
//     ReqSecDefOptParams(ctx, underlyingSymbol, futFopExchange,
//     underlyingSecType, underlyingConID) signature.
//   - createFamilyCodesRequestProto carries no fields at all.
//   - createMarketRuleRequestProto has NO reqId; marketRuleId is itself the
//     correlation key on the response (matching the legacy encoder, which
//     also carries no reqId for this message).

// EncodeReqSecDefOptParamsProto builds the protobuf-framed
// reqSecDefOptParams message (client_utils.createSecDefOptParamsRequestProto).
func EncodeReqSecDefOptParamsProto(reqID int, underlyingSymbol, futFopExchange, underlyingSecType string, underlyingConID int) ([]byte, error) {
	req := &protopb.SecDefOptParamsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if underlyingSymbol != "" {
		req.UnderlyingSymbol = proto.String(underlyingSymbol)
	}
	if futFopExchange != "" {
		req.FutFopExchange = proto.String(futFopExchange)
	}
	if underlyingSecType != "" {
		req.UnderlyingSecType = proto.String(underlyingSecType)
	}
	if isValidIntValue(underlyingConID) {
		req.UnderlyingConId = proto.Int32(int32(underlyingConID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal SecDefOptParamsRequest: %w", err)
	}
	return FrameProto(MsgReqSecDefOptParams, body), nil
}

// EncodeReqSoftDollarTiersProto builds the protobuf-framed
// reqSoftDollarTiers message (client_utils.createSoftDollarTiersRequestProto).
func EncodeReqSoftDollarTiersProto(reqID int) ([]byte, error) {
	req := &protopb.SoftDollarTiersRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal SoftDollarTiersRequest: %w", err)
	}
	return FrameProto(MsgReqSoftDollarTiers, body), nil
}

// EncodeReqFamilyCodesProto builds the protobuf-framed reqFamilyCodes
// message (client_utils.createFamilyCodesRequestProto — no fields).
func EncodeReqFamilyCodesProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.FamilyCodesRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal FamilyCodesRequest: %w", err)
	}
	return FrameProto(MsgReqFamilyCodes, body), nil
}

// EncodeReqMatchingSymbolsProto builds the protobuf-framed
// reqMatchingSymbols message (client_utils.createMatchingSymbolsRequestProto).
func EncodeReqMatchingSymbolsProto(reqID int, pattern string) ([]byte, error) {
	req := &protopb.MatchingSymbolsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if pattern != "" {
		req.Pattern = proto.String(pattern)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MatchingSymbolsRequest: %w", err)
	}
	return FrameProto(MsgReqMatchingSymbols, body), nil
}

// EncodeReqSmartComponentsProto builds the protobuf-framed
// reqSmartComponents message (client_utils.createSmartComponentsRequestProto).
func EncodeReqSmartComponentsProto(reqID int, bboExchange string) ([]byte, error) {
	req := &protopb.SmartComponentsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if bboExchange != "" {
		req.BboExchange = proto.String(bboExchange)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal SmartComponentsRequest: %w", err)
	}
	return FrameProto(MsgReqSmartComponents, body), nil
}

// EncodeReqMarketRuleProto builds the protobuf-framed reqMarketRule message
// (client_utils.createMarketRuleRequestProto). Note: no reqId — marketRuleId
// itself is the correlation key, matching the legacy encoder.
func EncodeReqMarketRuleProto(marketRuleID int) ([]byte, error) {
	req := &protopb.MarketRuleRequest{}
	if isValidIntValue(marketRuleID) {
		req.MarketRuleId = proto.Int32(int32(marketRuleID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MarketRuleRequest: %w", err)
	}
	return FrameProto(MsgReqMarketRule, body), nil
}

// EncodeReqUserInfoProto builds the protobuf-framed reqUserInfo message
// (client_utils.createUserInfoRequestProto).
func EncodeReqUserInfoProto(reqID int) ([]byte, error) {
	req := &protopb.UserInfoRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal UserInfoRequest: %w", err)
	}
	return FrameProto(MsgReqUserInfo, body), nil
}
