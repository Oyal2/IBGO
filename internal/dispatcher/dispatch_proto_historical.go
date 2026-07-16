package dispatcher

import (
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the HISTORICAL-DATA-family incoming protobuf decoders
// (tier 208): decoder.py processHistoricalDataMsgProtoBuf /
// processHistoricalDataEndMsgProtoBuf / processHistoricalDataUpdateMsgProtoBuf
// / processRealTimeBarMsgProtoBuf / processHeadTimestampMsgProtoBuf /
// processHistogramDataMsgProtoBuf / processHistoricalTicksMsgProtoBuf /
// processHistoricalTicksBidAskMsgProtoBuf /
// processHistoricalTicksLastMsgProtoBuf / processTickByTickMsgProtoBuf /
// processHistoricalScheduleMsgProtoBuf, plus the decodeHistoricalDataBar /
// decodeHistogramDataEntry / decodeHistoricalTick / decodeHistoricalTickBidAsk
// / decodeHistoricalTickLast helpers from decoder_utils.py.
//
// reqId absence: every message here follows
// `reqId = proto.reqId if HasField else NO_VALID_ID` — mirrored as
// `reqID := -1 ... if msg.ReqId != nil { reqID = int(msg.GetReqId()) }`,
// matching the convention already established in dispatch_proto_contractdata.go
// and dispatch_proto_accounts.go.
//
// Scalar optional fields elsewhere are read via the generated Get* accessor
// directly (no explicit HasField guard): proto3 optional Get* already
// returns the field's Go zero value when absent, which is exactly the
// official helpers' `if HasField(...) else <zero>` pattern for every field
// whose Python default is that same zero value (0, 0.0, "", false).
// Decimal fields go through decimal.Decimal(getter()) for the same reason —
// an absent field's getter returns "", which is decimal.Unset.

// handleHistoricalDataProto mirrors decoder.py processHistoricalDataMsgProtoBuf
// (IN 17, HISTORICAL_DATA). The official handler returns early (delivering no
// bars) when historicalDataBars is empty.
func (md *MessageDispatcher) handleHistoricalDataProto(body []byte) {
	var msg protopb.HistoricalData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalData proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	if len(msg.GetHistoricalDataBars()) == 0 {
		return
	}

	for _, barProto := range msg.GetHistoricalDataBars() {
		send(md.ctx, md.ch.Bars, event.Bar{
			ReqID: reqID,
			OHLCV: decodeHistoricalDataBarProto(barProto),
		})
	}
}

// handleHistoricalDataEndProto mirrors decoder.py
// processHistoricalDataEndMsgProtoBuf (IN 108, HISTORICAL_DATA_END).
func (md *MessageDispatcher) handleHistoricalDataEndProto(body []byte) {
	var msg protopb.HistoricalDataEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalDataEnd proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.Bars, event.Bar{ReqID: reqID, Done: true})
}

// handleHistoricalDataUpdateProto mirrors decoder.py
// processHistoricalDataUpdateMsgProtoBuf (IN 90, HISTORICAL_DATA_UPDATE).
// Only fires (with a populated historicalDataBar) when the original
// reqHistoricalData carried keepUpToDate=true; the official handler returns
// early when the sub-message is absent.
func (md *MessageDispatcher) handleHistoricalDataUpdateProto(body []byte) {
	var msg protopb.HistoricalDataUpdate
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalDataUpdate proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	if msg.GetHistoricalDataBar() == nil {
		return
	}

	send(md.ctx, md.ch.Bars, event.Bar{
		ReqID: reqID,
		OHLCV: decodeHistoricalDataBarProto(msg.GetHistoricalDataBar()),
	})
}

// decodeHistoricalDataBarProto mirrors decoder_utils.decodeHistoricalDataBar.
func decodeHistoricalDataBarProto(bp *protopb.HistoricalDataBar) event.OHLCV {
	return event.OHLCV{
		Date:   bp.GetDate(),
		Open:   bp.GetOpen(),
		High:   bp.GetHigh(),
		Low:    bp.GetLow(),
		Close:  bp.GetClose(),
		Volume: decimal.Decimal(bp.GetVolume()),
		WAP:    decimal.Decimal(bp.GetWAP()),
		Count:  int(bp.GetBarCount()),
	}
}

// handleRealTimeBarProto mirrors decoder.py processRealTimeBarMsgProtoBuf
// (IN 50, REAL_TIME_BARS). Unlike historical bars, this decodes inline (a
// different message shape, not HistoricalDataBar): the wire "time" field
// (epoch seconds) lands in OHLCV.Date as its decimal string, matching the
// legacy handler which reads the same wire int field with a raw String()
// read (dec.String()) rather than Int64().
func (md *MessageDispatcher) handleRealTimeBarProto(body []byte) {
	var msg protopb.RealTimeBarTick
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal RealTimeBarTick proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.Bars, event.Bar{
		ReqID: reqID,
		OHLCV: event.OHLCV{
			Date:   strconv.FormatInt(msg.GetTime(), 10),
			Open:   msg.GetOpen(),
			High:   msg.GetHigh(),
			Low:    msg.GetLow(),
			Close:  msg.GetClose(),
			Volume: decimal.Decimal(msg.GetVolume()),
			WAP:    decimal.Decimal(msg.GetWAP()),
			Count:  int(msg.GetCount()),
		},
	})
}

// handleHeadTimestampProto mirrors decoder.py processHeadTimestampMsgProtoBuf
// (IN 88, HEAD_TIMESTAMP).
func (md *MessageDispatcher) handleHeadTimestampProto(body []byte) {
	var msg protopb.HeadTimestamp
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HeadTimestamp proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.HeadTimestamps, event.HeadTimestamp{
		ReqID:     reqID,
		Time:      msg.GetHeadTimestamp(),
		Timestamp: time.Now(),
	})
}

// handleHistogramDataProto mirrors decoder.py
// processHistogramDataMsgProtoBuf (IN 89, HISTOGRAM_DATA).
func (md *MessageDispatcher) handleHistogramDataProto(body []byte) {
	var msg protopb.HistogramData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistogramData proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	entries := make([]event.HistogramEntry, 0, len(msg.GetHistogramDataEntries()))
	for _, ep := range msg.GetHistogramDataEntries() {
		entries = append(entries, event.HistogramEntry{
			Price: ep.GetPrice(),
			Size:  decimal.Decimal(ep.GetSize()),
		})
	}

	send(md.ctx, md.ch.Histograms, event.Histogram{
		ReqID:     reqID,
		Entries:   entries,
		Timestamp: time.Now(),
	})
}

// handleHistoricalTicksProto mirrors decoder.py
// processHistoricalTicksMsgProtoBuf (IN 96, HISTORICAL_TICKS — MIDPOINT).
func (md *MessageDispatcher) handleHistoricalTicksProto(body []byte) {
	var msg protopb.HistoricalTicks
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalTicks proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	ticks := make([]event.HistoricalTick, 0, len(msg.GetHistoricalTicks()))
	for _, tp := range msg.GetHistoricalTicks() {
		ticks = append(ticks, event.HistoricalTick{
			Time:  time.Unix(tp.GetTime(), 0),
			Price: tp.GetPrice(),
			Size:  decimal.Decimal(tp.GetSize()),
		})
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		MidPoint:  ticks,
		Done:      msg.GetIsDone(),
		Timestamp: time.Now(),
	})
}

// handleHistoricalTicksBidAskProto mirrors decoder.py
// processHistoricalTicksBidAskMsgProtoBuf (IN 97, HISTORICAL_TICKS_BID_ASK).
func (md *MessageDispatcher) handleHistoricalTicksBidAskProto(body []byte) {
	var msg protopb.HistoricalTicksBidAsk
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalTicksBidAsk proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	ticks := make([]event.HistoricalTickBidAsk, 0, len(msg.GetHistoricalTicksBidAsk()))
	for _, tp := range msg.GetHistoricalTicksBidAsk() {
		attr := tp.GetTickAttribBidAsk()
		ticks = append(ticks, event.HistoricalTickBidAsk{
			Time:        time.Unix(tp.GetTime(), 0),
			BidPastLow:  attr.GetBidPastLow(),
			AskPastHigh: attr.GetAskPastHigh(),
			BidPrice:    tp.GetPriceBid(),
			AskPrice:    tp.GetPriceAsk(),
			BidSize:     decimal.Decimal(tp.GetSizeBid()),
			AskSize:     decimal.Decimal(tp.GetSizeAsk()),
		})
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		BidAsk:    ticks,
		Done:      msg.GetIsDone(),
		Timestamp: time.Now(),
	})
}

// handleHistoricalTicksLastProto mirrors decoder.py
// processHistoricalTicksLastMsgProtoBuf (IN 98, HISTORICAL_TICKS_LAST).
func (md *MessageDispatcher) handleHistoricalTicksLastProto(body []byte) {
	var msg protopb.HistoricalTicksLast
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalTicksLast proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	ticks := make([]event.HistoricalTickLast, 0, len(msg.GetHistoricalTicksLast()))
	for _, tp := range msg.GetHistoricalTicksLast() {
		attr := tp.GetTickAttribLast()
		ticks = append(ticks, event.HistoricalTickLast{
			Time:              time.Unix(tp.GetTime(), 0),
			PastLimit:         attr.GetPastLimit(),
			Unreported:        attr.GetUnreported(),
			Price:             tp.GetPrice(),
			Size:              decimal.Decimal(tp.GetSize()),
			Exchange:          tp.GetExchange(),
			SpecialConditions: tp.GetSpecialConditions(),
		})
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		Last:      ticks,
		Done:      msg.GetIsDone(),
		Timestamp: time.Now(),
	})
}

// handleTickByTickProto mirrors decoder.py processTickByTickMsgProtoBuf
// (IN 99, TICK_BY_TICK). This is a 3-way variant dispatch keyed on tickType,
// each branch individually gated on the presence of its specific oneof
// sub-message (matching the official HasField checks): a tickType with the
// wrong or missing sub-message fires nothing, exactly like the official
// handler's guarded `if HasField(...)` bodies.
//
// The generated oneof accessors (GetHistoricalTickLast/BidAsk/MidPoint)
// already return nil unless the oneof currently holds that specific
// variant, which is precisely proto3's oneof-member HasField semantics —
// so a plain nil check reproduces the official guard exactly.
func (md *MessageDispatcher) handleTickByTickProto(body []byte) {
	var msg protopb.TickByTickData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickByTickData proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}
	tickType := int(msg.GetTickType())

	switch tickType {
	case event.TickByTickLast, event.TickByTickAllLast:
		tp := msg.GetHistoricalTickLast()
		if tp == nil {
			return
		}
		attr := tp.GetTickAttribLast()
		send(md.ctx, md.ch.TickByTick, event.TickByTick{
			ReqID:             reqID,
			Type:              tickType,
			Time:              time.Unix(tp.GetTime(), 0),
			Price:             tp.GetPrice(),
			Size:              decimal.Decimal(tp.GetSize()),
			PastLimit:         attr.GetPastLimit(),
			Unreported:        attr.GetUnreported(),
			Exchange:          tp.GetExchange(),
			SpecialConditions: tp.GetSpecialConditions(),
			Timestamp:         time.Now(),
		})

	case event.TickByTickBidAsk:
		tp := msg.GetHistoricalTickBidAsk()
		if tp == nil {
			return
		}
		attr := tp.GetTickAttribBidAsk()
		send(md.ctx, md.ch.TickByTick, event.TickByTick{
			ReqID:       reqID,
			Type:        tickType,
			Time:        time.Unix(tp.GetTime(), 0),
			BidPrice:    tp.GetPriceBid(),
			AskPrice:    tp.GetPriceAsk(),
			BidSize:     decimal.Decimal(tp.GetSizeBid()),
			AskSize:     decimal.Decimal(tp.GetSizeAsk()),
			BidPastLow:  attr.GetBidPastLow(),
			AskPastHigh: attr.GetAskPastHigh(),
			Timestamp:   time.Now(),
		})

	case event.TickByTickMidPoint:
		tp := msg.GetHistoricalTickMidPoint()
		if tp == nil {
			return
		}
		send(md.ctx, md.ch.TickByTick, event.TickByTick{
			ReqID:     reqID,
			Type:      tickType,
			Time:      time.Unix(tp.GetTime(), 0),
			MidPoint:  tp.GetPrice(),
			Timestamp: time.Now(),
		})

	default:
		// tickType 0 (None) or any unrecognized value: no-op, matching the
		// official handler's bare `pass` / silently-exhaustive if-elif chain.
	}
}

// handleHistoricalScheduleProto mirrors decoder.py
// processHistoricalScheduleMsgProtoBuf (IN 106, HISTORICAL_SCHEDULE):
// decoded inline (not via a shared decoder_utils helper), the SCHEDULE-
// whatToShow variant response to reqHistoricalData.
func (md *MessageDispatcher) handleHistoricalScheduleProto(body []byte) {
	var msg protopb.HistoricalSchedule
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalSchedule proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	sessions := make([]event.HistoricalSession, 0, len(msg.GetHistoricalSessions()))
	for _, sp := range msg.GetHistoricalSessions() {
		sessions = append(sessions, event.HistoricalSession{
			StartDateTime: sp.GetStartDateTime(),
			EndDateTime:   sp.GetEndDateTime(),
			RefDate:       sp.GetRefDate(),
		})
	}

	send(md.ctx, md.ch.Schedules, event.HistoricalSchedule{
		ReqID:         reqID,
		StartDateTime: msg.GetStartDateTime(),
		EndDateTime:   msg.GetEndDateTime(),
		TimeZone:      msg.GetTimeZone(),
		Sessions:      sessions,
		Timestamp:     time.Now(),
	})
}
