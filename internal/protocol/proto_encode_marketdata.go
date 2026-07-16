package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the MARKET-DATA-family protobuf encoders (tier 206):
// client_utils.py createMarketDataRequestProto / createMarketDepthRequestProto
// / createMarketDataTypeRequestProto / createCancelMarketDataProto /
// createCancelMarketDepthProto (MIN_SERVER_VER_PROTOBUF_MARKET_DATA = 206).
// common.py PROTOBUF_MSG_IDS gates exactly OUT.REQ_MKT_DATA,
// OUT.CANCEL_MKT_DATA, OUT.REQ_MKT_DEPTH, OUT.CANCEL_MKT_DEPTH and
// OUT.REQ_MARKET_DATA_TYPE at this tier.
//
// Each encoder below mirrors the flat parameter list of its legacy
// counterpart in messagesout.go (EncodeReqMarketData / EncodeReqMktDepth /
// EncodeCancelMarketData / EncodeCancelMktDepth / EncodeReqMarketDataType)
// so the client-layer branch is a drop-in swap. The legacy signatures never
// took a mktDataOptions/mktDepthOptions parameter (the wire always sent an
// empty string — "for internal use only" per the official docs), so the
// proto versions below don't either; the corresponding proto map fields
// simply stay unset (nil map -> absent on the wire, matching
// fillTagValueList on an empty/None list).
//
// EncodeReqMktDepth's legacy sibling gates primaryExchange/isSmartDepth by
// serverVersion (MinServerVerMktDepthPrimExchange=149,
// MinServerVerSmartDepth=146); both gates are already satisfied at every
// serverVersion >= MinServerVerProtobufMarketData (206), so the proto
// version drops the serverVersion parameter entirely — the same
// simplification EncodePlaceOrderProto already applies to its own
// now-irrelevant version gate.

// EncodeReqMarketDataProto builds the protobuf-framed reqMktData message
// used at serverVersion >= MinServerVerProtobufMarketData (206), porting
// client_utils.createMarketDataRequestProto.
func EncodeReqMarketDataProto(reqID int, conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange, currency,
	localSymbol, tradingClass, genericTickList string,
	snapshot, regulatorySnapshot bool) ([]byte, error) {

	con := contract.Contract{
		ConID:                        conID,
		Symbol:                       symbol,
		SecType:                      secType,
		LastTradeDateOrContractMonth: lastTradeDate,
		Strike:                       strike,
		Right:                        right,
		Multiplier:                   multiplier,
		Exchange:                     exchange,
		PrimaryExchange:              primaryExchange,
		Currency:                     currency,
		LocalSymbol:                  localSymbol,
		TradingClass:                 tradingClass,
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}

	req := &protopb.MarketDataRequest{
		ReqId:    proto.Int32(int32(reqID)), // isValidIntValue: always for Go ints
		Contract: cp,
	}
	if genericTickList != "" {
		req.GenericTickList = proto.String(genericTickList)
	}
	if snapshot {
		req.Snapshot = proto.Bool(true)
	}
	if regulatorySnapshot {
		req.RegulatorySnapshot = proto.Bool(true)
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MarketDataRequest: %w", err)
	}
	return FrameProto(MsgReqMktData, body), nil
}

// EncodeCancelMarketDataProto builds the protobuf-framed cancelMktData
// message (client_utils.createCancelMarketDataProto).
func EncodeCancelMarketDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelMarketData{
		ReqId: proto.Int32(int32(reqID)),
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelMarketData: %w", err)
	}
	return FrameProto(MsgCancelMktData, body), nil
}

// EncodeReqMktDepthProto builds the protobuf-framed reqMktDepth message
// (client_utils.createMarketDepthRequestProto).
func EncodeReqMktDepthProto(reqID int, conID int, symbol, secType, lastTradeDate string,
	strike float64, right, multiplier, exchange, primaryExchange,
	currency, localSymbol, tradingClass string,
	numRows int, isSmartDepth bool) ([]byte, error) {

	con := contract.Contract{
		ConID:                        conID,
		Symbol:                       symbol,
		SecType:                      secType,
		LastTradeDateOrContractMonth: lastTradeDate,
		Strike:                       strike,
		Right:                        right,
		Multiplier:                   multiplier,
		Exchange:                     exchange,
		PrimaryExchange:              primaryExchange,
		Currency:                     currency,
		LocalSymbol:                  localSymbol,
		TradingClass:                 tradingClass,
	}
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}

	req := &protopb.MarketDepthRequest{
		ReqId:    proto.Int32(int32(reqID)), // isValidIntValue: always for Go ints
		Contract: cp,
		NumRows:  proto.Int32(int32(numRows)), // isValidIntValue: always for Go ints
	}
	if isSmartDepth {
		req.IsSmartDepth = proto.Bool(true)
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MarketDepthRequest: %w", err)
	}
	return FrameProto(MsgReqMktDepth, body), nil
}

// EncodeCancelMktDepthProto builds the protobuf-framed cancelMktDepth
// message (client_utils.createCancelMarketDepthProto).
func EncodeCancelMktDepthProto(reqID int, isSmartDepth bool) ([]byte, error) {
	req := &protopb.CancelMarketDepth{
		ReqId: proto.Int32(int32(reqID)),
	}
	if isSmartDepth {
		req.IsSmartDepth = proto.Bool(true)
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelMarketDepth: %w", err)
	}
	return FrameProto(MsgCancelMktDepth, body), nil
}

// EncodeReqMarketDataTypeProto builds the protobuf-framed reqMarketDataType
// message (client_utils.createMarketDataTypeRequestProto).
func EncodeReqMarketDataTypeProto(marketDataType int) ([]byte, error) {
	req := &protopb.MarketDataTypeRequest{
		MarketDataType: proto.Int32(int32(marketDataType)), // isValidIntValue: always for Go ints
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal MarketDataTypeRequest: %w", err)
	}
	return FrameProto(MsgReqMarketDataType, body), nil
}
