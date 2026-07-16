package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the NEWS & WSH-family protobuf encoders (tier 209):
// client_utils.py createNewsBulletinsRequestProto,
// createCancelNewsBulletinsProto, createNewsArticleRequestProto,
// createNewsProvidersRequestProto, createHistoricalNewsRequestProto,
// createWshMetaDataRequestProto, createCancelWshMetaDataProto,
// createWshEventDataRequestProto, and createCancelWshEventDataProto (all
// gated by MIN_SERVER_VER_PROTOBUF_NEWS_DATA = 209).
//
// Presence-logic conventions mirror the official helpers exactly:
//
//   - reqId (int): ALWAYS emitted — isValidIntValue(reqId) is true for any
//     value other than the UNSET_INTEGER sentinel, which Go callers never
//     pass. Matches the reqId handling in proto_encode_orders.go /
//     proto_encode_accounts.go.
//   - conId (int, HistoricalNewsRequest/WshEventDataRequest): same
//     always-emitted convention — the legacy NUL-delimited encoders
//     (EncodeReqHistoricalNews, EncodeReqWshEventData) send it
//     unconditionally too.
//   - totalResults (HistoricalNewsRequest): same always-emitted convention
//     (the legacy encoder sends it with a plain e.Int, no zero-guard).
//   - Strings (providerCode, articleId, providerCodes, startDateTime,
//     endDateTime, filter, startDate, endDate): emitted when non-empty
//     (Python truthiness test).
//   - Bools (allMessages, fillWatchlist, fillPortfolio, fillCompetitors):
//     emitted only when true (proto3 optional bool false is the official
//     default and is never set by the official helper except via
//     truthiness, which skips false).
//   - totalLimit (WshEventDataRequest): IBGO's WshEventData.TotalLimit uses
//     "<= 0 means unlimited/unset" (see client.WshEventData doc comment),
//     matching the legacy encoder's convention of substituting the
//     UNSET_INTEGER sentinel for totalLimit <= 0; emitted only when > 0.
//   - newsArticleOptions / historicalNewsOptions (TagValueList -> proto
//     map): IBGO does not expose these tag/value option lists to callers,
//     so they are always absent from the wire here (nil map fields), same
//     as the legacy encoders which always send them empty.
//   - The no-field requests (CancelNewsBulletins, NewsProvidersRequest)
//     still marshal and frame a (zero-length) body, exactly as the official
//     client does for its empty proto messages.
//   - createWshEventDataRequestProto gates its ENTIRE field block (conId,
//     filter, fillWatchlist, fillPortfolio, fillCompetitors, startDate,
//     endDate, totalLimit) behind "if wshEventData is not None:" at the
//     object level in the official client. IBGO's ReqWshEventData always
//     carries a concrete client.WshEventData value (there is no nil/None
//     equivalent on this call path), so EncodeReqWshEventDataProto always
//     evaluates the block — the field-level presence checks inside it are
//     unchanged from the official helper.

// EncodeReqNewsBulletinsProto builds the protobuf-framed reqNewsBulletins
// message, porting client_utils.createNewsBulletinsRequestProto.
func EncodeReqNewsBulletinsProto(allMessages bool) ([]byte, error) {
	req := &protopb.NewsBulletinsRequest{}
	if allMessages {
		req.AllMessages = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal NewsBulletinsRequest: %w", err)
	}
	return FrameProto(MsgReqNewsBulletins, body), nil
}

// EncodeCancelNewsBulletinsProto builds the protobuf-framed
// cancelNewsBulletins message (client_utils.createCancelNewsBulletinsProto
// — no fields).
func EncodeCancelNewsBulletinsProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.CancelNewsBulletins{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelNewsBulletins: %w", err)
	}
	return FrameProto(MsgCancelNewsBulletins, body), nil
}

// EncodeReqNewsArticleProto builds the protobuf-framed reqNewsArticle
// message, porting client_utils.createNewsArticleRequestProto.
func EncodeReqNewsArticleProto(reqID int, providerCode, articleID string) ([]byte, error) {
	req := &protopb.NewsArticleRequest{
		ReqId: proto.Int32(int32(reqID)),
	}
	if providerCode != "" {
		req.ProviderCode = proto.String(providerCode)
	}
	if articleID != "" {
		req.ArticleId = proto.String(articleID)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal NewsArticleRequest: %w", err)
	}
	return FrameProto(MsgReqNewsArticle, body), nil
}

// EncodeReqNewsProvidersProto builds the protobuf-framed reqNewsProviders
// message (client_utils.createNewsProvidersRequestProto — no fields).
func EncodeReqNewsProvidersProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.NewsProvidersRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal NewsProvidersRequest: %w", err)
	}
	return FrameProto(MsgReqNewsProviders, body), nil
}

// EncodeReqHistoricalNewsProto builds the protobuf-framed reqHistoricalNews
// message, porting client_utils.createHistoricalNewsRequestProto. Unlike
// most contract-bearing requests this takes a bare conId, not a Contract.
func EncodeReqHistoricalNewsProto(reqID, conID int, providerCodes, startDateTime, endDateTime string, totalResults int) ([]byte, error) {
	req := &protopb.HistoricalNewsRequest{
		ReqId:        proto.Int32(int32(reqID)),
		ConId:        proto.Int32(int32(conID)),
		TotalResults: proto.Int32(int32(totalResults)),
	}
	if providerCodes != "" {
		req.ProviderCodes = proto.String(providerCodes)
	}
	if startDateTime != "" {
		req.StartDateTime = proto.String(startDateTime)
	}
	if endDateTime != "" {
		req.EndDateTime = proto.String(endDateTime)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal HistoricalNewsRequest: %w", err)
	}
	return FrameProto(MsgReqHistoricalNews, body), nil
}

// EncodeReqWshMetaDataProto builds the protobuf-framed reqWshMetaData
// message, porting client_utils.createWshMetaDataRequestProto.
func EncodeReqWshMetaDataProto(reqID int) ([]byte, error) {
	req := &protopb.WshMetaDataRequest{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal WshMetaDataRequest: %w", err)
	}
	return FrameProto(MsgReqWshMetaData, body), nil
}

// EncodeCancelWshMetaDataProto builds the protobuf-framed cancelWshMetaData
// message, porting client_utils.createCancelWshMetaDataProto.
func EncodeCancelWshMetaDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelWshMetaData{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelWshMetaData: %w", err)
	}
	return FrameProto(MsgCancelWshMetaData, body), nil
}

// EncodeReqWshEventDataProto builds the protobuf-framed reqWshEventData
// message, porting client_utils.createWshEventDataRequestProto. See the
// file header for the object-level wshEventData presence gate this mirrors.
func EncodeReqWshEventDataProto(reqID, conID int, filter string, fillWatchlist, fillPortfolio, fillCompetitors bool, startDate, endDate string, totalLimit int) ([]byte, error) {
	req := &protopb.WshEventDataRequest{
		ReqId: proto.Int32(int32(reqID)),
		ConId: proto.Int32(int32(conID)),
	}
	if filter != "" {
		req.Filter = proto.String(filter)
	}
	if fillWatchlist {
		req.FillWatchlist = proto.Bool(true)
	}
	if fillPortfolio {
		req.FillPortfolio = proto.Bool(true)
	}
	if fillCompetitors {
		req.FillCompetitors = proto.Bool(true)
	}
	if startDate != "" {
		req.StartDate = proto.String(startDate)
	}
	if endDate != "" {
		req.EndDate = proto.String(endDate)
	}
	if totalLimit > 0 {
		req.TotalLimit = proto.Int32(int32(totalLimit))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal WshEventDataRequest: %w", err)
	}
	return FrameProto(MsgReqWshEventData, body), nil
}

// EncodeCancelWshEventDataProto builds the protobuf-framed
// cancelWshEventData message, porting
// client_utils.createCancelWshEventDataProto.
func EncodeCancelWshEventDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelWshEventData{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelWshEventData: %w", err)
	}
	return FrameProto(MsgCancelWshEventData, body), nil
}
