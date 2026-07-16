package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/scanner"
)

// This file ports the SCANNER / FUNDAMENTAL DATA / PnL-family protobuf
// encoders (tier 210): client_utils.py createScannerParametersRequestProto,
// createScannerSubscriptionRequestProto (+ its nested
// createScannerSubscriptionProto helper), createCancelScannerSubscriptionProto,
// createFundamentalsDataRequestProto, createCancelFundamentalsDataProto,
// createPnLRequestProto, createCancelPnLProto, createPnLSingleRequestProto,
// and createCancelPnLSingleProto (all gated by
// MIN_SERVER_VER_PROTOBUF_SCAN_DATA = 210).
//
// Presence-logic conventions mirror the official helpers exactly:
//
//   - reqId / conId (int): ALWAYS emitted for a real Go int (isValidIntValue
//     is true for anything but the UNSET_INTEGER sentinel, which Go callers
//     never pass) — same convention as every earlier tier.
//   - account / modelCode / reportType (string): emitted when non-empty.
//   - The no-field requests (ScannerParametersRequest) still marshal and
//     frame a (zero-length) body.
//   - ScannerSubscription field gating mirrors the legacy NUL-delimited
//     encoder's (EncodeReqScannerSubscription) own zero-means-unset
//     convention on the same scanner.Subscription struct, which matches the
//     official helper's isValid{Int,Float}Value / truthiness checks field
//     by field:
//     numberOfRows: ALWAYS emitted, as -1 (NO_ROW_NUMBER_SPECIFIED) when
//     <= 0 — the official ScannerSubscription() defaults this field to -1,
//     a real (non-UNSET_INTEGER) value, so isValidIntValue always passes;
//     same -1 substitution the legacy encoder performs.
//     aboveVolume/averageOptionVolumeAbove: default to UNSET_INTEGER, so
//     emitted only when > 0 (legacy sends an empty field for <= 0; proto
//     omits the field instead).
//     abovePrice/belowPrice/marketCapAbove/marketCapBelow/couponRateAbove/
//     couponRateBelow: OptFloatZero convention, emitted when != 0.
//     instrument/locationCode/scanCode/moodyRatingAbove/moodyRatingBelow/
//     spRatingAbove/spRatingBelow/maturityDateAbove/maturityDateBelow/
//     scannerSettingPairs/stockTypeFilter: emitted when non-empty.
//     excludeConvertible: emitted only when true.
//   - scannerSubscriptionOptions / scannerSubscriptionFilterOptions
//     (TagValueList -> proto map, via tagValuesToProtoMap in
//     proto_encode_orders.go): IBGO's scanner.Subscription exposes no
//     tag/value option lists, so both stay nil/absent here — the same
//     "not exposed to callers" convention proto_encode_news.go documents
//     for newsArticleOptions/historicalNewsOptions.
//   - FundamentalsDataRequest.contract: built via the shared contractToProto
//     helper (proto_encode_orders.go), always attached — createContractProto
//     only returns None when its contract argument itself is None, which
//     never happens on this call path.

// scannerSubscriptionToProto ports client_utils.createScannerSubscriptionProto.
func scannerSubscriptionToProto(sub scanner.Subscription) *protopb.ScannerSubscription {
	p := &protopb.ScannerSubscription{}
	// numberOfRows: the official ScannerSubscription() defaults this field
	// to NO_ROW_NUMBER_SPECIFIED (-1), a real (non-UNSET_INTEGER) value, so
	// isValidIntValue always passes and the field is ALWAYS emitted — same
	// -1 substitution the legacy NUL-delimited encoder performs for
	// sub.NumberOfRows <= 0 (see EncodeReqScannerSubscription).
	if sub.NumberOfRows > 0 {
		p.NumberOfRows = proto.Int32(int32(sub.NumberOfRows))
	} else {
		p.NumberOfRows = proto.Int32(-1)
	}
	if sub.Instrument != "" {
		p.Instrument = proto.String(sub.Instrument)
	}
	if sub.LocationCode != "" {
		p.LocationCode = proto.String(sub.LocationCode)
	}
	if sub.ScanCode != "" {
		p.ScanCode = proto.String(sub.ScanCode)
	}
	if sub.AbovePrice != 0 {
		p.AbovePrice = proto.Float64(sub.AbovePrice)
	}
	if sub.BelowPrice != 0 {
		p.BelowPrice = proto.Float64(sub.BelowPrice)
	}
	if sub.AboveVolume > 0 {
		p.AboveVolume = proto.Int64(int64(sub.AboveVolume))
	}
	if sub.AverageOptionVolumeAbove > 0 {
		p.AverageOptionVolumeAbove = proto.Int64(int64(sub.AverageOptionVolumeAbove))
	}
	if sub.MarketCapAbove != 0 {
		p.MarketCapAbove = proto.Float64(sub.MarketCapAbove)
	}
	if sub.MarketCapBelow != 0 {
		p.MarketCapBelow = proto.Float64(sub.MarketCapBelow)
	}
	if sub.MoodyRatingAbove != "" {
		p.MoodyRatingAbove = proto.String(sub.MoodyRatingAbove)
	}
	if sub.MoodyRatingBelow != "" {
		p.MoodyRatingBelow = proto.String(sub.MoodyRatingBelow)
	}
	if sub.SPRatingAbove != "" {
		p.SpRatingAbove = proto.String(sub.SPRatingAbove)
	}
	if sub.SPRatingBelow != "" {
		p.SpRatingBelow = proto.String(sub.SPRatingBelow)
	}
	if sub.MaturityDateAbove != "" {
		p.MaturityDateAbove = proto.String(sub.MaturityDateAbove)
	}
	if sub.MaturityDateBelow != "" {
		p.MaturityDateBelow = proto.String(sub.MaturityDateBelow)
	}
	if sub.CouponRateAbove != 0 {
		p.CouponRateAbove = proto.Float64(sub.CouponRateAbove)
	}
	if sub.CouponRateBelow != 0 {
		p.CouponRateBelow = proto.Float64(sub.CouponRateBelow)
	}
	if sub.ExcludeConvertible {
		p.ExcludeConvertible = proto.Bool(true)
	}
	if sub.ScannerSettingPairs != "" {
		p.ScannerSettingPairs = proto.String(sub.ScannerSettingPairs)
	}
	if sub.StockTypeFilter != "" {
		p.StockTypeFilter = proto.String(sub.StockTypeFilter)
	}
	return p
}

// EncodeReqScannerParametersProto builds the protobuf-framed
// reqScannerParameters message (client_utils.createScannerParametersRequestProto
// — no fields).
func EncodeReqScannerParametersProto() ([]byte, error) {
	body, err := proto.Marshal(&protopb.ScannerParametersRequest{})
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ScannerParametersRequest: %w", err)
	}
	return FrameProto(MsgReqScannerParams, body), nil
}

// EncodeReqScannerSubscriptionProto builds the protobuf-framed
// reqScannerSubscription message, porting
// client_utils.createScannerSubscriptionRequestProto.
func EncodeReqScannerSubscriptionProto(reqID int, sub scanner.Subscription) ([]byte, error) {
	req := &protopb.ScannerSubscriptionRequest{
		ReqId:               proto.Int32(int32(reqID)),
		ScannerSubscription: scannerSubscriptionToProto(sub),
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ScannerSubscriptionRequest: %w", err)
	}
	return FrameProto(MsgReqScannerSub, body), nil
}

// EncodeCancelScannerSubscriptionProto builds the protobuf-framed
// cancelScannerSubscription message, porting
// client_utils.createCancelScannerSubscriptionProto.
func EncodeCancelScannerSubscriptionProto(reqID int) ([]byte, error) {
	req := &protopb.CancelScannerSubscription{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelScannerSubscription: %w", err)
	}
	return FrameProto(MsgCancelScannerSub, body), nil
}

// EncodeReqFundamentalDataProto builds the protobuf-framed
// reqFundamentalData message, porting
// client_utils.createFundamentalsDataRequestProto. Unlike the legacy
// EncodeReqFundamentalData (which sends a bespoke 7-field contract
// description), the proto path attaches a full Contract sub-message via
// the shared contractToProto helper.
func EncodeReqFundamentalDataProto(reqID int, con contract.Contract, reportType string) ([]byte, error) {
	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req := &protopb.FundamentalsDataRequest{
		ReqId:    proto.Int32(int32(reqID)),
		Contract: cp,
	}
	if reportType != "" {
		req.ReportType = proto.String(reportType)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal FundamentalsDataRequest: %w", err)
	}
	return FrameProto(MsgReqFundamentalData, body), nil
}

// EncodeCancelFundamentalDataProto builds the protobuf-framed
// cancelFundamentalData message, porting
// client_utils.createCancelFundamentalsDataProto.
func EncodeCancelFundamentalDataProto(reqID int) ([]byte, error) {
	req := &protopb.CancelFundamentalsData{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelFundamentalsData: %w", err)
	}
	return FrameProto(MsgCancelFundamentalData, body), nil
}

// EncodeReqPnLProto builds the protobuf-framed reqPnL message, porting
// client_utils.createPnLRequestProto.
func EncodeReqPnLProto(reqID int, account, modelCode string) ([]byte, error) {
	req := &protopb.PnLRequest{ReqId: proto.Int32(int32(reqID))}
	if account != "" {
		req.Account = proto.String(account)
	}
	if modelCode != "" {
		req.ModelCode = proto.String(modelCode)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal PnLRequest: %w", err)
	}
	return FrameProto(MsgReqPnL, body), nil
}

// EncodeCancelPnLProto builds the protobuf-framed cancelPnL message,
// porting client_utils.createCancelPnLProto.
func EncodeCancelPnLProto(reqID int) ([]byte, error) {
	req := &protopb.CancelPnL{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelPnL: %w", err)
	}
	return FrameProto(MsgCancelPnL, body), nil
}

// EncodeReqPnLSingleProto builds the protobuf-framed reqPnLSingle message,
// porting client_utils.createPnLSingleRequestProto.
func EncodeReqPnLSingleProto(reqID int, account, modelCode string, conID int) ([]byte, error) {
	req := &protopb.PnLSingleRequest{
		ReqId: proto.Int32(int32(reqID)),
		ConId: proto.Int32(int32(conID)),
	}
	if account != "" {
		req.Account = proto.String(account)
	}
	if modelCode != "" {
		req.ModelCode = proto.String(modelCode)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal PnLSingleRequest: %w", err)
	}
	return FrameProto(MsgReqPnLSingle, body), nil
}

// EncodeCancelPnLSingleProto builds the protobuf-framed cancelPnLSingle
// message, porting client_utils.createCancelPnLSingleProto.
func EncodeCancelPnLSingleProto(reqID int) ([]byte, error) {
	req := &protopb.CancelPnLSingle{ReqId: proto.Int32(int32(reqID))}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal CancelPnLSingle: %w", err)
	}
	return FrameProto(MsgCancelPnLSingle, body), nil
}
