package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the FA/exercise/calc-family protobuf encoders (tier 211,
// MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_1 = 211): client_utils.py
// createFARequestProto, createFAReplaceProto,
// createExerciseOptionsRequestProto,
// createCalculateImpliedVolatilityRequestProto,
// createCancelCalculateImpliedVolatilityProto,
// createCalculateOptionPriceRequestProto,
// createCancelCalculateOptionPriceProto.
//
// Presence logic, matching each create*Proto helper field-by-field:
//   - reqId/orderId/faDataType/exerciseAction/exerciseQuantity: isValidIntValue
//     (unset sentinel unsetInt, never a real field value).
//   - optionPrice/underPrice/volatility: isValidFloatValue (unset sentinel
//     unsetFloat == UNSET_DOUBLE == math.MaxFloat64). Unlike the Strike-style
//     "0 means unset" convention used by contractToProto/orderToProto
//     elsewhere, these calc fields have no such convention in IBGO's client
//     API (callers always pass a real price/volatility), so 0.0 is emitted
//     like any other real value — only the UNSET_DOUBLE sentinel is skipped.
//   - xml/account/manualOrderTime/customerAccount: emitted when non-empty.
//   - override/professionalCustomer: emitted only when true.
//   - contract: createContractProto never returns nil, so the (possibly
//     empty) sub-message is always attached — same convention as
//     EncodePlaceOrderProto's always-present Contract/Order/AttachedOrders.
//   - impliedVolatilityOptions/optionPriceOptions (TagValueList): IBGO's
//     ReqCalcImpliedVolatility/ReqCalcOptionPrice accept no TagValueList
//     parameter (the legacy encoder always sends an empty string for this
//     field, mirroring client.py's `if implVolOptions: raise
//     NotImplementedError`), so the map field is always left unset here.

// unsetFloat is IB's UNSET_DOUBLE sentinel (== math.MaxFloat64 ==
// order.UnsetFloat). Kept as an untyped-safe named float64 constant so this
// file does not need to import the order package solely for the sentinel.
const unsetFloat = 1.7976931348623157e+308

// isValidFloatValue mirrors ibapi.utils.isValidFloatValue: a float is a
// real value (and so is emitted) unless it equals UNSET_DOUBLE.
func isValidFloatValue(v float64) bool { return v != unsetFloat }

// EncodeReqFAProto builds the protobuf-framed requestFA message
// (client_utils.createFARequestProto).
func EncodeReqFAProto(faDataType int) ([]byte, error) {
	req := &protopb.FARequest{}
	if isValidIntValue(faDataType) {
		req.FaDataType = proto.Int32(int32(faDataType))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal FARequest: %w", err)
	}
	return FrameProto(MsgReqFA, body), nil
}

// EncodeReplaceFAProto builds the protobuf-framed replaceFA message
// (client_utils.createFAReplaceProto).
func EncodeReplaceFAProto(reqID int, faDataType int, xml string) ([]byte, error) {
	req := &protopb.FAReplace{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if isValidIntValue(faDataType) {
		req.FaDataType = proto.Int32(int32(faDataType))
	}
	if xml != "" {
		req.Xml = proto.String(xml)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal FAReplace: %w", err)
	}
	return FrameProto(MsgReplaceFA, body), nil
}

// EncodeExerciseOptionsProto builds the protobuf-framed exerciseOptions
// message (client_utils.createExerciseOptionsRequestProto). It reuses
// contractToProto with a nil *order.Order (exerciseOptions has no per-leg
// combo pricing context, matching the official call site's `order=None`).
func EncodeExerciseOptionsProto(orderID int, con contract.Contract, exerciseAction, exerciseQuantity int, account string, override bool, manualOrderTime, customerAccount string, professionalCustomer bool) ([]byte, error) {
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req := &protopb.ExerciseOptionsRequest{Contract: cp}
	if isValidIntValue(orderID) {
		req.OrderId = proto.Int32(int32(orderID))
	}
	if isValidIntValue(exerciseAction) {
		req.ExerciseAction = proto.Int32(int32(exerciseAction))
	}
	if isValidIntValue(exerciseQuantity) {
		req.ExerciseQuantity = proto.Int32(int32(exerciseQuantity))
	}
	if account != "" {
		req.Account = proto.String(account)
	}
	if override {
		req.Override = proto.Bool(true)
	}
	if manualOrderTime != "" {
		req.ManualOrderTime = proto.String(manualOrderTime)
	}
	if customerAccount != "" {
		req.CustomerAccount = proto.String(customerAccount)
	}
	if professionalCustomer {
		req.ProfessionalCustomer = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ExerciseOptionsRequest: %w", err)
	}
	return FrameProto(MsgExerciseOptions, body), nil
}

// EncodeReqCalcImpliedVolatilityProto builds the protobuf-framed
// calculateImpliedVolatility message
// (client_utils.createCalculateImpliedVolatilityRequestProto).
func EncodeReqCalcImpliedVolatilityProto(reqID int, con contract.Contract, optionPrice, underPrice float64) ([]byte, error) {
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req := &protopb.CalculateImpliedVolatilityRequest{Contract: cp}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if isValidFloatValue(optionPrice) {
		req.OptionPrice = proto.Float64(optionPrice)
	}
	if isValidFloatValue(underPrice) {
		req.UnderPrice = proto.Float64(underPrice)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CalculateImpliedVolatilityRequest: %w", err)
	}
	return FrameProto(MsgReqCalcImpliedVolat, body), nil
}

// EncodeCancelCalcImpliedVolatilityProto builds the protobuf-framed
// cancelCalculateImpliedVolatility message
// (client_utils.createCancelCalculateImpliedVolatilityProto).
func EncodeCancelCalcImpliedVolatilityProto(reqID int) ([]byte, error) {
	req := &protopb.CancelCalculateImpliedVolatility{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelCalculateImpliedVolatility: %w", err)
	}
	return FrameProto(MsgCancelCalcImpliedVolat, body), nil
}

// EncodeReqCalcOptionPriceProto builds the protobuf-framed
// calculateOptionPrice message
// (client_utils.createCalculateOptionPriceRequestProto).
func EncodeReqCalcOptionPriceProto(reqID int, con contract.Contract, volatility, underPrice float64) ([]byte, error) {
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req := &protopb.CalculateOptionPriceRequest{Contract: cp}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if isValidFloatValue(volatility) {
		req.Volatility = proto.Float64(volatility)
	}
	if isValidFloatValue(underPrice) {
		req.UnderPrice = proto.Float64(underPrice)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CalculateOptionPriceRequest: %w", err)
	}
	return FrameProto(MsgReqCalcOptionPrice, body), nil
}

// EncodeCancelCalcOptionPriceProto builds the protobuf-framed
// cancelCalculateOptionPrice message
// (client_utils.createCancelCalculateOptionPriceProto).
func EncodeCancelCalcOptionPriceProto(reqID int) ([]byte, error) {
	req := &protopb.CancelCalculateOptionPrice{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelCalculateOptionPrice: %w", err)
	}
	return FrameProto(MsgCancelCalcOptionPrice, body), nil
}
