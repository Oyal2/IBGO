package dispatcher

import (
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the SCANNER / FUNDAMENTAL DATA / PnL-family incoming
// protobuf decoders (tier 210): decoder.py
// processScannerParametersMsgProtoBuf, processScannerDataMsgProtoBuf,
// processFundamentalsDataMsgProtoBuf, processPnLMsgProtoBuf, and
// processPnLSingleMsgProtoBuf.

// handleScannerParametersProto mirrors decoder.py
// processScannerParametersMsgProtoBuf (IN 19, SCANNER_PARAMETERS).
func (md *MessageDispatcher) handleScannerParametersProto(body []byte) {
	var msg protopb.ScannerParameters
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ScannerParameters proto", "err", err)
		return
	}
	send(md.ctx, md.ch.ScannerParams, event.ScannerParameters{
		XML:       msg.GetXml(),
		Timestamp: time.Now(),
	})
}

// handleScannerDataProto mirrors decoder.py processScannerDataMsgProtoBuf
// (IN 20, SCANNER_DATA).
//
// Two quirks replicated exactly from the official decoder:
//
//  1. marketName is populated only when the element's contract sub-message
//     is present — it is read from element.marketName gated on
//     element.HasField('contract'), NOT on marketName's own optional
//     presence. A wire payload that carries marketName but no contract
//     leaves MarketName unset on the resulting event, matching the
//     official behavior bit for bit.
//  2. The protobuf wire format has no dedicated scannerDataEnd message (the
//     legacy NUL-delimited format's IN 20 carries an explicit row count and
//     no separate end message either, but the Go legacy handler
//     synthesizes a Done event the same way). After the entire element
//     loop finishes — including when there are zero elements — a terminal
//     event.ScannerData{Done: true} is fired unconditionally, mirroring
//     wrapper.scannerDataEnd(reqId) being called unconditionally after the
//     loop in the official client.
func (md *MessageDispatcher) handleScannerDataProto(body []byte) {
	var msg protopb.ScannerData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ScannerData proto", "err", err)
		return
	}

	reqID := int(msg.GetReqId())

	for _, el := range msg.GetScannerDataElement() {
		evt := event.ScannerData{
			ReqID:      reqID,
			Rank:       int(el.GetRank()),
			Distance:   el.GetDistance(),
			Benchmark:  el.GetBenchmark(),
			Projection: el.GetProjection(),
			LegsStr:    el.GetComboKey(),
			Timestamp:  time.Now(),
		}
		if el.Contract != nil {
			con := decodeContractProto(el.GetContract())
			evt.ConID = con.ConID
			evt.Symbol = con.Symbol
			evt.SecType = con.SecType
			evt.LastTradeDateOrContractMonth = con.LastTradeDateOrContractMonth
			evt.Strike = con.Strike
			evt.Right = con.Right
			evt.Exchange = con.Exchange
			evt.Currency = con.Currency
			evt.LocalSymbol = con.LocalSymbol
			evt.TradingClass = con.TradingClass
			evt.MarketName = el.GetMarketName()
		}
		send(md.ctx, md.ch.ScannerData, evt)
	}

	send(md.ctx, md.ch.ScannerData, event.ScannerData{
		ReqID:     reqID,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleFundamentalDataProto mirrors decoder.py
// processFundamentalsDataMsgProtoBuf (IN 51, FUNDAMENTAL_DATA).
func (md *MessageDispatcher) handleFundamentalDataProto(body []byte) {
	var msg protopb.FundamentalsData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal FundamentalsData proto", "err", err)
		return
	}
	send(md.ctx, md.ch.FundamentalData, event.FundamentalData{
		ReqID:     int(msg.GetReqId()),
		Data:      msg.GetData(),
		Timestamp: time.Now(),
	})
}

// handlePnLProto mirrors decoder.py processPnLMsgProtoBuf (IN 94, PNL).
// dailyPnL/unrealizedPnL/realizedPnL are plain float64 fields (unlike
// PnLSingle's Decimal position) that fall back to the library's
// UNSET_DOUBLE sentinel (math.MaxFloat64, via protoFloat) when absent.
func (md *MessageDispatcher) handlePnLProto(body []byte) {
	var msg protopb.PnL
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PnL proto", "err", err)
		return
	}
	send(md.ctx, md.ch.PnL, event.PnL{
		ReqID:         int(msg.GetReqId()),
		DailyPnL:      protoFloat(msg.DailyPnL),
		UnrealizedPnL: protoFloat(msg.UnrealizedPnL),
		RealizedPnL:   protoFloat(msg.RealizedPnL),
		Timestamp:     time.Now(),
	})
}

// handlePnLSingleProto mirrors decoder.py processPnLSingleMsgProtoBuf
// (IN 95, PNL_SINGLE). position carries the wire string straight into
// decimal.Decimal (absent -> Unset, ""); dailyPnL/unrealizedPnL/
// realizedPnL/value stay float64 with the same UNSET_DOUBLE fallback as
// handlePnLProto.
func (md *MessageDispatcher) handlePnLSingleProto(body []byte) {
	var msg protopb.PnLSingle
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PnLSingle proto", "err", err)
		return
	}
	send(md.ctx, md.ch.PnL, event.PnL{
		Single:        true,
		ReqID:         int(msg.GetReqId()),
		Position:      decimal.Decimal(msg.GetPosition()), // absent -> Unset ("")
		DailyPnL:      protoFloat(msg.DailyPnL),
		UnrealizedPnL: protoFloat(msg.UnrealizedPnL),
		RealizedPnL:   protoFloat(msg.RealizedPnL),
		Value:         protoFloat(msg.Value),
		Timestamp:     time.Now(),
	})
}
