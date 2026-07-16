package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the ACCOUNTS & POSITIONS-family protobuf encoders (tier
// 207): client_utils.py createAccountDataRequestProto,
// createManagedAccountsRequestProto, createPositionsRequestProto,
// createCancelPositionsRequestProto, createAccountSummaryRequestProto,
// createCancelAccountSummaryRequestProto, createPositionsMultiRequestProto,
// createCancelPositionsMultiRequestProto,
// createAccountUpdatesMultiRequestProto, and
// createCancelAccountUpdatesMultiRequestProto (all gated by
// MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS = 207).
//
// Presence-logic conventions mirror the official helpers exactly:
//   - Strings: emitted when non-empty (Python truthiness test).
//   - subscribe/ledgerAndNLV (bool): emitted only when true (Python
//     truthiness test skips false, the proto3 optional default).
//   - reqId (int): ALWAYS emitted — isValidIntValue(reqId) is true for any
//     value other than the UNSET_INTEGER sentinel, which Go callers never
//     pass. Matches the reqId handling in proto_encode_orders.go.
//   - The no-field requests (ManagedAccountsRequest, PositionsRequest,
//     CancelPositions) still marshal and frame a (zero-length) body, exactly
//     as the official client does for its empty proto messages.

// EncodeReqAccountUpdatesProto builds the protobuf-framed reqAccountUpdates
// (AccountDataRequest) message used at serverVersion >=
// MinServerVerProtobufAccountsPositions (207), porting
// client_utils.createAccountDataRequestProto.
func EncodeReqAccountUpdatesProto(subscribe bool, acctCode string) ([]byte, error) {
	req := &protopb.AccountDataRequest{}
	if subscribe {
		req.Subscribe = proto.Bool(true)
	}
	if acctCode != "" {
		req.AcctCode = proto.String(acctCode)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal AccountDataRequest: %w", err)
	}
	return FrameProto(MsgReqAccountData, body), nil
}

// EncodeReqManagedAcctsProto builds the protobuf-framed reqManagedAccts
// (ManagedAccountsRequest) message (client_utils.createManagedAccountsRequestProto
// — no fields).
func EncodeReqManagedAcctsProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.ManagedAccountsRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ManagedAccountsRequest: %w", err)
	}
	return FrameProto(MsgReqManagedAccts, body), nil
}

// EncodeReqPositionsProto builds the protobuf-framed reqPositions
// (PositionsRequest) message (client_utils.createPositionsRequestProto —
// no fields).
func EncodeReqPositionsProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.PositionsRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal PositionsRequest: %w", err)
	}
	return FrameProto(MsgReqPositions, body), nil
}

// EncodeCancelPositionsProto builds the protobuf-framed cancelPositions
// (CancelPositions) message (client_utils.createCancelPositionsRequestProto
// — no fields).
func EncodeCancelPositionsProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.CancelPositions{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelPositions: %w", err)
	}
	return FrameProto(MsgCancelPositions, body), nil
}

// EncodeReqAccountSummaryProto builds the protobuf-framed reqAccountSummary
// (AccountSummaryRequest) message, porting
// client_utils.createAccountSummaryRequestProto.
func EncodeReqAccountSummaryProto(reqID int, group, tags string) ([]byte, error) {
	req := &protopb.AccountSummaryRequest{
		ReqId: proto.Int32(int32(reqID)), // isValidIntValue: always for Go ints
	}
	if group != "" {
		req.Group = proto.String(group)
	}
	if tags != "" {
		req.Tags = proto.String(tags)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal AccountSummaryRequest: %w", err)
	}
	return FrameProto(MsgReqAccountSummary, body), nil
}

// EncodeCancelAccountSummaryProto builds the protobuf-framed
// cancelAccountSummary (CancelAccountSummary) message, porting
// client_utils.createCancelAccountSummaryRequestProto.
func EncodeCancelAccountSummaryProto(reqID int) ([]byte, error) {
	req := &protopb.CancelAccountSummary{
		ReqId: proto.Int32(int32(reqID)),
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelAccountSummary: %w", err)
	}
	return FrameProto(MsgCancelAccountSummary, body), nil
}

// EncodeReqPositionsMultiProto builds the protobuf-framed reqPositionsMulti
// (PositionsMultiRequest) message, porting
// client_utils.createPositionsMultiRequestProto.
func EncodeReqPositionsMultiProto(reqID int, account, modelCode string) ([]byte, error) {
	req := &protopb.PositionsMultiRequest{
		ReqId: proto.Int32(int32(reqID)),
	}
	if account != "" {
		req.Account = proto.String(account)
	}
	if modelCode != "" {
		req.ModelCode = proto.String(modelCode)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal PositionsMultiRequest: %w", err)
	}
	return FrameProto(MsgReqPositionsMulti, body), nil
}

// EncodeCancelPositionsMultiProto builds the protobuf-framed
// cancelPositionsMulti (CancelPositionsMulti) message, porting
// client_utils.createCancelPositionsMultiRequestProto.
func EncodeCancelPositionsMultiProto(reqID int) ([]byte, error) {
	req := &protopb.CancelPositionsMulti{
		ReqId: proto.Int32(int32(reqID)),
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelPositionsMulti: %w", err)
	}
	return FrameProto(MsgCancelPositionsMulti, body), nil
}

// EncodeReqAccountUpdatesMultiProto builds the protobuf-framed
// reqAccountUpdatesMulti (AccountUpdatesMultiRequest) message, porting
// client_utils.createAccountUpdatesMultiRequestProto.
func EncodeReqAccountUpdatesMultiProto(reqID int, account, modelCode string, ledgerAndNLV bool) ([]byte, error) {
	req := &protopb.AccountUpdatesMultiRequest{
		ReqId: proto.Int32(int32(reqID)),
	}
	if account != "" {
		req.Account = proto.String(account)
	}
	if modelCode != "" {
		req.ModelCode = proto.String(modelCode)
	}
	if ledgerAndNLV {
		req.LedgerAndNLV = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal AccountUpdatesMultiRequest: %w", err)
	}
	return FrameProto(MsgReqAccountUpdatesMulti, body), nil
}

// EncodeCancelAccountUpdatesMultiProto builds the protobuf-framed
// cancelAccountUpdatesMulti (CancelAccountUpdatesMulti) message, porting
// client_utils.createCancelAccountUpdatesMultiRequestProto.
func EncodeCancelAccountUpdatesMultiProto(reqID int) ([]byte, error) {
	req := &protopb.CancelAccountUpdatesMulti{
		ReqId: proto.Int32(int32(reqID)),
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelAccountUpdatesMulti: %w", err)
	}
	return FrameProto(MsgCancelAccountUpdatesMulti, body), nil
}
