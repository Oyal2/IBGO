package dispatcher

import (
	"math"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the MARKET-DATA-family incoming protobuf decoders
// (tier 206): decoder.py processTickPriceMsgProtoBuf,
// processTickSizeMsgProtoBuf, processTickStringMsgProtoBuf,
// processTickGenericMsgProtoBuf, processMarketDataTypeMsgProtoBuf,
// processMarketDepthMsgProtoBuf, processMarketDepthL2MsgProtoBuf,
// processTickSnapshotEndMsgProtoBuf and processTickReqParamsMsgProtoBuf.
//
// Absent-field conventions mostly follow the same rule as the ORDERS-family
// decoders (dispatch_proto_orders.go): match whatever the corresponding
// dispatch.go legacy handler produces for an empty wire field, so a proto
// message and its legacy-wire equivalent yield indistinguishable
// event.Tick/event.MarketDepth/event.System values. Concretely:
//
//   - reqId/tickType fields the legacy handler reads with dec.Int() (plain
//     0 default): mapped via the proto's own Get*() accessor, which already
//     returns the Go zero value when the field is absent.
//   - price/value fields the legacy handler reads with dec.Float()
//     (UnsetFloat/math.MaxFloat64 default): mapped via protoFloat (defined
//     in dispatch_proto_orders.go, reused here — same package).
//   - size fields (Decimal): the proto carries them as wire strings exactly
//     like the legacy field; decimal.Decimal(msg.GetSize()) already yields
//     Unset ("") on an absent field, matching dec.Decimal() on an empty one.
//   - TickReqParams.minTick: the legacy handler reads it with
//     dec.FloatZero() (0 default, not UnsetFloat) — protoStringFloatZero
//     mirrors that, additionally parsing the proto's wire-string
//     representation (the official minTick field is a string, unlike
//     TickPrice/TickSize/TickGeneric's price/value, but per the official
//     decoder it is still cast to float64, never decimal.Decimal).
//
// One documented departure from "match dispatch.go's legacy handler
// exactly" is the market-depth position field: the official
// processMarketDepthMsgProtoBuf (L1) and processMarketDepthL2MsgProtoBuf
// (L2) default an absent position to two DIFFERENT sentinels (UNSET_INTEGER
// vs. plain 0) even though both wrap the identical nested MarketDepthData
// message — a genuine inconsistency in the official client that is
// preserved here verbatim rather than "fixed" to be internally consistent
// (see handleMarketDepthProto / handleMarketDepthL2Proto below). This
// diverges from dispatch.go's legacy handleMarketDepth/handleMarketDepthL2,
// which both use dec.Int() (0 default) for position, because the divergence
// exists only for a field the proto server would omit — an edge case the
// fixed-format legacy wire cannot represent at all — so there is no legacy
// behavior to stay identical to here; porting decoder.py's actual behavior
// takes precedence.

// tickType numeric values, ported from ibapi.ticktype.TickTypeEnum
// (verified via `python -c "from ibapi.ticktype import TickTypeEnum; ..."`
// against ibapi 10.45.1). IBGO carries tick types as plain ints (see
// event.Tick.TickType) with no symbolic constants of its own; these locals
// exist solely to make the sizeTickType lookup below readable.
const (
	tickTypeBid  = 1
	tickTypeAsk  = 2
	tickTypeLast = 4

	tickTypeBidSize  = 0
	tickTypeAskSize  = 3
	tickTypeLastSize = 5

	tickTypeDelayedBid  = 66
	tickTypeDelayedAsk  = 67
	tickTypeDelayedLast = 68

	tickTypeDelayedBidSize  = 69
	tickTypeDelayedAskSize  = 70
	tickTypeDelayedLastSize = 71
)

// tickSizeTypeForPrice ports the sizeTickType lookup embedded directly in
// decoder.py processTickPriceMsgProtoBuf (and, identically, the legacy
// processTickPriceMsg): decode-logic baked into the function, not proto
// data. Returns the paired size tick type and true when tickType is one of
// the six types that carries a paired size; (0, false) otherwise.
func tickSizeTypeForPrice(tickType int) (int, bool) {
	switch tickType {
	case tickTypeBid:
		return tickTypeBidSize, true
	case tickTypeAsk:
		return tickTypeAskSize, true
	case tickTypeLast:
		return tickTypeLastSize, true
	case tickTypeDelayedBid:
		return tickTypeDelayedBidSize, true
	case tickTypeDelayedAsk:
		return tickTypeDelayedAskSize, true
	case tickTypeDelayedLast:
		return tickTypeDelayedLastSize, true
	default:
		return 0, false
	}
}

// handleTickPriceProto mirrors decoder.py processTickPriceMsgProtoBuf
// (IN 1, TICK_PRICE). The proto combines price and size in a single wire
// message; the decoder fires the price event (matching dispatch.go
// handleTickPrice's combined Price+Size event.Tick shape) and then,
// exactly for BID/ASK/LAST/DELAYED_BID/DELAYED_ASK/DELAYED_LAST tick types,
// an ADDITIONAL synthetic tickSize-shaped event (matching handleTickSize's
// shape) — this second send is required because at this tier the server no
// longer transmits a separate TICK_SIZE wire message for those types; the
// data must be split back out here for downstream consumers that key off a
// dedicated *_SIZE tick type.
//
// attrMask (canAutoExecute/pastLimit/preOpen) decodes via bitwise AND
// against 1/2/4 in the official client, but IBGO's event.Tick has no field
// to carry a TickAttrib for plain tick-price updates and dispatch.go's
// legacy handleTickPrice already discards this data entirely (it never
// reads past the size field) — so it is intentionally decoded nowhere on
// either path here, preserving identical downstream events.
func (md *MessageDispatcher) handleTickPriceProto(body []byte) {
	var msg protopb.TickPrice
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickPrice proto", "err", err)
		return
	}

	reqID := int(msg.GetReqId())
	tickType := int(msg.GetTickType())
	size := decimal.Decimal(msg.GetSize())

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Price: protoFloat(msg.Price), Size: size,
		Timestamp: time.Now(),
	})

	if sizeTickType, ok := tickSizeTypeForPrice(tickType); ok {
		send(md.ctx, md.ch.Ticks, event.Tick{
			ReqID: reqID, TickType: sizeTickType, Size: size,
			Timestamp: time.Now(),
		})
	}
}

// handleTickSizeProto mirrors decoder.py processTickSizeMsgProtoBuf (IN 2,
// TICK_SIZE). The official decoder gates the wrapper call on
// tickType != NOT_SET; dispatch.go's legacy handleTickSize has no such
// guard (it always sends), so this decoder matches the legacy Go behavior
// unconditionally rather than the python guard, per the file's overriding
// "identical downstream events to dispatch.go" rule.
func (md *MessageDispatcher) handleTickSizeProto(body []byte) {
	var msg protopb.TickSize
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickSize proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:    int(msg.GetReqId()),
		TickType: int(msg.GetTickType()),
		Size:     decimal.Decimal(msg.GetSize()),

		Timestamp: time.Now(),
	})
}

// handleTickStringProto mirrors decoder.py processTickStringMsgProtoBuf
// (IN 46, TICK_STRING), matching dispatch.go handleTickString's shape.
func (md *MessageDispatcher) handleTickStringProto(body []byte) {
	var msg protopb.TickString
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickString proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     int(msg.GetReqId()),
		TickType:  int(msg.GetTickType()),
		Value:     msg.GetValue(),
		Timestamp: time.Now(),
	})
}

// handleTickGenericProto mirrors decoder.py processTickGenericMsgProtoBuf
// (IN 45, TICK_GENERIC). dispatch.go's legacy handleTickGeneric carries the
// generic value in event.Tick.Price (the same field tickPrice uses); this
// decoder matches that shape, with the legacy dec.Float() absent -> UnsetFloat
// convention via protoFloat.
func (md *MessageDispatcher) handleTickGenericProto(body []byte) {
	var msg protopb.TickGeneric
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickGeneric proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     int(msg.GetReqId()),
		TickType:  int(msg.GetTickType()),
		Price:     protoFloat(msg.Value),
		Timestamp: time.Now(),
	})
}

// handleTickOptionComputationProto mirrors decoder.py
// processTickOptionComputationMsgProtoBuf (IN 21, TICK_OPTION_COMPUTATION),
// matching dispatch.go handleTickOptionComputation's event.Tick{Greeks} shape.
//
// This message carries every option model value the library exposes: implied
// vol, the greeks, and the model option price. It is also the reply to
// reqCalcOptionPrice and reqCalcImpliedVolatility.
//
// Without this decoder the protobuf tiers dropped the message on the default
// arm of dispatchProtoBuf, which silently removed all option greeks from live
// option subscriptions and made reqCalcOptionPrice appear to never answer.
//
// The legacy handler normalizes IB's "not computed" sentinels (impliedVol < 0,
// delta == -2, optPrice/pvDividend == -1) to math.MaxFloat64, and absent
// numeric fields to the same. Both conventions are reproduced here so a
// consumer cannot tell the two wire formats apart.
func (md *MessageDispatcher) handleTickOptionComputationProto(body []byte) {
	var msg protopb.TickOptionComputation
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickOptionComputation proto", "err", err)
		return
	}

	greeks := event.TickGreeks{
		TickAttrib: int(msg.GetTickAttrib()),
		ImpliedVol: protoFloat(msg.ImpliedVol),
		Delta:      protoFloat(msg.Delta),
		OptPrice:   protoFloat(msg.OptPrice),
		PvDividend: protoFloat(msg.PvDividend),
		Gamma:      protoFloat(msg.Gamma),
		Vega:       protoFloat(msg.Vega),
		Theta:      protoFloat(msg.Theta),
		UndPrice:   protoFloat(msg.UndPrice),
	}

	// Sentinel normalization, matching the legacy handler exactly.
	if greeks.ImpliedVol < 0 { // -1 = not computed
		greeks.ImpliedVol = math.MaxFloat64
	}
	if greeks.Delta == -2 { // -2 = not computed
		greeks.Delta = math.MaxFloat64
	}
	if greeks.OptPrice == -1 {
		greeks.OptPrice = math.MaxFloat64
	}
	if greeks.PvDividend == -1 {
		greeks.PvDividend = math.MaxFloat64
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     int(msg.GetReqId()),
		TickType:  int(msg.GetTickType()),
		Greeks:    &greeks,
		Timestamp: time.Now(),
	})
}

// handleTickSnapshotEndProto mirrors decoder.py
// processTickSnapshotEndMsgProtoBuf (IN 57, TICK_SNAPSHOT_END), matching
// dispatch.go handleTickSnapshotEnd's TickType=-1 sentinel.
func (md *MessageDispatcher) handleTickSnapshotEndProto(body []byte) {
	var msg protopb.TickSnapshotEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickSnapshotEnd proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     int(msg.GetReqId()),
		TickType:  -1, // Sentinel: snapshot complete.
		Timestamp: time.Now(),
	})
}

// handleMarketDataTypeProto mirrors decoder.py
// processMarketDataTypeMsgProtoBuf (IN 58, MARKET_DATA_TYPE), matching
// dispatch.go handleMarketDataType's event.System shape.
func (md *MessageDispatcher) handleMarketDataTypeProto(body []byte) {
	var msg protopb.MarketDataType
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal MarketDataType proto", "err", err)
		return
	}

	reqID := int(msg.GetReqId())
	marketDataType := int(msg.GetMarketDataType())

	md.logger.Debug("market data type",
		"req_id", reqID,
		"market_data_type", marketDataType,
	)

	send(md.ctx, md.ch.System, event.System{
		Type:           event.SystemTypeMarketDataType,
		ReqID:          reqID,
		MarketDataType: marketDataType,
		Timestamp:      time.Now(),
	})
}

// protoStringFloatZero maps a proto wire-string field, parsed as float64,
// to the legacy d.FloatZero() convention: absent or unparseable -> 0. Used
// for TickReqParams.minTick, which the official decoder casts to float64
// (never decimal.Decimal, per the "minTick is always float" rule used
// elsewhere in this project) and dispatch.go's legacy handleTickReqParams
// reads with dec.FloatZero() (0 default, not UnsetFloat).
func protoStringFloatZero(s *string) float64 {
	if s == nil || *s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(*s, 64)
	if err != nil {
		return 0
	}
	return v
}

// handleTickReqParamsProto mirrors decoder.py
// processTickReqParamsMsgProtoBuf (IN 81, TICK_REQ_PARAMS), matching
// dispatch.go handleTickReqParams's synthetic TickTypeReqParams event
// shape. The proto also declares lastPricePrecision/lastSizePrecision, but
// the official decoder reads the proto message and never passes those two
// fields to the wrapper callback — left unmapped here too, since
// event.TickReqParams has no corresponding fields.
func (md *MessageDispatcher) handleTickReqParamsProto(body []byte) {
	var msg protopb.TickReqParams
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal TickReqParams proto", "err", err)
		return
	}

	params := event.TickReqParams{
		MinTick:             protoStringFloatZero(msg.MinTick),
		BBOExchange:         msg.GetBboExchange(),
		SnapshotPermissions: int(msg.GetSnapshotPermissions()),
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     int(msg.GetReqId()),
		TickType:  event.TickTypeReqParams,
		ReqParams: &params,
		Timestamp: time.Now(),
	})
}

// handleMarketDepthProto mirrors decoder.py processMarketDepthMsgProtoBuf
// (IN 12, MARKET_DEPTH — L1 book updates keyed by row position). The
// official decoder returns early (delivering nothing) when the nested
// marketDepthData submessage itself is absent.
//
// position absent -> order.UnsetInt (UNSET_INTEGER), matching the official
// decoder exactly; see the file header for why this intentionally diverges
// from dispatch.go's legacy handleMarketDepth (dec.Int(), 0 default) and
// from handleMarketDepthL2Proto's own 0 default for the identical field.
func (md *MessageDispatcher) handleMarketDepthProto(body []byte) {
	var msg protopb.MarketDepth
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal MarketDepth proto", "err", err)
		return
	}
	data := msg.GetMarketDepthData()
	if data == nil {
		return
	}

	send(md.ctx, md.ch.Depth, event.MarketDepth{
		ReqID:     int(msg.GetReqId()),
		Position:  protoIntUnset(data.Position),
		Operation: protoIntUnset(data.Operation),
		Side:      protoIntUnset(data.Side),
		Price:     protoFloat(data.Price),
		Size:      decimal.Decimal(data.GetSize()),
		Timestamp: time.Now(),
	})
}

// handleMarketDepthL2Proto mirrors decoder.py
// processMarketDepthL2MsgProtoBuf (IN 13, MARKET_DEPTH_L2). Wraps the
// identical MarketDepthData submessage as handleMarketDepthProto (same
// early-return when absent), but position absent -> plain 0 here, not
// order.UnsetInt — the official client's genuine L1/L2 inconsistency for
// this one field, preserved verbatim (see file header).
func (md *MessageDispatcher) handleMarketDepthL2Proto(body []byte) {
	var msg protopb.MarketDepthL2
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal MarketDepthL2 proto", "err", err)
		return
	}
	data := msg.GetMarketDepthData()
	if data == nil {
		return
	}

	send(md.ctx, md.ch.Depth, event.MarketDepth{
		IsL2:         true,
		ReqID:        int(msg.GetReqId()),
		Position:     int(data.GetPosition()), // absent -> 0, not UnsetInt (see doc comment)
		MarketMaker:  data.GetMarketMaker(),
		Operation:    protoIntUnset(data.Operation),
		Side:         protoIntUnset(data.Side),
		Price:        protoFloat(data.Price),
		Size:         decimal.Decimal(data.GetSize()),
		IsSmartDepth: data.GetIsSmartDepth(),
		Timestamp:    time.Now(),
	})
}
