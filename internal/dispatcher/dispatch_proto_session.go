package dispatcher

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/order"
)

// This file ports the session/handshake/display-group-family incoming
// protobuf decoders (tier 213): decoder.py processNextValidIdMsgProtoBuf,
// processCurrentTimeMsgProtoBuf, processCurrentTimeInMillisMsgProtoBuf,
// processVerifyMessageApiMsgProtoBuf, processVerifyCompletedMsgProtoBuf,
// processDisplayGroupListMsgProtoBuf, processDisplayGroupUpdatedMsgProtoBuf,
// processMktDepthExchangesMsgProtoBuf.
//
// setServerLogLevel is fire-and-forget (no response, protobuf or legacy) and
// has no decoder. startApi itself has no direct response decoder either —
// its "response" is the startup cascade (managedAccounts, handled by a
// sibling tier; nextValidId, handled here) that arrives independently.

// handleNextValidIDProto mirrors decoder.py processNextValidIdMsgProtoBuf
// (IN 9, NEXT_VALID_ID). Absent orderId defaults to 0, matching the
// official `orderId if HasField else 0`.
func (md *MessageDispatcher) handleNextValidIDProto(body []byte) {
	var msg protopb.NextValidId
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal NextValidId proto", "err", err)
		return
	}
	orderID := int(msg.GetOrderId())

	md.logger.Debug("next valid ID received", "order_id", orderID)

	if md.cb.OnNextOrderID != nil {
		md.cb.OnNextOrderID(orderID)
	}

	send(md.ctx, md.ch.System, event.System{
		Type:        event.SystemTypeReady,
		NextOrderID: orderID,
		Timestamp:   time.Now(),
	})
}

// handleCurrentTimeProto mirrors decoder.py processCurrentTimeMsgProtoBuf
// (IN 49, CURRENT_TIME). Absent currentTime defaults to 0 (epoch).
func (md *MessageDispatcher) handleCurrentTimeProto(body []byte) {
	var msg protopb.CurrentTime
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal CurrentTime proto", "err", err)
		return
	}
	send(md.ctx, md.ch.System, event.System{
		Type:       event.SystemTypeServerTime,
		ServerTime: time.Unix(msg.GetCurrentTime(), 0),
		Timestamp:  time.Now(),
	})
}

// handleCurrentTimeInMillisProto mirrors decoder.py
// processCurrentTimeInMillisMsgProtoBuf (IN 109, CURRENT_TIME_IN_MILLIS).
// Absent currentTimeInMillis defaults to 0 (epoch).
func (md *MessageDispatcher) handleCurrentTimeInMillisProto(body []byte) {
	var msg protopb.CurrentTimeInMillis
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal CurrentTimeInMillis proto", "err", err)
		return
	}
	send(md.ctx, md.ch.System, event.System{
		Type:       event.SystemTypeServerTime,
		ServerTime: time.UnixMilli(msg.GetCurrentTimeInMillis()),
		Timestamp:  time.Now(),
	})
}

// handleVerifyMessageAPIProto mirrors decoder.py
// processVerifyMessageApiMsgProtoBuf (IN 65, VERIFY_MESSAGE_API). Absent
// apiData defaults to "".
func (md *MessageDispatcher) handleVerifyMessageAPIProto(body []byte) {
	var msg protopb.VerifyMessageApi
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal VerifyMessageApi proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Verify, event.Verify{
		ApiData:   msg.GetApiData(),
		Timestamp: time.Now(),
	})
}

// handleVerifyCompletedProto mirrors decoder.py
// processVerifyCompletedMsgProtoBuf (IN 66, VERIFY_COMPLETED). Unlike the
// legacy wire (isSuccessful travels as a "true"/other string, compared
// case-insensitively), the proto carries isSuccessful as a real bool;
// strings.EqualFold is not needed here, but GetIsSuccessful() already
// defaults to false when absent, matching the official `isSuccessful if
// HasField else False`.
func (md *MessageDispatcher) handleVerifyCompletedProto(body []byte) {
	var msg protopb.VerifyCompleted
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal VerifyCompleted proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Verify, event.Verify{
		Completed:  true,
		Successful: msg.GetIsSuccessful(),
		ErrorText:  msg.GetErrorText(),
		Timestamp:  time.Now(),
	})
}

// handleDisplayGroupListProto mirrors decoder.py
// processDisplayGroupListMsgProtoBuf (IN 67, DISPLAY_GROUP_LIST). Absent
// reqId defaults to NO_VALID_ID (-1); absent groups defaults to "".
func (md *MessageDispatcher) handleDisplayGroupListProto(body []byte) {
	var msg protopb.DisplayGroupList
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal DisplayGroupList proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	send(md.ctx, md.ch.DisplayGroups, event.DisplayGroup{
		ReqID:     reqID,
		Groups:    msg.GetGroups(),
		Timestamp: time.Now(),
	})
}

// handleDisplayGroupUpdatedProto mirrors decoder.py
// processDisplayGroupUpdatedMsgProtoBuf (IN 68, DISPLAY_GROUP_UPDATED).
// Absent reqId defaults to NO_VALID_ID (-1); absent contractInfo to "".
func (md *MessageDispatcher) handleDisplayGroupUpdatedProto(body []byte) {
	var msg protopb.DisplayGroupUpdated
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal DisplayGroupUpdated proto", "err", err)
		return
	}
	reqID := -1
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	send(md.ctx, md.ch.DisplayGroups, event.DisplayGroup{
		ReqID:        reqID,
		ContractInfo: msg.GetContractInfo(),
		Updated:      true,
		Timestamp:    time.Now(),
	})
}

// handleMktDepthExchangesProto mirrors decoder.py
// processMktDepthExchangesMsgProtoBuf (IN 80, MKT_DEPTH_EXCHANGES) +
// decoder_utils.decodeDepthMarketDataDescription.
func (md *MessageDispatcher) handleMktDepthExchangesProto(body []byte) {
	var msg protopb.MarketDepthExchanges
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal MarketDepthExchanges proto", "err", err)
		return
	}

	descs := msg.GetDepthMarketDataDescriptions()
	descriptions := make([]event.DepthMktDataDescription, 0, len(descs))
	for _, dp := range descs {
		descriptions = append(descriptions, decodeDepthMarketDataDescriptionProto(dp))
	}

	send(md.ctx, md.ch.DepthExchanges, event.DepthExchanges{
		Descriptions: descriptions,
		Timestamp:    time.Now(),
	})
}

// decodeDepthMarketDataDescriptionProto mirrors
// decoder_utils.decodeDepthMarketDataDescription. Present fields overwrite
// the Go zero value; absent aggGroup stays at order.UnsetInt-equivalent 0?
// — no: the official DepthMktDataDescription() default for aggGroup is
// UNSET_INTEGER, matching the legacy decoder's dec.IntUnset() convention
// (order.UnsetInt), not 0.
func decodeDepthMarketDataDescriptionProto(dp *protopb.DepthMarketDataDescription) event.DepthMktDataDescription {
	desc := event.DepthMktDataDescription{AggGroup: order.UnsetInt}
	if dp.Exchange != nil {
		desc.Exchange = dp.GetExchange()
	}
	if dp.SecType != nil {
		desc.SecType = dp.GetSecType()
	}
	if dp.ListingExch != nil {
		desc.ListingExch = dp.GetListingExch()
	}
	if dp.ServiceDataType != nil {
		desc.ServiceDataType = dp.GetServiceDataType()
	}
	if dp.AggGroup != nil {
		desc.AggGroup = int(dp.GetAggGroup())
	}
	return desc
}

// handleErrMsgProto mirrors decoder.py processErrorMsgProtoBuf (IN 4,
// ERR_MSG). The server protobuf-encodes errors from MIN_SERVER_VER_PROTOBUF
// (201), so without this case every error at those tiers, including the
// market-data entitlement codes, was dropped by dispatchProtoBuf's default arm
// and never reached the Errors channel.
//
// Absent fields take the official defaults (id and errorCode 0, empty
// message). errorTime is left zero when absent rather than set to the epoch.
func (md *MessageDispatcher) handleErrMsgProto(body []byte) {
	var msg protopb.ErrorMessage
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ErrorMessage proto", "err", err)
		return
	}

	reqID := int(msg.GetId())
	code := int(msg.GetErrorCode())
	text := msg.GetErrorMsg()

	var errorTime time.Time
	if msg.ErrorTime != nil {
		errorTime = time.UnixMilli(msg.GetErrorTime())
	}

	severity := event.ClassifyError(code)

	md.logger.Log(context.Background(),
		severityToLevel(severity), "ib error",
		"req_id", reqID,
		"code", code,
		"message", text,
		"severity", severity,
	)

	send(md.ctx, md.ch.Errors, event.IBError{
		ReqID: reqID, Code: code, Message: text, Severity: severity,
		ErrorTime: errorTime,
		Timestamp: time.Now(),
	})
}
