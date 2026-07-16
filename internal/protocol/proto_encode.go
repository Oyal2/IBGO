package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
)

// unsetInt is IB's UNSET_INTEGER sentinel (== math.MaxInt32). The official
// client's isValidIntValue() treats this value as "no value"; a proto3
// optional int field is left unset when it holds the sentinel.
const unsetInt = 2147483647

// isValidIntValue mirrors ibapi.utils.isValidIntValue: a raw int is a real
// value (and so is emitted) unless it equals UNSET_INTEGER.
func isValidIntValue(v int) bool { return v != unsetInt }

// EncodeReqExecutionsProto builds the protobuf-framed reqExecutions message
// used at serverVersion >= MinServerVerProtobuf (201). It mirrors the
// official client_utils.createExecutionRequestProto plus
// EClient.reqExecutionsProtoBuf: a protopb.ExecutionRequest wrapping an
// ExecutionFilter is marshaled and framed via FrameProto (which applies the
// +200 protobuf-msgId offset).
//
// Presence logic (proto3 optional — a field is only set when it carries a
// real value, matching the official create*Proto helper):
//
//   - reqId, clientId: set unless the value is UNSET_INTEGER (isValidIntValue).
//     Note clientId 0 IS a real client id and is emitted — the empty-filter
//     golden carries clientId=0.
//   - acctCode/time/symbol/secType/exchange/side: set when non-empty.
//   - lastNDays: set when non-zero. IBGO's ExecutionFilter uses 0 (not
//     UNSET_INTEGER) as the "unset" sentinel for this field, matching the
//     legacy EncodeReqExecutions convention; 0 is therefore left unset.
//   - specificDates: set when the slice is non-empty.
//
// This is the template every later protobuf-family encoder follows: build the
// protopb message with presence-aware setters, marshal, FrameProto.
func EncodeReqExecutionsProto(reqID int, clientID int, acctCode, timeFilter, symbol, secType, exchange, side string, lastNDays int, specificDates []int) ([]byte, error) {
	filter := &protopb.ExecutionFilter{}
	if isValidIntValue(clientID) {
		filter.ClientId = proto.Int32(int32(clientID))
	}
	if acctCode != "" {
		filter.AcctCode = proto.String(acctCode)
	}
	if timeFilter != "" {
		filter.Time = proto.String(timeFilter)
	}
	if symbol != "" {
		filter.Symbol = proto.String(symbol)
	}
	if secType != "" {
		filter.SecType = proto.String(secType)
	}
	if exchange != "" {
		filter.Exchange = proto.String(exchange)
	}
	if side != "" {
		filter.Side = proto.String(side)
	}
	if lastNDays != 0 {
		filter.LastNDays = proto.Int32(int32(lastNDays))
	}
	if len(specificDates) > 0 {
		dates := make([]int32, len(specificDates))
		for i, d := range specificDates {
			dates[i] = int32(d)
		}
		filter.SpecificDates = dates
	}

	req := &protopb.ExecutionRequest{ExecutionFilter: filter}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ExecutionRequest: %w", err)
	}
	return FrameProto(MsgReqExecutions, body), nil
}
