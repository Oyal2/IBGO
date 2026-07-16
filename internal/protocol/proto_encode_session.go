package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the session/handshake/display-group-family protobuf
// encoders (tier 213, MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_3 = 213):
// client_utils.py createIdsRequestProto, createCurrentTimeRequestProto,
// createCurrentTimeInMillisRequestProto, createStartApiRequestProto,
// createSetServerLogLevelRequestProto, createVerifyRequestProto,
// createVerifyMessageRequestProto, createQueryDisplayGroupsRequestProto,
// createSubscribeToGroupEventsRequestProto,
// createUpdateDisplayGroupRequestProto,
// createUnsubscribeFromGroupEventsRequestProto,
// createMarketDepthExchangesRequestProto.
//
// Presence logic, matching each create*Proto helper field-by-field:
//   - numIds/clientId/logLevel/reqId/groupId: isValidIntValue-gated.
//   - optionalCapabilities/apiName/apiVersion/apiData/contractInfo: emitted
//     when non-empty.
//   - createCurrentTimeRequestProto/createCurrentTimeInMillisRequestProto/
//     createMarketDepthExchangesRequestProto carry no fields at all.
//
// EncodeStartApiProto is the odd one out: startApi carries no reqId field
// anywhere in either the legacy or protobuf encoding — unique among every
// message in this migration. client/handshake.go (actually
// internal/transport/handshake.go — see sendStartAPI) is the only caller;
// this function only builds the wire bytes, it does not decide when to use
// them (that gate lives in the handshake code itself, mirroring client.py's
// inline `if self.useProtoBuf(OUT.START_API):` check inside startApi()
// rather than a uniform per-message branch).

// EncodeReqIDsProto builds the protobuf-framed reqIds message
// (client_utils.createIdsRequestProto).
func EncodeReqIDsProto(numIds int) ([]byte, error) {
	req := &protopb.IdsRequest{}
	if isValidIntValue(numIds) {
		req.NumIds = proto.Int32(int32(numIds))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal IdsRequest: %w", err)
	}
	return FrameProto(MsgReqIDs, body), nil
}

// EncodeReqCurrentTimeProto builds the protobuf-framed reqCurrentTime
// message (client_utils.createCurrentTimeRequestProto — no fields).
func EncodeReqCurrentTimeProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.CurrentTimeRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CurrentTimeRequest: %w", err)
	}
	return FrameProto(MsgReqCurrentTime, body), nil
}

// EncodeReqCurrentTimeInMillisProto builds the protobuf-framed
// reqCurrentTimeInMillis message
// (client_utils.createCurrentTimeInMillisRequestProto — no fields).
func EncodeReqCurrentTimeInMillisProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.CurrentTimeInMillisRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CurrentTimeInMillisRequest: %w", err)
	}
	return FrameProto(MsgReqCurrentTimeInMillis, body), nil
}

// EncodeStartApiProto builds the protobuf-framed startApi message
// (client_utils.createStartApiRequestProto). Unlike every other message in
// this migration, it carries no reqId field. See the file header for the
// handshake integration note.
func EncodeStartApiProto(clientID int, optionalCapabilities string) ([]byte, error) {
	req := &protopb.StartApiRequest{}
	if isValidIntValue(clientID) {
		req.ClientId = proto.Int32(int32(clientID))
	}
	if optionalCapabilities != "" {
		req.OptionalCapabilities = proto.String(optionalCapabilities)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal StartApiRequest: %w", err)
	}
	return FrameProto(MsgStartAPI, body), nil
}

// EncodeSetServerLogLevelProto builds the protobuf-framed
// setServerLogLevel message (client_utils.createSetServerLogLevelRequestProto).
// Fire-and-forget: the server sends no response, protobuf or otherwise.
func EncodeSetServerLogLevelProto(logLevel int) ([]byte, error) {
	req := &protopb.SetServerLogLevelRequest{}
	if isValidIntValue(logLevel) {
		req.LogLevel = proto.Int32(int32(logLevel))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal SetServerLogLevelRequest: %w", err)
	}
	return FrameProto(MsgSetServerLogLevel, body), nil
}

// EncodeVerifyRequestProto builds the protobuf-framed verifyRequest message
// (client_utils.createVerifyRequestProto).
func EncodeVerifyRequestProto(apiName, apiVersion string) ([]byte, error) {
	req := &protopb.VerifyRequest{}
	if apiName != "" {
		req.ApiName = proto.String(apiName)
	}
	if apiVersion != "" {
		req.ApiVersion = proto.String(apiVersion)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal VerifyRequest: %w", err)
	}
	return FrameProto(MsgVerifyRequest, body), nil
}

// EncodeVerifyMessageProto builds the protobuf-framed verifyMessage message
// (client_utils.createVerifyMessageRequestProto).
func EncodeVerifyMessageProto(apiData string) ([]byte, error) {
	req := &protopb.VerifyMessageRequest{}
	if apiData != "" {
		req.ApiData = proto.String(apiData)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal VerifyMessageRequest: %w", err)
	}
	return FrameProto(MsgVerifyMessage, body), nil
}

// EncodeQueryDisplayGroupsProto builds the protobuf-framed
// queryDisplayGroups message (client_utils.createQueryDisplayGroupsRequestProto).
func EncodeQueryDisplayGroupsProto(reqID int) ([]byte, error) {
	req := &protopb.QueryDisplayGroupsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal QueryDisplayGroupsRequest: %w", err)
	}
	return FrameProto(MsgQueryDisplayGroups, body), nil
}

// EncodeSubscribeToGroupEventsProto builds the protobuf-framed
// subscribeToGroupEvents message
// (client_utils.createSubscribeToGroupEventsRequestProto).
func EncodeSubscribeToGroupEventsProto(reqID, groupID int) ([]byte, error) {
	req := &protopb.SubscribeToGroupEventsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if isValidIntValue(groupID) {
		req.GroupId = proto.Int32(int32(groupID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal SubscribeToGroupEventsRequest: %w", err)
	}
	return FrameProto(MsgSubscribeToGroupEvents, body), nil
}

// EncodeUpdateDisplayGroupProto builds the protobuf-framed
// updateDisplayGroup message (client_utils.createUpdateDisplayGroupRequestProto).
func EncodeUpdateDisplayGroupProto(reqID int, contractInfo string) ([]byte, error) {
	req := &protopb.UpdateDisplayGroupRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if contractInfo != "" {
		req.ContractInfo = proto.String(contractInfo)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal UpdateDisplayGroupRequest: %w", err)
	}
	return FrameProto(MsgUpdateDisplayGroup, body), nil
}

// EncodeUnsubscribeFromGroupEventsProto builds the protobuf-framed
// unsubscribeFromGroupEvents message
// (client_utils.createUnsubscribeFromGroupEventsRequestProto).
func EncodeUnsubscribeFromGroupEventsProto(reqID int) ([]byte, error) {
	req := &protopb.UnsubscribeFromGroupEventsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal UnsubscribeFromGroupEventsRequest: %w", err)
	}
	return FrameProto(MsgUnsubscribeFromGroupEvents, body), nil
}

// EncodeReqMktDepthExchangesProto builds the protobuf-framed
// reqMktDepthExchanges message
// (client_utils.createMarketDepthExchangesRequestProto — no fields).
func EncodeReqMktDepthExchangesProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.MarketDepthExchangesRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MarketDepthExchangesRequest: %w", err)
	}
	return FrameProto(MsgReqMktDepthExchanges, body), nil
}
