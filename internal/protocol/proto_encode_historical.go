package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the HISTORICAL-DATA-family protobuf encoders (tier 208):
// client_utils.createHistoricalDataRequestProto / createCancelHistoricalDataProto
// / createRealTimeBarsRequestProto / createCancelRealTimeBarsProto /
// createHeadTimestampRequestProto / createCancelHeadTimestampProto /
// createHistogramDataRequestProto / createCancelHistogramDataProto /
// createHistoricalTicksRequestProto / createTickByTickRequestProto /
// createCancelTickByTickProto, gated by
// MIN_SERVER_VER_PROTOBUF_HISTORICAL_DATA (common.py PROTOBUF_MSG_IDS).
//
// Every request's contract sub-message is built via the shared
// contractToProto helper (proto_encode_orders.go) with no order context
// (ord = nil), matching the official helpers' createContractProto(contract,
// None) calls.
//
// Presence logic mirrors the official helpers field by field: reqId is
// gated by isValidIntValue (always true for IBGO's NextReqID()-issued
// values); strings are set when non-empty; bools are set only when true
// (proto3 optional false is the official default, produced by the same
// truthiness test the official helper uses); numeric fields whose Python
// default is a real value (barSize, numberOfTicks, formatDate) are set via
// isValidIntValue, which is also true for 0 — matching the legacy encoder,
// which always emits these unconditionally. The optional TagValueList
// parameters (chartOptions / realTimeBarsOptions / miscOptions) have no
// IBGO client-layer equivalent (the legacy encoders hardcode an empty
// options string for all three), so the corresponding proto maps are always
// nil/absent, exactly as tagValuesToProtoMap(nil) produces.
//
// Note: OUT.CANCEL_HISTORICAL_TICKS has no entry in PROTOBUF_MSG_IDS, so
// there is no EncodeCancelHistoricalTicksProto here — that request stays
// legacy-encoded at every server version.

// EncodeReqHistoricalDataProto builds the protobuf-framed reqHistoricalData
// message used at serverVersion >= MinServerVerProtobufHistoricalData (208),
// porting client_utils.createHistoricalDataRequestProto.
func EncodeReqHistoricalDataProto(reqID int, con contract.Contract,
	endDateTime, duration, barSizeSetting, whatToShow string,
	useRTH bool, formatDate int, keepUpToDate bool) ([]byte, error) {

	req := &protopb.HistoricalDataRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if endDateTime != "" {
		req.EndDateTime = proto.String(endDateTime)
	}
	if duration != "" {
		req.Duration = proto.String(duration)
	}
	if barSizeSetting != "" {
		req.BarSizeSetting = proto.String(barSizeSetting)
	}
	if whatToShow != "" {
		req.WhatToShow = proto.String(whatToShow)
	}
	if useRTH {
		req.UseRTH = proto.Bool(true)
	}
	if isValidIntValue(formatDate) {
		req.FormatDate = proto.Int32(int32(formatDate))
	}
	if keepUpToDate {
		req.KeepUpToDate = proto.Bool(true)
	}
	req.ChartOptions = tagValuesToProtoMap(nil)

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal HistoricalDataRequest: %w", err)
	}
	return FrameProto(MsgReqHistoricalData, body), nil
}

// EncodeCancelHistoricalDataProto builds the protobuf-framed
// cancelHistoricalData message (client_utils.createCancelHistoricalDataProto).
func EncodeCancelHistoricalDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelHistoricalData{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelHistoricalData: %w", err)
	}
	return FrameProto(MsgCancelHistoricalData, body), nil
}

// EncodeReqRealTimeBarsProto builds the protobuf-framed reqRealTimeBars
// message (client_utils.createRealTimeBarsRequestProto).
func EncodeReqRealTimeBarsProto(reqID int, con contract.Contract,
	barSize int, whatToShow string, useRTH bool) ([]byte, error) {

	req := &protopb.RealTimeBarsRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if isValidIntValue(barSize) {
		req.BarSize = proto.Int32(int32(barSize))
	}
	if whatToShow != "" {
		req.WhatToShow = proto.String(whatToShow)
	}
	if useRTH {
		req.UseRTH = proto.Bool(true)
	}
	req.RealTimeBarsOptions = tagValuesToProtoMap(nil)

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal RealTimeBarsRequest: %w", err)
	}
	return FrameProto(MsgReqRealTimeBars, body), nil
}

// EncodeCancelRealTimeBarsProto builds the protobuf-framed
// cancelRealTimeBars message (client_utils.createCancelRealTimeBarsProto).
func EncodeCancelRealTimeBarsProto(reqID int) ([]byte, error) {
	req := &protopb.CancelRealTimeBars{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelRealTimeBars: %w", err)
	}
	return FrameProto(MsgCancelRealTimeBars, body), nil
}

// EncodeReqHeadTimestampProto builds the protobuf-framed reqHeadTimestamp
// message (client_utils.createHeadTimestampRequestProto).
func EncodeReqHeadTimestampProto(reqID int, con contract.Contract,
	whatToShow string, useRTH bool, formatDate int) ([]byte, error) {

	req := &protopb.HeadTimestampRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if whatToShow != "" {
		req.WhatToShow = proto.String(whatToShow)
	}
	if useRTH {
		req.UseRTH = proto.Bool(true)
	}
	if isValidIntValue(formatDate) {
		req.FormatDate = proto.Int32(int32(formatDate))
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal HeadTimestampRequest: %w", err)
	}
	return FrameProto(MsgReqHeadTimestamp, body), nil
}

// EncodeCancelHeadTimestampProto builds the protobuf-framed
// cancelHeadTimestamp message (client_utils.createCancelHeadTimestampProto).
func EncodeCancelHeadTimestampProto(reqID int) ([]byte, error) {
	req := &protopb.CancelHeadTimestamp{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelHeadTimestamp: %w", err)
	}
	return FrameProto(MsgCancelHeadTimestamp, body), nil
}

// EncodeReqHistogramDataProto builds the protobuf-framed reqHistogramData
// message (client_utils.createHistogramDataRequestProto).
func EncodeReqHistogramDataProto(reqID int, con contract.Contract,
	useRTH bool, timePeriod string) ([]byte, error) {

	req := &protopb.HistogramDataRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if useRTH {
		req.UseRTH = proto.Bool(true)
	}
	if timePeriod != "" {
		req.TimePeriod = proto.String(timePeriod)
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal HistogramDataRequest: %w", err)
	}
	return FrameProto(MsgReqHistogramData, body), nil
}

// EncodeCancelHistogramDataProto builds the protobuf-framed
// cancelHistogramData message (client_utils.createCancelHistogramDataProto).
func EncodeCancelHistogramDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelHistogramData{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelHistogramData: %w", err)
	}
	return FrameProto(MsgCancelHistogramData, body), nil
}

// EncodeReqHistoricalTicksProto builds the protobuf-framed
// reqHistoricalTicks message (client_utils.createHistoricalTicksRequestProto).
func EncodeReqHistoricalTicksProto(reqID int, con contract.Contract,
	startDateTime, endDateTime string, numberOfTicks int,
	whatToShow string, useRTH bool, ignoreSize bool) ([]byte, error) {

	req := &protopb.HistoricalTicksRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if startDateTime != "" {
		req.StartDateTime = proto.String(startDateTime)
	}
	if endDateTime != "" {
		req.EndDateTime = proto.String(endDateTime)
	}
	if isValidIntValue(numberOfTicks) {
		req.NumberOfTicks = proto.Int32(int32(numberOfTicks))
	}
	if whatToShow != "" {
		req.WhatToShow = proto.String(whatToShow)
	}
	if useRTH {
		req.UseRTH = proto.Bool(true)
	}
	if ignoreSize {
		req.IgnoreSize = proto.Bool(true)
	}
	req.MiscOptions = tagValuesToProtoMap(nil)

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal HistoricalTicksRequest: %w", err)
	}
	return FrameProto(MsgReqHistoricalTicks, body), nil
}

// EncodeReqTickByTickDataProto builds the protobuf-framed
// reqTickByTickData message (client_utils.createTickByTickRequestProto).
// tickType is "Last", "AllLast", "BidAsk", or "MidPoint".
func EncodeReqTickByTickDataProto(reqID int, con contract.Contract,
	tickType string, numberOfTicks int, ignoreSize bool) ([]byte, error) {

	req := &protopb.TickByTickRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp
	if tickType != "" {
		req.TickType = proto.String(tickType)
	}
	if isValidIntValue(numberOfTicks) {
		req.NumberOfTicks = proto.Int32(int32(numberOfTicks))
	}
	if ignoreSize {
		req.IgnoreSize = proto.Bool(true)
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal TickByTickRequest: %w", err)
	}
	return FrameProto(MsgReqTickByTickData, body), nil
}

// EncodeCancelTickByTickDataProto builds the protobuf-framed
// cancelTickByTickData message (client_utils.createCancelTickByTickProto).
func EncodeCancelTickByTickDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelTickByTick{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelTickByTick: %w", err)
	}
	return FrameProto(MsgCancelTickByTickData, body), nil
}
