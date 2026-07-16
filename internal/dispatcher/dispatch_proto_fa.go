package dispatcher

import (
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the FA-family incoming protobuf decoders (tier 211):
// decoder.py processReceiveFAMsgProtoBuf and processReplaceFAEndMsgProtoBuf.
//
// The other five tier-211 outgoing messages (exerciseOptions,
// calculateImpliedVolatility, cancelCalculateImpliedVolatility,
// calculateOptionPrice, cancelCalculateOptionPrice) have no decoder here:
// exerciseOptions responses ride the already-implemented OPEN_ORDER/
// ORDER_STATUS proto handlers (dispatch_proto_orders.go); the calc
// responses ride the already-implemented TICK_OPTION_COMPUTATION proto
// handler (tier 206).

// handleReceiveFAProto mirrors decoder.py processReceiveFAMsgProtoBuf
// (IN 16, RECEIVE_FA). Absent faDataType defaults to 0, matching the
// official wrapper.error-free default (and decoder.py's `if HasField else
// 0`); absent xml defaults to "".
func (md *MessageDispatcher) handleReceiveFAProto(body []byte) {
	var msg protopb.ReceiveFA
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ReceiveFA proto", "err", err)
		return
	}
	send(md.ctx, md.ch.FA, event.FA{
		DataType:  int(msg.GetFaDataType()),
		XML:       msg.GetXml(),
		Timestamp: time.Now(),
	})
}

// handleReplaceFAEndProto mirrors decoder.py processReplaceFAEndMsgProtoBuf
// (IN 103, REPLACE_FA_END). Absent reqId defaults to NO_VALID_ID (-1) in
// the official decoder; absent text defaults to "".
func (md *MessageDispatcher) handleReplaceFAEndProto(body []byte) {
	var msg protopb.ReplaceFAEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ReplaceFAEnd proto", "err", err)
		return
	}
	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	send(md.ctx, md.ch.FA, event.FA{
		ReqID:     reqID,
		Text:      msg.GetText(),
		Done:      true,
		Timestamp: time.Now(),
	})
}
