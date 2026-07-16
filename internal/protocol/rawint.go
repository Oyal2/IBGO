package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

// MinServerVerProtobuf is the server version at which the wire protocol
// switches to raw-int message IDs: outgoing and incoming messages carry a
// 4-byte big-endian msgId instead of an ASCII decimal msgId field
// terminated by NUL (server_versions.py MIN_SERVER_VER_PROTOBUF).
const MinServerVerProtobuf = 201

// MinServerVerProtobufPlaceOrder is the server version at which the
// placeOrder family (placeOrder, cancelOrder, reqGlobalCancel) switches to
// protobuf encoding (server_versions.py MIN_SERVER_VER_PROTOBUF_PLACE_ORDER).
const MinServerVerProtobufPlaceOrder = 203

// MinServerVerProtobufCompletedOrder is the server version at which the
// open/completed-orders request family (reqOpenOrders, reqAllOpenOrders,
// reqAutoOpenOrders, reqCompletedOrders) switches to protobuf encoding
// (server_versions.py MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER).
const MinServerVerProtobufCompletedOrder = 204

// MinServerVerProtobufContractData is the server version at which
// reqContractDetails switches to protobuf encoding (common.py
// PROTOBUF_MSG_IDS[OUT.REQ_CONTRACT_DATA] ==
// MIN_SERVER_VER_PROTOBUF_CONTRACT_DATA). No other outgoing message is
// gated by this tier; there is no protobuf cancelContractData (contract
// details requests have no cancel).
const MinServerVerProtobufContractData = 205

// MinServerVerProtobufMarketData is the server version at which the market
// data family (reqMktData, cancelMktData, reqMktDepth, cancelMktDepth,
// reqMarketDataType) switches to protobuf encoding (common.py
// PROTOBUF_MSG_IDS / server_versions.py MIN_SERVER_VER_PROTOBUF_MARKET_DATA).
// Verified against common.py PROTOBUF_MSG_IDS: exactly these five OUT
// message types map to this gate.
const MinServerVerProtobufMarketData = 206

// MinServerVerProtobufAccountsPositions is the server version at which the
// accounts/positions family (reqAccountUpdates, reqManagedAccts,
// reqPositions, cancelPositions, reqAccountSummary, cancelAccountSummary,
// reqPositionsMulti, cancelPositionsMulti, reqAccountUpdatesMulti,
// cancelAccountUpdatesMulti) switches to protobuf encoding (common.py
// PROTOBUF_MSG_IDS[...] == MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS).
const MinServerVerProtobufAccountsPositions = 207

// MinServerVerProtobufHistoricalData is the server version at which the
// historical/real-time-data request family (reqHistoricalData,
// cancelHistoricalData, reqRealTimeBars, cancelRealTimeBars,
// reqHeadTimestamp, cancelHeadTimestamp, reqHistogramData,
// cancelHistogramData, reqHistoricalTicks, reqTickByTickData,
// cancelTickByTickData) switches to protobuf encoding (common.py
// PROTOBUF_MSG_IDS / server_versions.py
// MIN_SERVER_VER_PROTOBUF_HISTORICAL_DATA). Note cancelHistoricalTicks has
// no protobuf entry in PROTOBUF_MSG_IDS and stays legacy-only at every
// server version.
const MinServerVerProtobufHistoricalData = 208

// MinServerVerProtobufNewsData is the server version at which the news/WSH
// family (reqNewsBulletins, cancelNewsBulletins, reqNewsArticle,
// reqNewsProviders, reqHistoricalNews, reqWshMetaData, cancelWshMetaData,
// reqWshEventData, cancelWshEventData) switches to protobuf encoding
// (common.py PROTOBUF_MSG_IDS / server_versions.py
// MIN_SERVER_VER_PROTOBUF_NEWS_DATA).
const MinServerVerProtobufNewsData = 209

// MinServerVerProtobufScanData is the server version at which the
// scanner/fundamental/PnL family (reqScannerParameters,
// reqScannerSubscription, cancelScannerSubscription, reqFundamentalData,
// cancelFundamentalData, reqPnL, cancelPnL, reqPnLSingle, cancelPnLSingle)
// switches to protobuf encoding (common.py PROTOBUF_MSG_IDS /
// server_versions.py MIN_SERVER_VER_PROTOBUF_SCAN_DATA).
const MinServerVerProtobufScanData = 210

// MinServerVerProtobufRestMessages1 is the server version at which the
// FA/exercise/calc family (requestFA, replaceFA, exerciseOptions,
// calculateImpliedVolatility, cancelCalculateImpliedVolatility,
// calculateOptionPrice, cancelCalculateOptionPrice) switches to protobuf
// encoding (common.py PROTOBUF_MSG_IDS / server_versions.py
// MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_1).
const MinServerVerProtobufRestMessages1 = 211

// MinServerVerProtobufRestMessages2 is the server version at which the
// reference-data family (reqSecDefOptParams, reqSoftDollarTiers,
// reqFamilyCodes, reqMatchingSymbols, reqSmartComponents, reqMarketRule,
// reqUserInfo) switches to protobuf encoding (common.py PROTOBUF_MSG_IDS /
// server_versions.py MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_2).
const MinServerVerProtobufRestMessages2 = 212

// MinServerVerProtobufRestMessages3 is the server version at which the
// session/handshake/display-group family (reqIds, reqCurrentTime,
// reqCurrentTimeInMillis, startApi, setServerLogLevel, verifyRequest,
// verifyMessage, queryDisplayGroups, subscribeToGroupEvents,
// updateDisplayGroup, unsubscribeFromGroupEvents, reqMktDepthExchanges)
// switches to protobuf encoding (common.py PROTOBUF_MSG_IDS /
// server_versions.py MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_3).
const MinServerVerProtobufRestMessages3 = 213

// MinServerVerConfig is the server version at which reqConfig becomes
// available (server_versions.py MIN_SERVER_VER_CONFIG). Unlike every other
// protobuf-gated message in this codebase, reqConfig/updateConfig have NO
// legacy wire encoding at all — they postdate protobuf support in the
// official client, so client.py gates them with an explicit serverVersion
// check that errors below the gate rather than falling back to a legacy
// path (see reqConfigProtoBuf/updateConfigProtoBuf in client.py).
const MinServerVerConfig = 219

// MinServerVerUpdateConfig is the server version at which updateConfig
// becomes available (server_versions.py MIN_SERVER_VER_UPDATE_CONFIG). See
// MinServerVerConfig for the protobuf-only-message caveat.
const MinServerVerUpdateConfig = 221

// ProtobufMsgIDOffset is added to a message's raw ID to flag its body as
// serialized protobuf rather than NUL-delimited fields (comm.py
// PROTOBUF_MSG_ID). IDs above this offset on the incoming side are
// protobuf-encoded after subtracting it.
const ProtobufMsgIDOffset = 200

// ReframeRawInt converts a legacy-framed message (as produced by Frame():
// [4-byte length][ascii msgId + NUL][NUL-delimited fields]) into the
// raw-int msgId format required once serverVersion >= MinServerVerProtobuf
// (201): [4-byte length'][4-byte big-endian msgId][NUL-delimited fields].
// The field body is untouched — only the msgId encoding changes.
//
// It returns an error on genuinely malformed input (length prefix
// inconsistent with the buffer, or a non-numeric msgId field); this should
// never happen when fed real Frame() output.
func ReframeRawInt(legacyFramed []byte) ([]byte, error) {
	if len(legacyFramed) < 4 {
		return nil, fmt.Errorf("protocol: reframe: message shorter than length prefix (%d bytes)", len(legacyFramed))
	}
	payloadLen := int(binary.BigEndian.Uint32(legacyFramed[:4]))
	payload := legacyFramed[4:]
	if payloadLen != len(payload) {
		return nil, fmt.Errorf("protocol: reframe: length prefix %d does not match payload length %d", payloadLen, len(payload))
	}

	nul := bytes.IndexByte(payload, NUL)
	if nul < 0 {
		return nil, fmt.Errorf("protocol: reframe: no NUL terminator after msgId field")
	}
	msgID, err := strconv.Atoi(string(payload[:nul]))
	if err != nil {
		return nil, fmt.Errorf("protocol: reframe: non-numeric msgId field %q: %w", payload[:nul], err)
	}
	body := payload[nul+1:]

	out := make([]byte, 4+4+len(body))
	binary.BigEndian.PutUint32(out[:4], uint32(4+len(body)))
	binary.BigEndian.PutUint32(out[4:8], uint32(msgID))
	copy(out[8:], body)
	return out, nil
}

// FrameProto builds a complete protobuf-encoded wire message from a RAW
// (non-offset) message ID and serialized protobuf bytes, mirroring comm.py
// make_msg_proto plus the caller-side PROTOBUF_MSG_ID offset:
//
//	[4-byte length][4-byte big-endian (msgId + ProtobufMsgIDOffset)][protoBytes]
//
// Callers pass the plain outgoing message ID (e.g. MsgReqExecutions); the
// +200 protobuf flag is applied internally.
func FrameProto(msgID int, protoBytes []byte) []byte {
	out := make([]byte, 4+4+len(protoBytes))
	binary.BigEndian.PutUint32(out[:4], uint32(4+len(protoBytes)))
	binary.BigEndian.PutUint32(out[4:8], uint32(msgID+ProtobufMsgIDOffset))
	copy(out[8:], protoBytes)
	return out
}

// ExtractMsgID splits a deframed incoming payload (length prefix already
// stripped by the transport) into its message ID and remaining body,
// mirroring client.py run():
//
//   - useRawIntMsgID (serverVersion >= MinServerVerProtobuf): the first
//     4 bytes are a big-endian msgId; the rest is the body.
//   - otherwise: the msgId is an ASCII decimal field up to the first NUL;
//     the body is everything after that NUL.
//
// A msgID > ProtobufMsgIDOffset indicates the body is serialized protobuf
// (subtract the offset to recover the message type); the caller handles
// that branch. Malformed input yields msgID 0 with the input as body,
// matching the graceful-drop behavior for unknown message types.
func ExtractMsgID(payload []byte, useRawIntMsgID bool) (msgID int, body []byte) {
	if useRawIntMsgID {
		if len(payload) < 4 {
			return 0, payload
		}
		return int(binary.BigEndian.Uint32(payload[:4])), payload[4:]
	}

	nul := bytes.IndexByte(payload, NUL)
	if nul < 0 {
		return 0, payload
	}
	id, err := strconv.Atoi(string(payload[:nul]))
	if err != nil {
		return 0, payload
	}
	return id, payload[nul+1:]
}
