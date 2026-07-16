// Package dispatcher decodes raw TWS messages and routes them
// to the appropriate typed event channels.
//
// The dispatcher runs as a single goroutine owned by the client.
// Because it is single-threaded, no locks are needed inside the
// routing logic — the only synchronization is the channels themselves.
package dispatcher

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/order"
)

// Channels holds all typed event channels that the dispatcher writes to.
// These are send-only from the dispatcher's perspective.
type Channels struct {
	Ticks           chan<- event.Tick
	Orders          chan<- event.Order
	Bars            chan<- event.Bar
	Errors          chan<- event.IBError
	Positions       chan<- event.Position
	Account         chan<- event.Account
	System          chan<- event.System
	Contracts       chan<- event.ContractDetails
	Portfolio       chan<- event.Portfolio
	Executions      chan<- event.Execution
	Commissions     chan<- event.Commission
	AccountSummary  chan<- event.AccountSummary
	FundamentalData chan<- event.FundamentalData
	SymbolSamples   chan<- event.SymbolSamples
	PnL             chan<- event.PnL
	Depth           chan<- event.MarketDepth
	DepthExchanges  chan<- event.DepthExchanges
	TickByTick      chan<- event.TickByTick
	HistoricalTicks chan<- event.HistoricalTicks
	OptionChains    chan<- event.OptionChainParams
	HeadTimestamps  chan<- event.HeadTimestamp
	Histograms      chan<- event.Histogram
	Schedules       chan<- event.HistoricalSchedule
	ScannerData     chan<- event.ScannerData
	ScannerParams   chan<- event.ScannerParameters
	PositionsMulti  chan<- event.PositionMulti
	AccountMulti    chan<- event.AccountMulti
	NewsBulletins   chan<- event.NewsBulletin
	NewsProviders   chan<- event.NewsProviders
	NewsArticles    chan<- event.NewsArticle
	HistoricalNews  chan<- event.HistoricalNews
	TickNews        chan<- event.TickNews
	Wsh             chan<- event.Wsh
	FA              chan<- event.FA
	SoftDollarTiers chan<- event.SoftDollarTiers
	FamilyCodes     chan<- event.FamilyCodes
	SmartComponents chan<- event.SmartComponents
	MarketRules     chan<- event.MarketRule
	DisplayGroups   chan<- event.DisplayGroup
	Verify          chan<- event.Verify
}

// NextOrderIDFunc is called when a NextValidID message is receivemd.
// The client uses this to set its internal order ID counter and
// signal that the connection is ready.
type NextOrderIDFunc func(id int)

// ManagedAccountsFunc is called when a ManagedAccounts message is
// received during connect. The accounts slice contains the account
// codes available to this connection.
type ManagedAccountsFunc func(accounts []string)

// Callbacks groups the callback functions that the dispatcher invokes
// to push state back to the client.
type Callbacks struct {
	OnNextOrderID     NextOrderIDFunc
	OnManagedAccounts ManagedAccountsFunc
}

// MessageDispatcher reads raw messages from the transport layer, decodes
// the message type ID, parses the payload, and routes the resulting
// typed event to the appropriate channel.
type MessageDispatcher struct {
	ctx           context.Context
	ch            Channels
	serverVersion int
	logger        *slog.Logger
	cb            Callbacks
}

// NewMessageDispatcher creates a MessageDispatcher that writes events to
// the provided channels. Channel deliveries are lossless blocking sends;
// ctx is the escape hatch that aborts in-flight sends on shutdown.
func NewMessageDispatcher(ctx context.Context, ch Channels, serverVersion int, logger *slog.Logger, cb Callbacks) *MessageDispatcher {
	return &MessageDispatcher{
		ctx:           ctx,
		ch:            ch,
		serverVersion: serverVersion,
		logger:        logger,
		cb:            cb,
	}
}

// MessageDispatcher decodes a single raw message and routes it to the
// appropriate typed channel. Called by the client's dispatch goroutine
// for each message received from the transport layer.
//
// Messages that cannot be parsed are logged and dropped — they do not
// crash the dispatch loop.
func (md *MessageDispatcher) Dispatch(data []byte) {
	// At/above MIN_SERVER_VER_PROTOBUF (201) the msgId is a raw 4-byte
	// big-endian prefix; below, it is an ASCII decimal field up to the
	// first NUL (identical to the historical first dec.Int() read).
	msgType, body := protocol.ExtractMsgID(data, md.serverVersion >= protocol.MinServerVerProtobuf)

	// msgIds above the protobuf offset flag the body as serialized
	// protobuf rather than NUL-delimited fields (client.py run()).
	if msgType > protocol.ProtobufMsgIDOffset {
		md.dispatchProtoBuf(msgType-protocol.ProtobufMsgIDOffset, body)
		return
	}

	dec := protocol.NewDecoder(body)

	switch msgType {
	case protocol.InTickPrice:
		md.handleTickPrice(dec)
	case protocol.InTickSize:
		md.handleTickSize(dec)
	case protocol.InTickString:
		md.handleTickString(dec)
	case protocol.InTickGeneric:
		md.handleTickGeneric(dec)
	case protocol.InTickSnapshotEnd:
		md.handleTickSnapshotEnd(dec)
	case protocol.InOrderStatus:
		md.handleOrderStatus(dec)
	case protocol.InOpenOrder:
		md.handleOpenOrder(dec)
	case protocol.InNextValidID:
		md.handleNextValidID(dec)
	case protocol.InErrMsg:
		md.handleErrMsg(dec)
	case protocol.InHistoricalData:
		md.handleHistoricalData(dec)
	case protocol.InHistoricalDataEnd:
		md.handleHistoricalDataEnd(dec)
	case protocol.InHistoricalDataUpdate:
		md.handleHistoricalDataUpdate(dec)
	case protocol.InCurrentTimeInMillis:
		md.handleCurrentTimeInMillis(dec)
	case protocol.InRealTimeBars:
		md.handleRealTimeBars(dec)
	case protocol.InPositionData:
		md.handlePositionData(dec)
	case protocol.InPositionEnd:
		md.handlePositionEnd(dec)
	case protocol.InAcctValue:
		md.handleAccountValue(dec)
	case protocol.InContractData:
		md.handleContractData(dec)
	case protocol.InContractDataEnd:
		md.handleContractDataEnd(dec)
	case protocol.InOpenOrderEnd:
		md.handleOpenOrderEnd(dec)
	case protocol.InAcctDownloadEnd:
		md.handleAcctDownloadEnd(dec)
	case protocol.InCurrentTime:
		md.handleCurrentTime(dec)
	case protocol.InManagedAccts:
		md.handleManagedAccounts(dec)
	case protocol.InExecutionData:
		md.handleExecutionData(dec)
	case protocol.InExecDetailsEnd:
		md.handleExecDetailsEnd(dec)
	case protocol.InCommissionReport:
		md.handleCommissionReport(dec)
	case protocol.InPortfolioValue:
		md.handlePortfolioValue(dec)
	case protocol.InAccountSummary:
		md.handleAccountSummary(dec)
	case protocol.InAccountSummaryEnd:
		md.handleAccountSummaryEnd(dec)
	case protocol.InMarketDataType:
		md.handleMarketDataType(dec)
	case protocol.InFundamentalData:
		md.handleFundamentalData(dec)
	case protocol.InMatchingSymbol:
		md.handleSymbolSamples(dec)
	case protocol.InCompletedOrder:
		md.handleCompletedOrder(dec)
	case protocol.InCompletedOrdersEnd:
		md.handleCompletedOrdersEnd(dec)
	case protocol.InAcctUpdateTime:
		md.handleAcctUpdateTime(dec)
	case protocol.InTickOptionComputation:
		md.handleTickOptionComputation(dec)
	case protocol.InTickReqParams:
		md.handleTickReqParams(dec)
	case protocol.InPnL:
		md.handlePnL(dec)
	case protocol.InPnLSingle:
		md.handlePnLSingle(dec)
	case protocol.InMarketDepth:
		md.handleMarketDepth(dec)
	case protocol.InMarketDepthL2:
		md.handleMarketDepthL2(dec)
	case protocol.InMktDepthExchanges:
		md.handleMktDepthExchanges(dec)
	case protocol.InRerouteMktDataReq:
		md.handleReroute(dec, event.SystemTypeRerouteMktData)
	case protocol.InRerouteMktDepthReq:
		md.handleReroute(dec, event.SystemTypeRerouteMktDepth)
	case protocol.InTickByTick:
		md.handleTickByTick(dec)
	case protocol.InHistoricalTicks:
		md.handleHistoricalTicksMidPoint(dec)
	case protocol.InHistoricalTicksBidAsk:
		md.handleHistoricalTicksBidAsk(dec)
	case protocol.InHistoricalTicksLast:
		md.handleHistoricalTicksLast(dec)
	case protocol.InSecurityDefOptParams:
		md.handleSecDefOptParams(dec)
	case protocol.InSecurityDefOptParamsEnd:
		md.handleSecDefOptParamsEnd(dec)
	case protocol.InHeadTimestamp:
		md.handleHeadTimestamp(dec)
	case protocol.InHistogramData:
		md.handleHistogramData(dec)
	case protocol.InHistoricalSchedule:
		md.handleHistoricalSchedule(dec)
	case protocol.InScannerData:
		md.handleScannerData(dec)
	case protocol.InScannerParameters:
		md.handleScannerParameters(dec)
	case protocol.InPositionMulti:
		md.handlePositionMulti(dec)
	case protocol.InPositionMultiEnd:
		md.handlePositionMultiEnd(dec)
	case protocol.InAccountUpdateMulti:
		md.handleAccountUpdateMulti(dec)
	case protocol.InAccountUpdateMultiEnd:
		md.handleAccountUpdateMultiEnd(dec)
	case protocol.InUserInfo:
		md.handleUserInfo(dec)
	case protocol.InNewsBulletins:
		md.handleNewsBulletin(dec)
	case protocol.InNewsProviders:
		md.handleNewsProviders(dec)
	case protocol.InNewsArticle:
		md.handleNewsArticle(dec)
	case protocol.InHistoricalNews:
		md.handleHistoricalNews(dec)
	case protocol.InHistoricalNewsEnd:
		md.handleHistoricalNewsEnd(dec)
	case protocol.InTickNews:
		md.handleTickNews(dec)
	case protocol.InWshMetaData:
		md.handleWshMetaData(dec)
	case protocol.InWshEventData:
		md.handleWshEventData(dec)
	case protocol.InReceiveFA:
		md.handleReceiveFA(dec)
	case protocol.InReplaceFAEnd:
		md.handleReplaceFAEnd(dec)
	case protocol.InSoftDollarTiers:
		md.handleSoftDollarTiers(dec)
	case protocol.InFamilyCodes:
		md.handleFamilyCodes(dec)
	case protocol.InSmartComponents:
		md.handleSmartComponents(dec)
	case protocol.InMarketRule:
		md.handleMarketRule(dec)
	case protocol.InDisplayGroupList:
		md.handleDisplayGroupList(dec)
	case protocol.InDisplayGroupUpdated:
		md.handleDisplayGroupUpdated(dec)
	case protocol.InVerifyMessageAPI:
		md.handleVerifyMessageAPI(dec)
	case protocol.InVerifyCompleted:
		md.handleVerifyCompleted(dec)
	case protocol.InVerifyAndAuthMessageAPI:
		md.handleVerifyAndAuthMessageAPI(dec)
	case protocol.InVerifyAndAuthCompleted:
		md.handleVerifyAndAuthCompleted(dec)
	case protocol.InTickEFP:
		md.handleTickEFP(dec)
	case protocol.InDeltaNeutralValidation:
		md.handleDeltaNeutralValidation(dec)
	case protocol.InBondContractData:
		md.handleBondContractData(dec)
	default:
		md.logger.Debug("unhandled message type",
			"msg_type", msgType,
			"remaining_fields", dec.Remaining(),
		)
	}

	// A handler that ran out of fields decoded a malformed or truncated
	// message. The official client reports this as error 508 (BAD_MESSAGE)
	// and skips the message; framing keeps the stream itself intact.
	if dec.Underrun() {
		md.logger.Warn("malformed message: decoder ran past end of fields",
			"msg_type", msgType,
		)
		send(md.ctx, md.ch.Errors, event.IBError{
			ReqID:     -1,
			Code:      badMessageCode,
			Message:   fmt.Sprintf("Bad message: type %d carried fewer fields than expected", msgType),
			Severity:  event.ErrorSeveritySystem,
			Timestamp: time.Now(),
		})
	}
}

// badMessageCode matches the official client's BAD_MESSAGE error code.
const badMessageCode = 508

// ---------------------------------------------------------------------------
// Market data handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleTickPrice(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	price := dec.Float()
	size := dec.Decimal()

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Price: price, Size: size,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleTickSize(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	size := dec.Decimal()

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Size: size,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleTickString(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	value := dec.String()

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Value: value,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleTickGeneric(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	value := dec.Float()

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Price: value,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleTickSnapshotEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: -1, // Sentinel: snapshot complete.
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleMarketDataType(dec protocol.Decoder) {
	reqID := dec.Int()
	marketDataType := dec.Int()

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

// ---------------------------------------------------------------------------
// Order handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleOrderStatus(dec protocol.Decoder) {
	// v9.72+: no version field for orderStatus.
	orderID := dec.Int()
	status := dec.String()
	filled := dec.Decimal()
	remaining := dec.Decimal()
	avgFillPrice := dec.Float()
	permID := dec.Int()
	_ = dec.Int() // parentID
	lastFillPrice := dec.Float()
	clientID := dec.Int()
	whyHeld := dec.String()

	send(md.ctx, md.ch.Orders, event.Order{
		Type:          classifyOrderStatus(status),
		OrderID:       orderID,
		ClientID:      clientID,
		PermID:        permID,
		Status:        status,
		Filled:        filled,
		Remaining:     remaining,
		AvgFillPrice:  avgFillPrice,
		LastFillPrice: lastFillPrice,
		WhyHeld:       whyHeld,
		Timestamp:     time.Now(),
	})
}

func (md *MessageDispatcher) handleOpenOrder(dec protocol.Decoder) {
	con, ord, st := protocol.DecodeOpenOrder(dec, md.serverVersion)

	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeOpened,
		OrderID:   ord.OrderID,
		ClientID:  ord.ClientID,
		PermID:    ord.PermID,
		Status:    st.Status,
		Timestamp: time.Now(),
		Contract:  &con,
		Order:     &ord,
		State:     &st,
	})
}

// handleCompletedOrder mirrors decoder.py processCompletedOrder: full
// contract/order/orderState details for one completed order.
func (md *MessageDispatcher) handleCompletedOrder(dec protocol.Decoder) {
	con, ord, st := protocol.DecodeCompletedOrder(dec, md.serverVersion)

	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeCompleted,
		OrderID:   ord.OrderID,
		ClientID:  ord.ClientID,
		PermID:    ord.PermID,
		Status:    st.Status,
		Timestamp: time.Now(),
		Contract:  &con,
		Order:     &ord,
		State:     &st,
	})
}

func (md *MessageDispatcher) handleCompletedOrdersEnd(_ protocol.Decoder) {
	send(md.ctx, md.ch.Orders, event.Order{
		Type:      event.OrderTypeCompleted,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleSymbolSamples mirrors decoder.py processSymbolSamplesMsg. The
// description and issuerId fields are present for server >= 176
// (BOND_ISSUERID).
func (md *MessageDispatcher) handleSymbolSamples(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	descriptions := make([]event.ContractDescription, 0, count)
	for i := 0; i < count; i++ {
		var desc event.ContractDescription
		desc.Contract.ConID = dec.Int()
		desc.Contract.Symbol = dec.String()
		desc.Contract.SecType = dec.String()
		desc.Contract.PrimaryExchange = dec.String()
		desc.Contract.Currency = dec.String()

		derivCount := dec.Int()
		desc.DerivativeSecTypes = make([]string, 0, derivCount)
		for j := 0; j < derivCount; j++ {
			desc.DerivativeSecTypes = append(desc.DerivativeSecTypes, dec.String())
		}

		if md.serverVersion >= protocol.MinServerVerBondIssuerID {
			desc.Contract.Description = dec.String()
			desc.Contract.IssuerID = dec.String()
		}
		descriptions = append(descriptions, desc)
	}

	send(md.ctx, md.ch.SymbolSamples, event.SymbolSamples{
		ReqID:        reqID,
		Descriptions: descriptions,
		Timestamp:    time.Now(),
	})
}

// handleTickOptionComputation mirrors decoder.py
// processTickOptionComputationMsg. For servers >= 156
// (PRICE_BASED_VOLATILITY) there is no leading version field and a
// tickAttrib field is present. Wire "not computed" indicators
// (impliedVol < 0, delta == -2, optPrice/pvDividend == -1) are
// normalized to math.MaxFloat64.
func (md *MessageDispatcher) handleTickOptionComputation(dec protocol.Decoder) {
	version := md.serverVersion
	if md.serverVersion < protocol.MinServerVerPriceBasedVolatility {
		version = dec.Int()
	}

	reqID := dec.Int()
	tickType := dec.Int()

	greeks := event.TickGreeks{
		OptPrice:   math.MaxFloat64,
		PvDividend: math.MaxFloat64,
		Gamma:      math.MaxFloat64,
		Vega:       math.MaxFloat64,
		Theta:      math.MaxFloat64,
		UndPrice:   math.MaxFloat64,
	}

	if md.serverVersion >= protocol.MinServerVerPriceBasedVolatility {
		greeks.TickAttrib = dec.Int()
	}

	greeks.ImpliedVol = dec.FloatZero()
	greeks.Delta = dec.FloatZero()
	if greeks.ImpliedVol < 0 { // -1 = not computed
		greeks.ImpliedVol = math.MaxFloat64
	}
	if greeks.Delta == -2 { // -2 = not computed
		greeks.Delta = math.MaxFloat64
	}

	// version >= 6 always holds for the v100+ handshake floor; the
	// official fallback for MODEL_OPTION tick types predates it.
	if version >= 6 {
		greeks.OptPrice = dec.FloatZero()
		greeks.PvDividend = dec.FloatZero()
		if greeks.OptPrice == -1 {
			greeks.OptPrice = math.MaxFloat64
		}
		if greeks.PvDividend == -1 {
			greeks.PvDividend = math.MaxFloat64
		}

		greeks.Gamma = dec.FloatZero()
		greeks.Vega = dec.FloatZero()
		greeks.Theta = dec.FloatZero()
		greeks.UndPrice = dec.FloatZero()
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     reqID,
		TickType:  tickType,
		Greeks:    &greeks,
		Timestamp: time.Now(),
	})
}

// handleTickReqParams delivers per-subscription market data parameters on
// the Ticks channel with the synthetic TickTypeReqParams type.
func (md *MessageDispatcher) handleTickReqParams(dec protocol.Decoder) {
	reqID := dec.Int()
	params := event.TickReqParams{
		MinTick:             dec.FloatZero(),
		BBOExchange:         dec.String(),
		SnapshotPermissions: dec.Int(),
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     reqID,
		TickType:  event.TickTypeReqParams,
		ReqParams: &params,
		Timestamp: time.Now(),
	})
}

// handlePnL mirrors decoder.py processPnLMsg.
func (md *MessageDispatcher) handlePnL(dec protocol.Decoder) {
	evt := event.PnL{
		ReqID:         dec.Int(),
		DailyPnL:      dec.FloatZero(),
		UnrealizedPnL: math.MaxFloat64,
		RealizedPnL:   math.MaxFloat64,
		Timestamp:     time.Now(),
	}
	if md.serverVersion >= protocol.MinServerVerUnrealizedPnL {
		evt.UnrealizedPnL = dec.FloatZero()
	}
	if md.serverVersion >= protocol.MinServerVerRealizedPnL {
		evt.RealizedPnL = dec.FloatZero()
	}

	send(md.ctx, md.ch.PnL, evt)
}

// handlePnLSingle mirrors decoder.py processPnLSingleMsg.
func (md *MessageDispatcher) handlePnLSingle(dec protocol.Decoder) {
	evt := event.PnL{
		Single:        true,
		ReqID:         dec.Int(),
		Position:      dec.Decimal(),
		DailyPnL:      dec.FloatZero(),
		UnrealizedPnL: math.MaxFloat64,
		RealizedPnL:   math.MaxFloat64,
		Timestamp:     time.Now(),
	}
	if md.serverVersion >= protocol.MinServerVerUnrealizedPnL {
		evt.UnrealizedPnL = dec.FloatZero()
	}
	if md.serverVersion >= protocol.MinServerVerRealizedPnL {
		evt.RealizedPnL = dec.FloatZero()
	}
	evt.Value = dec.FloatZero()

	send(md.ctx, md.ch.PnL, evt)
}

// handleMarketDepth mirrors decoder.py processMarketDepthMsg (L1 book
// updates keyed by row position).
func (md *MessageDispatcher) handleMarketDepth(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.Depth, event.MarketDepth{
		ReqID:     dec.Int(),
		Position:  dec.Int(),
		Operation: dec.Int(),
		Side:      dec.Int(),
		Price:     dec.Float(),
		Size:      dec.Decimal(),
		Timestamp: time.Now(),
	})
}

// handleMarketDepthL2 mirrors decoder.py processMarketDepthL2Msg. The
// isSmartDepth flag is present for server >= 146 (SMART_DEPTH).
func (md *MessageDispatcher) handleMarketDepthL2(dec protocol.Decoder) {
	_ = dec.Int() // version
	evt := event.MarketDepth{
		IsL2:      true,
		ReqID:     dec.Int(),
		Position:  dec.Int(),
		Timestamp: time.Now(),
	}
	evt.MarketMaker = dec.String()
	evt.Operation = dec.Int()
	evt.Side = dec.Int()
	evt.Price = dec.Float()
	evt.Size = dec.Decimal()
	if md.serverVersion >= protocol.MinServerVerSmartDepth {
		evt.IsSmartDepth = dec.Bool()
	}

	send(md.ctx, md.ch.Depth, evt)
}

// handleMktDepthExchanges mirrors decoder.py processMktDepthExchanges.
// The listingExch/serviceDataType/aggGroup fields are present for
// server >= 120 (SERVICE_DATA_TYPE).
func (md *MessageDispatcher) handleMktDepthExchanges(dec protocol.Decoder) {
	count := dec.Int()
	descriptions := make([]event.DepthMktDataDescription, 0, count)
	for i := 0; i < count; i++ {
		var desc event.DepthMktDataDescription
		desc.Exchange = dec.String()
		desc.SecType = dec.String()
		if md.serverVersion >= protocol.MinServerVerServiceDataType {
			desc.ListingExch = dec.String()
			desc.ServiceDataType = dec.String()
			desc.AggGroup = dec.IntUnset()
		} else {
			_ = dec.Bool() // legacy isL2 flag
		}
		descriptions = append(descriptions, desc)
	}

	send(md.ctx, md.ch.DepthExchanges, event.DepthExchanges{
		Descriptions: descriptions,
		Timestamp:    time.Now(),
	})
}

// handleReroute delivers rerouteMktDataReq/rerouteMktDepthReq as System
// events carrying the underlying contract to re-request directly.
func (md *MessageDispatcher) handleReroute(dec protocol.Decoder, typ event.SystemType) {
	send(md.ctx, md.ch.System, event.System{
		Type:      typ,
		ReqID:     dec.Int(),
		ConID:     dec.Int(),
		Exchange:  dec.String(),
		Message:   "re-request directly from the underlying's exchange",
		Timestamp: time.Now(),
	})
}

// handleTickByTick mirrors decoder.py processTickByTickMsg. The payload
// shape depends on the tick type: Last/AllLast carry price/size/attribs/
// exchange, BidAsk carries both sides, MidPoint carries one price.
func (md *MessageDispatcher) handleTickByTick(dec protocol.Decoder) {
	evt := event.TickByTick{
		ReqID:     dec.Int(),
		Type:      dec.Int(),
		Time:      time.Unix(dec.Int64(), 0),
		Timestamp: time.Now(),
	}

	switch evt.Type {
	case event.TickByTickLast, event.TickByTickAllLast:
		evt.Price = dec.Float()
		evt.Size = dec.Decimal()
		mask := dec.Int()
		evt.PastLimit = mask&1 != 0
		evt.Unreported = mask&2 != 0
		evt.Exchange = dec.String()
		evt.SpecialConditions = dec.String()

	case event.TickByTickBidAsk:
		evt.BidPrice = dec.Float()
		evt.AskPrice = dec.Float()
		evt.BidSize = dec.Decimal()
		evt.AskSize = dec.Decimal()
		mask := dec.Int()
		evt.BidPastLow = mask&1 != 0
		evt.AskPastHigh = mask&2 != 0

	case event.TickByTickMidPoint:
		evt.MidPoint = dec.Float()

	default:
		return // TickByTickNone: nothing to deliver.
	}

	send(md.ctx, md.ch.TickByTick, evt)
}

// handleHistoricalTicksMidPoint mirrors decoder.py processHistoricalTicks
// (whatToShow MIDPOINT). Each tick carries time, a skipped legacy field,
// price, and size.
func (md *MessageDispatcher) handleHistoricalTicksMidPoint(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	ticks := make([]event.HistoricalTick, 0, count)
	for i := 0; i < count; i++ {
		t := event.HistoricalTick{Time: time.Unix(dec.Int64(), 0)}
		_ = dec.String() // unused field, skipped "for consistency" upstream
		t.Price = dec.Float()
		t.Size = dec.Decimal()
		ticks = append(ticks, t)
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		MidPoint:  ticks,
		Done:      dec.Bool(),
		Timestamp: time.Now(),
	})
}

// handleHistoricalTicksBidAsk mirrors decoder.py
// processHistoricalTicksBidAsk.
func (md *MessageDispatcher) handleHistoricalTicksBidAsk(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	ticks := make([]event.HistoricalTickBidAsk, 0, count)
	for i := 0; i < count; i++ {
		t := event.HistoricalTickBidAsk{Time: time.Unix(dec.Int64(), 0)}
		mask := dec.Int()
		t.AskPastHigh = mask&1 != 0
		t.BidPastLow = mask&2 != 0
		t.BidPrice = dec.Float()
		t.AskPrice = dec.Float()
		t.BidSize = dec.Decimal()
		t.AskSize = dec.Decimal()
		ticks = append(ticks, t)
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		BidAsk:    ticks,
		Done:      dec.Bool(),
		Timestamp: time.Now(),
	})
}

// handleHistoricalTicksLast mirrors decoder.py processHistoricalTicksLast.
func (md *MessageDispatcher) handleHistoricalTicksLast(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	ticks := make([]event.HistoricalTickLast, 0, count)
	for i := 0; i < count; i++ {
		t := event.HistoricalTickLast{Time: time.Unix(dec.Int64(), 0)}
		mask := dec.Int()
		t.PastLimit = mask&1 != 0
		t.Unreported = mask&2 != 0
		t.Price = dec.Float()
		t.Size = dec.Decimal()
		t.Exchange = dec.String()
		t.SpecialConditions = dec.String()
		ticks = append(ticks, t)
	}

	send(md.ctx, md.ch.HistoricalTicks, event.HistoricalTicks{
		ReqID:     reqID,
		Last:      ticks,
		Done:      dec.Bool(),
		Timestamp: time.Now(),
	})
}

// handleSecDefOptParams mirrors decoder.py
// processSecurityDefinitionOptionParameterMsg: one exchange's option
// chain parameters.
func (md *MessageDispatcher) handleSecDefOptParams(dec protocol.Decoder) {
	evt := event.OptionChainParams{
		ReqID:           dec.Int(),
		Exchange:        dec.String(),
		UnderlyingConID: dec.Int(),
		TradingClass:    dec.String(),
		Multiplier:      dec.String(),
		Timestamp:       time.Now(),
	}

	expCount := dec.Int()
	evt.Expirations = make([]string, 0, expCount)
	for i := 0; i < expCount; i++ {
		evt.Expirations = append(evt.Expirations, dec.String())
	}

	strikeCount := dec.Int()
	evt.Strikes = make([]float64, 0, strikeCount)
	for i := 0; i < strikeCount; i++ {
		evt.Strikes = append(evt.Strikes, dec.Float())
	}

	send(md.ctx, md.ch.OptionChains, evt)
}

func (md *MessageDispatcher) handleSecDefOptParamsEnd(dec protocol.Decoder) {
	send(md.ctx, md.ch.OptionChains, event.OptionChainParams{
		ReqID:     dec.Int(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleHeadTimestamp(dec protocol.Decoder) {
	send(md.ctx, md.ch.HeadTimestamps, event.HeadTimestamp{
		ReqID:     dec.Int(),
		Time:      dec.String(),
		Timestamp: time.Now(),
	})
}

// handleHistogramData mirrors decoder.py processHistogramData.
func (md *MessageDispatcher) handleHistogramData(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	entries := make([]event.HistogramEntry, 0, count)
	for i := 0; i < count; i++ {
		entries = append(entries, event.HistogramEntry{
			Price: dec.Float(),
			Size:  dec.Decimal(),
		})
	}

	send(md.ctx, md.ch.Histograms, event.Histogram{
		ReqID:     reqID,
		Entries:   entries,
		Timestamp: time.Now(),
	})
}

// handleScannerData mirrors decoder.py processScannerDataMsg: one event
// per result row, then a final event with Done=true (the official
// scannerDataEnd callback).
func (md *MessageDispatcher) handleScannerData(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	count := dec.Int()

	for i := 0; i < count; i++ {
		send(md.ctx, md.ch.ScannerData, event.ScannerData{
			ReqID:                        reqID,
			Rank:                         dec.Int(),
			ConID:                        dec.Int(),
			Symbol:                       dec.String(),
			SecType:                      dec.String(),
			LastTradeDateOrContractMonth: dec.String(),
			Strike:                       dec.FloatZero(),
			Right:                        dec.String(),
			Exchange:                     dec.String(),
			Currency:                     dec.String(),
			LocalSymbol:                  dec.String(),
			MarketName:                   dec.String(),
			TradingClass:                 dec.String(),
			Distance:                     dec.String(),
			Benchmark:                    dec.String(),
			Projection:                   dec.String(),
			LegsStr:                      dec.String(),
			Timestamp:                    time.Now(),
		})
	}

	send(md.ctx, md.ch.ScannerData, event.ScannerData{
		ReqID:     reqID,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleScannerParameters mirrors decoder.py processScannerParametersMsg.
func (md *MessageDispatcher) handleScannerParameters(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.ScannerParams, event.ScannerParameters{
		XML:       dec.String(),
		Timestamp: time.Now(),
	})
}

// handlePositionMulti mirrors decoder.py processPositionMultiMsg: one
// position row from a ReqPositionsMulti subscription. Unlike
// positionMultiEnd, this message carries a leading version field.
func (md *MessageDispatcher) handlePositionMulti(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	account := dec.String()

	send(md.ctx, md.ch.PositionsMulti, event.PositionMulti{
		ReqID:                        reqID,
		Account:                      account,
		ConID:                        dec.Int(),
		Symbol:                       dec.String(),
		SecType:                      dec.String(),
		LastTradeDateOrContractMonth: dec.String(),
		Strike:                       dec.Float(),
		Right:                        dec.String(),
		Multiplier:                   dec.String(),
		Exchange:                     dec.String(),
		Currency:                     dec.String(),
		LocalSymbol:                  dec.String(),
		TradingClass:                 dec.String(),
		Position:                     dec.Decimal(),
		AvgCost:                      dec.Float(),
		ModelCode:                    dec.String(),
		Timestamp:                    time.Now(),
	})
}

// handlePositionMultiEnd mirrors EDecoder.cs PositionMultiEndEvent:
// version, then reqId. (The C# decoder is the authority here — Python's
// reflection-based dispatch obscures the version field.)
func (md *MessageDispatcher) handlePositionMultiEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.PositionsMulti, event.PositionMulti{
		ReqID:     dec.Int(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleAccountUpdateMulti mirrors EDecoder.cs AccountUpdateMultiEvent:
// version, reqId, account, modelCode, key, value, currency.
func (md *MessageDispatcher) handleAccountUpdateMulti(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.AccountMulti, event.AccountMulti{
		ReqID:     dec.Int(),
		Account:   dec.String(),
		ModelCode: dec.String(),
		Key:       dec.String(),
		Value:     dec.String(),
		Currency:  dec.String(),
		Timestamp: time.Now(),
	})
}

// handleAccountUpdateMultiEnd mirrors EDecoder.cs
// AccountUpdateMultiEndEvent: version, then reqId.
func (md *MessageDispatcher) handleAccountUpdateMultiEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.AccountMulti, event.AccountMulti{
		ReqID:     dec.Int(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleUserInfo mirrors decoder.py processUserInfo: no version field.
func (md *MessageDispatcher) handleUserInfo(dec protocol.Decoder) {
	reqID := dec.Int()
	whiteBrandingID := dec.String()

	send(md.ctx, md.ch.System, event.System{
		Type:      event.SystemTypeUserInfo,
		ReqID:     reqID,
		Message:   whiteBrandingID,
		Timestamp: time.Now(),
	})
}

// handleHistoricalSchedule mirrors decoder.py processHistoricalSchedule.
func (md *MessageDispatcher) handleHistoricalSchedule(dec protocol.Decoder) {
	evt := event.HistoricalSchedule{
		ReqID:         dec.Int(),
		StartDateTime: dec.String(),
		EndDateTime:   dec.String(),
		TimeZone:      dec.String(),
		Timestamp:     time.Now(),
	}

	count := dec.Int()
	evt.Sessions = make([]event.HistoricalSession, 0, count)
	for i := 0; i < count; i++ {
		evt.Sessions = append(evt.Sessions, event.HistoricalSession{
			StartDateTime: dec.String(),
			EndDateTime:   dec.String(),
			RefDate:       dec.String(),
		})
	}

	send(md.ctx, md.ch.Schedules, evt)
}

// handleAcctUpdateTime mirrors the official updateAccountTime callback,
// delivered as an Account event keyed "AccountTime".
func (md *MessageDispatcher) handleAcctUpdateTime(dec protocol.Decoder) {
	_ = dec.Int() // version
	timeStamp := dec.String()

	send(md.ctx, md.ch.Account, event.Account{
		Key:   "AccountTime",
		Value: timeStamp,
	})
}

func (md *MessageDispatcher) handleExecutionData(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	orderID := dec.Int()

	// Contract fields.
	conID := dec.Int()
	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // lastTradeDateOrContractMonth
	_ = dec.Float()  // strike
	_ = dec.String() // right
	_ = dec.String() // multiplier
	_ = dec.String() // exchange
	currency := dec.String()
	_ = dec.String() // localSymbol
	_ = dec.String() // tradingClass

	// Execution fields.
	execID := dec.String()
	execTimeStr := dec.String()
	account := dec.String()
	exchange := dec.String()
	side := dec.String()
	shares := dec.Decimal()
	price := dec.Float()
	permID := dec.Int()
	clientID := dec.Int()
	liquidation := dec.Int()
	cumQty := dec.Decimal()
	avgPrice := dec.Float()
	orderRef := dec.String()
	_ = dec.String() // evRule
	_ = dec.Float()  // evMultiplier
	_ = dec.String() // modelCode
	lastLiquidity := dec.Int()

	// PENDING_PRICE_REVISION (178): absent below this gate.
	var pendingPriceRevision bool
	if md.serverVersion >= protocol.MinServerVerPendingPriceRevision {
		pendingPriceRevision = dec.Bool()
	}

	// SUBMITTER (198): absent below this gate.
	var submitter string
	if md.serverVersion >= protocol.MinServerVerSubmitter {
		submitter = dec.String()
	}

	execTime, execTimeErr := parseExecTime(execTimeStr)
	if execTimeErr != nil {
		md.logger.Warn("execution time not fully parsed",
			"raw", execTimeStr, "exec_id", execID, "error", execTimeErr)
	}

	send(md.ctx, md.ch.Executions, event.Execution{
		ReqID:                reqID,
		OrderID:              orderID,
		ExecID:               execID,
		Time:                 execTime,
		Account:              account,
		Exchange:             exchange,
		Side:                 side,
		Shares:               shares,
		Price:                price,
		PermID:               permID,
		ClientID:             clientID,
		Liquidation:          liquidation,
		CumQty:               cumQty,
		AvgPrice:             avgPrice,
		OrderRef:             orderRef,
		LastLiquidity:        lastLiquidity,
		ConID:                conID,
		Symbol:               symbol,
		SecType:              secType,
		Currency:             currency,
		PendingPriceRevision: pendingPriceRevision,
		Submitter:            submitter,
	})
}

func (md *MessageDispatcher) handleExecDetailsEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	send(md.ctx, md.ch.Executions, event.Execution{
		ReqID: reqID, Done: true,
	})
}

// classifyOrderStatus maps an IB status string to an OrderType.
func classifyOrderStatus(status string) event.OrderType {
	switch status {
	case "Submitted", "PreSubmitted":
		return event.OrderTypeSubmitted
	case "Filled":
		return event.OrderTypeFilled
	case "Cancelled":
		return event.OrderTypeCancelled
	case "Inactive":
		return event.OrderTypeError
	default:
		return event.OrderTypeSubmitted
	}
}

// ---------------------------------------------------------------------------
// System handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleNextValidID(dec protocol.Decoder) {
	_ = dec.Int() // version
	orderID := dec.Int()

	md.logger.Debug("next valid ID received", "order_id", orderID)

	if md.cb.OnNextOrderID != nil {
		md.cb.OnNextOrderID(orderID)
	}

	send(md.ctx, md.ch.System, event.System{
		Type: event.SystemTypeReady, NextOrderID: orderID,
		Timestamp: time.Now(),
	})
}

// handleErrMsg mirrors decoder.py processErrorMsg. The leading VERSION
// field is present only below ERROR_TIME (194); advancedOrderRejectJson is
// present at/above ADVANCED_ORDER_REJECT (166, always satisfied at this
// repo's floor); errorTime (epoch millis) is present only at/above 194.
func (md *MessageDispatcher) handleErrMsg(dec protocol.Decoder) {
	if md.serverVersion < protocol.MinServerVerErrorTime {
		_ = dec.Int() // version
	}
	reqID := dec.Int()
	code := dec.Int()
	msg := dec.String()

	if md.serverVersion >= protocol.MinServerVerAdvancedOrderReject {
		_ = dec.String() // advancedOrderRejectJson
	}

	var errorTime time.Time
	if md.serverVersion >= protocol.MinServerVerErrorTime {
		errorTime = time.UnixMilli(dec.Int64())
	}

	severity := event.ClassifyError(code)

	md.logger.Log(context.Background(),
		severityToLevel(severity), "ib error",
		"req_id", reqID,
		"code", code,
		"message", msg,
		"severity", severity,
	)

	send(md.ctx, md.ch.Errors, event.IBError{
		ReqID: reqID, Code: code, Message: msg, Severity: severity,
		ErrorTime: errorTime,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleCurrentTime(dec protocol.Decoder) {
	_ = dec.Int() // version
	epoch := dec.Int64()

	send(md.ctx, md.ch.System, event.System{
		Type: event.SystemTypeServerTime, ServerTime: time.Unix(epoch, 0),
		Timestamp: time.Now(),
	})
}

// handleCurrentTimeInMillis mirrors decoder.py processCurrentTimeInMillis
// (IN 109, CURRENT_TIME_IN_MILLIS=197+ only). No leading version field.
func (md *MessageDispatcher) handleCurrentTimeInMillis(dec protocol.Decoder) {
	epochMillis := dec.Int64()

	send(md.ctx, md.ch.System, event.System{
		Type: event.SystemTypeServerTime, ServerTime: time.UnixMilli(epochMillis),
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleManagedAccounts(dec protocol.Decoder) {
	_ = dec.Int() // version
	raw := dec.String()

	md.logger.Debug("managed accounts", "accounts", raw)

	// Parse comma-separated list, trimming whitespace and empty entries.
	var accounts []string
	for _, a := range strings.Split(raw, ",") {
		a = strings.TrimSpace(a)
		if a != "" {
			accounts = append(accounts, a)
		}
	}

	if md.cb.OnManagedAccounts != nil {
		md.cb.OnManagedAccounts(accounts)
	}

	send(md.ctx, md.ch.System, event.System{
		Type: event.SystemTypeConnected, Message: raw,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleCommissionReport(dec protocol.Decoder) {
	_ = dec.Int() // version
	execID := dec.String()
	commission := dec.Float()
	currency := dec.String()
	realizedPNL := dec.Float()
	yield := dec.Float()
	yieldRedemptionDate := dec.Int()

	send(md.ctx, md.ch.Commissions, event.Commission{
		ExecID:              execID,
		Commission:          commission,
		Currency:            currency,
		RealizedPNL:         realizedPNL,
		Yield:               yield,
		YieldRedemptionDate: yieldRedemptionDate,
	})
}

// ---------------------------------------------------------------------------
// Historical / real-time bar handlers
// ---------------------------------------------------------------------------

// handleHistoricalData mirrors decoder.py processHistoricalDataMsg. Below
// HISTORICAL_DATA_END (196) the message itself carries startDate/endDate
// and the last bar is the completion signal (Done=true). At/above 196 those
// fields are dropped from this message and completion instead arrives as a
// separate historicalDataEnd message (IN 108); see handleHistoricalDataEnd.
func (md *MessageDispatcher) handleHistoricalData(dec protocol.Decoder) {
	reqID := dec.Int()
	if md.serverVersion < protocol.MinServerVerHistoricalDataEnd {
		_ = dec.String() // startDate
		_ = dec.String() // endDate
	}
	count := dec.Int()

	legacyDone := md.serverVersion < protocol.MinServerVerHistoricalDataEnd
	for i := 0; i < count; i++ {
		bar := event.Bar{
			ReqID: reqID,
			// Below 196, the last bar carries Done=true so the consumer
			// can release per-request resources. At/above 196, Done
			// arrives on the separate historicalDataEnd message instead.
			Done: legacyDone && i == count-1,
			OHLCV: event.OHLCV{
				Date: dec.String(), Open: dec.Float(), High: dec.Float(),
				Low: dec.Float(), Close: dec.Float(), Volume: dec.Decimal(),
				WAP: dec.Decimal(), Count: dec.Int(),
			},
		}
		send(md.ctx, md.ch.Bars, bar)
	}
	// count==0 below 196: IB returned no bars (e.g. no data available for
	// the symbol). Still emit Done so the consumer releases its per-request
	// resources. At/above 196, historicalDataEnd always arrives separately.
	if legacyDone && count == 0 {
		send(md.ctx, md.ch.Bars, event.Bar{ReqID: reqID, Done: true})
	}
}

// handleHistoricalDataEnd mirrors decoder.py processHistoricalDataEndMsg
// (IN 108, HISTORICAL_DATA_END=196+ only). Delivers the Done signal that,
// below 196, was carried by the last bar of handleHistoricalData instead.
func (md *MessageDispatcher) handleHistoricalDataEnd(dec protocol.Decoder) {
	reqID := dec.Int()
	_ = dec.String() // startDateStr
	_ = dec.String() // endDateStr

	send(md.ctx, md.ch.Bars, event.Bar{ReqID: reqID, Done: true})
}

// handleHistoricalDataUpdate delivers keepUpToDate bar updates. Note the
// official wire order differs from the snapshot message: the fields come
// as reqId, barCount, date, open, close, high, low, wap, volume
// (decoder.py processHistoricalDataUpdateMsg).
func (md *MessageDispatcher) handleHistoricalDataUpdate(dec protocol.Decoder) {
	reqID := dec.Int()
	barCount := dec.Int()
	date := dec.String()
	open := dec.Float()
	closePx := dec.Float()
	high := dec.Float()
	low := dec.Float()
	wap := dec.Decimal()
	volume := dec.Decimal()

	send(md.ctx, md.ch.Bars, event.Bar{
		ReqID: reqID,
		OHLCV: event.OHLCV{
			Date: date, Open: open, High: high, Low: low, Close: closePx,
			Volume: volume, WAP: wap, Count: barCount,
		},
	})
}

func (md *MessageDispatcher) handleRealTimeBars(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	send(md.ctx, md.ch.Bars, event.Bar{
		ReqID: reqID,
		OHLCV: event.OHLCV{
			Date: dec.String(), Open: dec.Float(), High: dec.Float(),
			Low: dec.Float(), Close: dec.Float(), Volume: dec.Decimal(),
			WAP: dec.Decimal(), Count: dec.Int(),
		},
	})
}

// ---------------------------------------------------------------------------
// Position / account handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handlePositionData(dec protocol.Decoder) {
	_ = dec.Int() // version
	account := dec.String()
	conID := dec.Int()
	symbol := dec.String()
	secType := dec.String()
	lastTradeDateOrContractMonth := dec.String()
	strike := dec.Float()
	right := dec.String()
	multiplier := dec.String()
	exchange := dec.String()
	currency := dec.String()
	localSymbol := dec.String()
	tradingClass := dec.String()
	quantity := dec.Decimal()
	avgCost := dec.Float()

	send(md.ctx, md.ch.Positions,
		event.Position{
			Account:                      account,
			ConID:                        conID,
			Symbol:                       symbol,
			SecType:                      secType,
			Exchange:                     exchange,
			Currency:                     currency,
			Quantity:                     quantity,
			AvgCost:                      avgCost,
			LastTradeDateOrContractMonth: lastTradeDateOrContractMonth,
			Strike:                       strike,
			Right:                        right,
			Multiplier:                   multiplier,
			LocalSymbol:                  localSymbol,
			TradingClass:                 tradingClass,
			Done:                         false,
		})
}

func (md *MessageDispatcher) handlePositionEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.Positions, event.Position{Done: true})
}

func (md *MessageDispatcher) handleAccountValue(dec protocol.Decoder) {
	_ = dec.Int() // version
	key := dec.String()
	value := dec.String()
	currency := dec.String()
	account := dec.String()

	send(md.ctx, md.ch.Account, event.Account{
		Key: key, Value: value, Currency: currency, Account: account,
	})
}

func (md *MessageDispatcher) handlePortfolioValue(dec protocol.Decoder) {
	_ = dec.Int() // version

	// Contract fields.
	conID := dec.Int()
	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // lastTradeDateOrContractMonth
	_ = dec.Float()  // strike
	_ = dec.String() // right
	_ = dec.String() // multiplier
	_ = dec.String() // primaryExchange
	currency := dec.String()
	_ = dec.String() // localSymbol
	_ = dec.String() // tradingClass

	// Portfolio fields.
	quantity := dec.Decimal()
	marketPrice := dec.Float()
	marketValue := dec.Float()
	avgCost := dec.Float()
	unrealizedPNL := dec.Float()
	realizedPNL := dec.Float()
	account := dec.String()

	send(md.ctx, md.ch.Portfolio, event.Portfolio{
		Account:       account,
		ConID:         conID,
		Symbol:        symbol,
		SecType:       secType,
		Exchange:      "",
		Currency:      currency,
		Quantity:      quantity,
		MarketPrice:   marketPrice,
		MarketValue:   marketValue,
		AvgCost:       avgCost,
		UnrealizedPNL: unrealizedPNL,
		RealizedPNL:   realizedPNL,
	})
}

func (md *MessageDispatcher) handleAccountSummary(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	account := dec.String()
	tag := dec.String()
	value := dec.String()
	currency := dec.String()

	send(md.ctx, md.ch.AccountSummary, event.AccountSummary{
		ReqID:    reqID,
		Account:  account,
		Tag:      tag,
		Value:    value,
		Currency: currency,
	})
}

func (md *MessageDispatcher) handleAccountSummaryEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	send(md.ctx, md.ch.AccountSummary, event.AccountSummary{
		ReqID: reqID, Done: true,
	})
}

// ---------------------------------------------------------------------------
// Contract data handler
// ---------------------------------------------------------------------------

// handleContractData mirrors decoder.py processContractDataMsg. For
// server >= SIZE_RULES (164) the message has no leading VERSION field and
// version is implicitly 8 (the highest defined); older servers prepend an
// explicit VERSION int. Fields IBGO doesn't surface on event.ContractDetails
// are still read (named, discarded) to keep every later field correctly
// aligned — several gates in [177,200] change the message's field count.
func (md *MessageDispatcher) handleContractData(dec protocol.Decoder) {
	version := 8
	if md.serverVersion < protocol.MinServerVerSizeRules {
		version = dec.Int()
	}
	reqID := -1
	if version >= 3 {
		reqID = dec.Int()
	}

	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // lastTradeDateOrContractMonth (readLastTradeDate)

	// LAST_TRADE_DATE (182).
	var lastTradeDate string
	if md.serverVersion >= protocol.MinServerVerLastTradeDate {
		lastTradeDate = dec.String()
	}

	_ = dec.Float()  // strike
	_ = dec.String() // right
	exchange := dec.String()
	currency := dec.String()
	localSymbol := dec.String()
	marketName := dec.String()
	tradingClass := dec.String()
	conID := dec.Int()
	minTick := dec.Float()
	if md.serverVersion >= protocol.MinServerVerMdSizeMultiplier && md.serverVersion < protocol.MinServerVerSizeRules {
		_ = dec.Int() // mdSizeMultiplier, unused
	}
	_ = dec.String() // multiplier
	orderTypes := dec.String()
	validExchanges := dec.String()
	_ = dec.Int() // priceMagnifier (ver 2 field)
	if version >= 4 {
		_ = dec.Int() // underConId
	}
	var longName string
	if version >= 5 {
		longName = dec.String()
		_ = dec.String() // primaryExchange
	}
	var timeZoneID, tradingHours, liquidHours string
	if version >= 6 {
		_ = dec.String() // contractMonth
		_ = dec.String() // industry
		_ = dec.String() // category
		_ = dec.String() // subcategory
		timeZoneID = dec.String()
		tradingHours = dec.String()
		liquidHours = dec.String()
	}
	if version >= 8 {
		_ = dec.String() // evRule
		_ = dec.Int()    // evMultiplier
	}
	if version >= 7 {
		secIDCount := dec.Int()
		for i := 0; i < secIDCount; i++ {
			_ = dec.String() // secIdList tag
			_ = dec.String() // secIdList value
		}
	}

	if md.serverVersion >= protocol.MinServerVerAggGroup {
		_ = dec.Int() // aggGroup
	}

	if md.serverVersion >= protocol.MinServerVerUnderlyingInfo {
		_ = dec.String() // underSymbol
		_ = dec.String() // underSecType
	}

	if md.serverVersion >= protocol.MinServerVerMarketRules {
		_ = dec.String() // marketRuleIds
	}

	if md.serverVersion >= protocol.MinServerVerRealExpirationDate {
		_ = dec.String() // realExpirationDate
	}

	if md.serverVersion >= protocol.MinServerVerStockType {
		_ = dec.String() // stockType
	}

	if md.serverVersion >= protocol.MinServerVerFractionalSizeSupport && md.serverVersion < protocol.MinServerVerSizeRules {
		_ = dec.Decimal() // sizeMinTick, unused
	}

	if md.serverVersion >= protocol.MinServerVerSizeRules {
		_ = dec.Decimal() // minSize
		_ = dec.Decimal() // sizeIncrement
		_ = dec.Decimal() // suggestedSizeIncrement
	}

	// FUND_DATA_FIELDS (179): present only when secType == "FUND".
	if md.serverVersion >= protocol.MinServerVerFundDataFields && secType == "FUND" {
		_ = dec.String() // fundName
		_ = dec.String() // fundFamily
		_ = dec.String() // fundType
		_ = dec.String() // fundFrontLoad
		_ = dec.String() // fundBackLoad
		_ = dec.String() // fundBackLoadTimeInterval
		_ = dec.String() // fundManagementFee
		_ = dec.Bool()   // fundClosed
		_ = dec.Bool()   // fundClosedForNewInvestors
		_ = dec.Bool()   // fundClosedForNewMoney
		_ = dec.String() // fundNotifyAmount
		_ = dec.String() // fundMinimumInitialPurchase
		_ = dec.String() // fundSubsequentMinimumPurchase
		_ = dec.String() // fundBlueSkyStates
		_ = dec.String() // fundBlueSkyTerritories
		_ = dec.String() // fundDistributionPolicyIndicator
		_ = dec.String() // fundAssetType
	}

	// INELIGIBILITY_REASONS (186).
	if md.serverVersion >= protocol.MinServerVerIneligibilityReasons {
		count := dec.Int()
		for i := 0; i < count; i++ {
			_ = dec.String() // ineligibilityReason id
			_ = dec.String() // ineligibilityReason description
		}
	}

	send(md.ctx, md.ch.Contracts, event.ContractDetails{
		ReqID: reqID, Symbol: symbol, SecType: secType,
		Exchange: exchange, Currency: currency, LocalSymbol: localSymbol,
		TradingClass: tradingClass, ConID: conID, MinTick: minTick,
		MarketName: marketName, LongName: longName, OrderTypes: orderTypes,
		ValidExchanges: validExchanges, TimeZoneID: timeZoneID,
		TradingHours: tradingHours, LiquidHours: liquidHours,
		LastTradeDate: lastTradeDate,
	})
}

// ---------------------------------------------------------------------------
// Fundamental data handler
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleFundamentalData(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.FundamentalData, event.FundamentalData{
		ReqID:     dec.Int(),
		Data:      dec.String(),
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleContractDataEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	send(md.ctx, md.ch.Contracts, event.ContractDetails{
		ReqID: reqID, Done: true,
	})
}

func (md *MessageDispatcher) handleOpenOrderEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.Orders, event.Order{
		Done:      true,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleAcctDownloadEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	account := dec.String()
	send(md.ctx, md.ch.Account, event.Account{
		Account: account, Done: true,
	})
}

// ---------------------------------------------------------------------------
// News handlers
// ---------------------------------------------------------------------------

// handleNewsBulletin mirrors EDecoder.cs NewsBulletinsEvent: version,
// msgId, msgType, message, originatingExch. Python dispatches this message
// via reflection (HandleInfo(wrap=EWrapper.updateNewsBulletin)), which maps
// exactly len(wrapperParams) fields onto updateNewsBulletin's 4 parameters
// and so never accounts for a leading version field — the C# decoder is the
// authority here, and it reads one unconditionally.
func (md *MessageDispatcher) handleNewsBulletin(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.NewsBulletins, event.NewsBulletin{
		MsgID:      dec.Int(),
		MsgType:    dec.Int(),
		Message:    dec.String(),
		OriginExch: dec.String(),
		Timestamp:  time.Now(),
	})
}

// handleNewsProviders mirrors decoder.py processNewsProviders: no version
// field, a count, then code/name pairs.
func (md *MessageDispatcher) handleNewsProviders(dec protocol.Decoder) {
	count := dec.Int()
	providers := make([]event.NewsProvider, 0, count)
	for i := 0; i < count; i++ {
		providers = append(providers, event.NewsProvider{
			Code: dec.String(),
			Name: dec.String(),
		})
	}

	send(md.ctx, md.ch.NewsProviders, event.NewsProviders{
		Providers: providers,
		Timestamp: time.Now(),
	})
}

// handleNewsArticle mirrors decoder.py processNewsArticle: no version
// field.
func (md *MessageDispatcher) handleNewsArticle(dec protocol.Decoder) {
	send(md.ctx, md.ch.NewsArticles, event.NewsArticle{
		ReqID:       dec.Int(),
		ArticleType: dec.Int(),
		ArticleText: dec.String(),
		Timestamp:   time.Now(),
	})
}

// handleHistoricalNews mirrors decoder.py processHistoricalNews: no
// version field. One event per headline row.
func (md *MessageDispatcher) handleHistoricalNews(dec protocol.Decoder) {
	send(md.ctx, md.ch.HistoricalNews, event.HistoricalNews{
		ReqID:        dec.Int(),
		Time:         dec.String(),
		ProviderCode: dec.String(),
		ArticleID:    dec.String(),
		Headline:     dec.String(),
		Timestamp:    time.Now(),
	})
}

// handleHistoricalNewsEnd mirrors decoder.py processHistoricalNewsEnd: no
// version field. Terminal event of a ReqHistoricalNews request; hasMore
// reports whether more results exist beyond totalResults.
func (md *MessageDispatcher) handleHistoricalNewsEnd(dec protocol.Decoder) {
	send(md.ctx, md.ch.HistoricalNews, event.HistoricalNews{
		ReqID:     dec.Int(),
		HasMore:   dec.Bool(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleTickNews mirrors decoder.py processTickNews: no version field.
// TimeStamp is the article's epoch time in milliseconds.
func (md *MessageDispatcher) handleTickNews(dec protocol.Decoder) {
	send(md.ctx, md.ch.TickNews, event.TickNews{
		ReqID:        dec.Int(),
		TimeStamp:    dec.Int64(),
		ProviderCode: dec.String(),
		ArticleID:    dec.String(),
		Headline:     dec.String(),
		ExtraData:    dec.String(),
		Timestamp:    time.Now(),
	})
}

// handleWshMetaData mirrors decoder.py processWshMetaDataMsg: no version
// field.
func (md *MessageDispatcher) handleWshMetaData(dec protocol.Decoder) {
	send(md.ctx, md.ch.Wsh, event.Wsh{
		ReqID:     dec.Int(),
		IsEvent:   false,
		DataJSON:  dec.String(),
		Timestamp: time.Now(),
	})
}

// handleWshEventData mirrors decoder.py processWshEventDataMsg: no version
// field.
func (md *MessageDispatcher) handleWshEventData(dec protocol.Decoder) {
	send(md.ctx, md.ch.Wsh, event.Wsh{
		ReqID:     dec.Int(),
		IsEvent:   true,
		DataJSON:  dec.String(),
		Timestamp: time.Now(),
	})
}

// ---------------------------------------------------------------------------
// Financial Advisor (FA) handlers
// ---------------------------------------------------------------------------

// handleReceiveFA mirrors EDecoder.cs ReceiveFAEvent: version, faDataType,
// xml. Python dispatches this message via reflection
// (HandleInfo(wrap=EWrapper.receiveFA)), which maps exactly len(wrapperParams)
// fields onto receiveFA's 2 parameters (faData, cxml) and so never accounts
// for a leading version field — the C# decoder is the authority here, and
// it reads one unconditionally.
func (md *MessageDispatcher) handleReceiveFA(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.FA, event.FA{
		DataType:  dec.Int(),
		XML:       dec.String(),
		Timestamp: time.Now(),
	})
}

// handleReplaceFAEnd mirrors decoder.py processReplaceFAEndMsg /
// EDecoder.cs ReplaceFAEndEvent: reqId, text. No version field.
func (md *MessageDispatcher) handleReplaceFAEnd(dec protocol.Decoder) {
	send(md.ctx, md.ch.FA, event.FA{
		ReqID:     dec.Int(),
		Text:      dec.String(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// ---------------------------------------------------------------------------
// Reference data handlers
// ---------------------------------------------------------------------------

// handleSoftDollarTiers mirrors decoder.py processSoftDollarTiersMsg /
// EDecoder.cs SoftDollarTiersEvent: reqId, count, per tier (name, val,
// displayName). No version field.
func (md *MessageDispatcher) handleSoftDollarTiers(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	tiers := make([]order.SoftDollarTier, 0, count)
	for i := 0; i < count; i++ {
		tiers = append(tiers, order.SoftDollarTier{
			Name:        dec.String(),
			Value:       dec.String(),
			DisplayName: dec.String(),
		})
	}

	send(md.ctx, md.ch.SoftDollarTiers, event.SoftDollarTiers{
		ReqID:     reqID,
		Tiers:     tiers,
		Timestamp: time.Now(),
	})
}

// handleFamilyCodes mirrors decoder.py processFamilyCodesMsg /
// EDecoder.cs FamilyCodesEvent: count, per code (accountID,
// familyCodeStr). No version field.
func (md *MessageDispatcher) handleFamilyCodes(dec protocol.Decoder) {
	count := dec.Int()

	codes := make([]event.FamilyCode, 0, count)
	for i := 0; i < count; i++ {
		codes = append(codes, event.FamilyCode{
			AccountID:  dec.String(),
			FamilyCode: dec.String(),
		})
	}

	send(md.ctx, md.ch.FamilyCodes, event.FamilyCodes{
		Codes:     codes,
		Timestamp: time.Now(),
	})
}

// handleSmartComponents mirrors decoder.py processSmartComponents /
// EDecoder.cs SmartComponentsEvent: reqId, count, per component
// (bitNumber, exchange, exchangeLetter). No version field.
func (md *MessageDispatcher) handleSmartComponents(dec protocol.Decoder) {
	reqID := dec.Int()
	count := dec.Int()

	components := make([]event.SmartComponent, 0, count)
	for i := 0; i < count; i++ {
		components = append(components, event.SmartComponent{
			BitNumber:      dec.Int(),
			Exchange:       dec.String(),
			ExchangeLetter: dec.String(),
		})
	}

	send(md.ctx, md.ch.SmartComponents, event.SmartComponents{
		ReqID:      reqID,
		Components: components,
		Timestamp:  time.Now(),
	})
}

// handleMarketRule mirrors decoder.py processMarketRuleMsg / EDecoder.cs
// MarketRuleEvent: marketRuleId, count, per increment (lowEdge, increment).
// No version field.
func (md *MessageDispatcher) handleMarketRule(dec protocol.Decoder) {
	ruleID := dec.Int()
	count := dec.Int()

	increments := make([]event.PriceIncrement, 0, count)
	for i := 0; i < count; i++ {
		increments = append(increments, event.PriceIncrement{
			LowEdge:   dec.Float(),
			Increment: dec.Float(),
		})
	}

	send(md.ctx, md.ch.MarketRules, event.MarketRule{
		RuleID:     ruleID,
		Increments: increments,
		Timestamp:  time.Now(),
	})
}

// ---------------------------------------------------------------------------
// Display group handlers
// ---------------------------------------------------------------------------

// handleDisplayGroupList mirrors EDecoder.cs DisplayGroupListEvent: version,
// reqId, groups. Python dispatches this message via reflection
// (HandleInfo(wrap=EWrapper.displayGroupList)), which maps exactly
// len(wrapperParams) fields onto displayGroupList's 2 parameters and so
// never accounts for a leading version field — the C# decoder is the
// authority here, and it reads one unconditionally.
func (md *MessageDispatcher) handleDisplayGroupList(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.DisplayGroups, event.DisplayGroup{
		ReqID:     dec.Int(),
		Groups:    dec.String(),
		Timestamp: time.Now(),
	})
}

// handleDisplayGroupUpdated mirrors EDecoder.cs DisplayGroupUpdatedEvent:
// version, reqId, contractInfo. Same reflection-hides-the-version-field
// situation as handleDisplayGroupList.
func (md *MessageDispatcher) handleDisplayGroupUpdated(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.DisplayGroups, event.DisplayGroup{
		ReqID:        dec.Int(),
		ContractInfo: dec.String(),
		Updated:      true,
		Timestamp:    time.Now(),
	})
}

// ---------------------------------------------------------------------------
// Verify/auth handlers
// ---------------------------------------------------------------------------

// handleVerifyMessageAPI mirrors EDecoder.cs VerifyMessageApiEvent: version,
// apiData. Python dispatches this message via reflection
// (HandleInfo(wrap=EWrapper.verifyMessageAPI)), which maps exactly
// len(wrapperParams) fields onto verifyMessageAPI's 1 parameter and so
// never accounts for a leading version field — the C# decoder is the
// authority here, and it reads one unconditionally.
func (md *MessageDispatcher) handleVerifyMessageAPI(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.Verify, event.Verify{
		ApiData:   dec.String(),
		Timestamp: time.Now(),
	})
}

// handleVerifyCompleted mirrors EDecoder.cs VerifyCompletedEvent: version,
// isSuccessful, errorText. isSuccessful travels as a string field compared
// case-insensitively to "true" (not the usual "0"/"1" int-as-bool
// encoding), matching EDecoder.cs's
// string.Equals(ReadString(), "true", OrdinalIgnoreCase). Same
// reflection-hides-the-version-field situation as handleVerifyMessageAPI.
func (md *MessageDispatcher) handleVerifyCompleted(dec protocol.Decoder) {
	_ = dec.Int() // version
	isSuccessful := strings.EqualFold(dec.String(), "true")
	send(md.ctx, md.ch.Verify, event.Verify{
		Completed:  true,
		Successful: isSuccessful,
		ErrorText:  dec.String(),
		Timestamp:  time.Now(),
	})
}

// handleVerifyAndAuthMessageAPI mirrors EDecoder.cs
// VerifyAndAuthMessageApiEvent: version, apiData, xyzChallenge. Same
// reflection-hides-the-version-field situation as handleVerifyMessageAPI.
func (md *MessageDispatcher) handleVerifyAndAuthMessageAPI(dec protocol.Decoder) {
	_ = dec.Int() // version
	send(md.ctx, md.ch.Verify, event.Verify{
		ApiData:   dec.String(),
		Challenge: dec.String(),
		Auth:      true,
		Timestamp: time.Now(),
	})
}

// handleVerifyAndAuthCompleted mirrors EDecoder.cs
// VerifyAndAuthCompletedEvent: version, isSuccessful, errorText. Same
// string-compared-to-"true" isSuccessful encoding as handleVerifyCompleted.
func (md *MessageDispatcher) handleVerifyAndAuthCompleted(dec protocol.Decoder) {
	_ = dec.Int() // version
	isSuccessful := strings.EqualFold(dec.String(), "true")
	send(md.ctx, md.ch.Verify, event.Verify{
		Auth:       true,
		Completed:  true,
		Successful: isSuccessful,
		ErrorText:  dec.String(),
		Timestamp:  time.Now(),
	})
}

// ---------------------------------------------------------------------------
// Small decoders
// ---------------------------------------------------------------------------

// handleTickEFP mirrors EDecoder.cs TickEFPEvent: version, reqId, tickType,
// basisPoints, formattedBasisPoints, impliedFuturesPrice, holdDays,
// futureLastTradeDate, dividendImpact, dividendsToLastTradeDate. Python
// dispatches this message via reflection (HandleInfo(wrap=EWrapper.tickEFP)),
// which maps exactly len(wrapperParams) fields onto tickEFP's 9 parameters
// and so never accounts for a leading version field — the C# decoder is the
// authority here, and it reads one unconditionally.
func (md *MessageDispatcher) handleTickEFP(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()

	efp := event.TickEFP{
		BasisPoints:              dec.Float(),
		FormattedBasisPoints:     dec.String(),
		ImpliedFuturesPrice:      dec.Float(),
		HoldDays:                 dec.Int(),
		FutureLastTradeDate:      dec.String(),
		DividendImpact:           dec.Float(),
		DividendsToLastTradeDate: dec.Float(),
	}

	send(md.ctx, md.ch.Ticks, event.Tick{
		ReqID:     reqID,
		TickType:  tickType,
		EFP:       &efp,
		Timestamp: time.Now(),
	})
}

// handleDeltaNeutralValidation mirrors decoder.py
// processDeltaNeutralValidationMsg / EDecoder.cs
// DeltaNeutralValidationEvent: version, reqId, conId, delta, price. This is
// a proc= dispatch (not reflection-based), and both the Python and C#
// decoders agree it reads a leading version field.
func (md *MessageDispatcher) handleDeltaNeutralValidation(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	conID := dec.Int()
	delta := dec.Float()
	price := dec.Float()

	send(md.ctx, md.ch.System, event.System{
		Type:      event.SystemTypeDeltaNeutralValidation,
		ReqID:     reqID,
		ConID:     conID,
		Message:   fmt.Sprintf("delta=%g price=%g", delta, price),
		Timestamp: time.Now(),
	})
}

// handleBondContractData mirrors decoder.py processBondContractDataMsg /
// EDecoder.cs BondContractDetailsEvent field-by-field, in exact wire order.
// Only the subset of fields event.ContractDetails carries is populated;
// bond-specific fields (cusip, coupon, ratings, ...) are read and
// discarded to keep the decoder positioned correctly.
//
// Version handling: a leading version int is present on the wire only for
// server < SIZE_RULES (164); for server >= 164 the version is implicitly
// 6 (the highest defined) and is not read from the wire. reqId is present
// only for version >= 3, which always holds for server >= 164 and is the
// overwhelmingly common case below it too.
func (md *MessageDispatcher) handleBondContractData(dec protocol.Decoder) {
	version := 6
	if md.serverVersion < protocol.MinServerVerSizeRules {
		version = dec.Int()
	}
	reqID := -1
	if version >= 3 {
		reqID = dec.Int()
	}

	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // cusip
	_ = dec.Float()  // coupon
	_ = dec.String() // lastTradeDateOrContractMonth (readLastTradeDate)
	_ = dec.String() // issueDate
	_ = dec.String() // ratings
	_ = dec.String() // bondType
	_ = dec.String() // couponType
	_ = dec.Bool()   // convertible
	_ = dec.Bool()   // callable
	_ = dec.Bool()   // putable
	_ = dec.String() // descAppend
	exchange := dec.String()
	currency := dec.String()
	marketName := dec.String()
	tradingClass := dec.String()
	conID := dec.Int()
	minTick := dec.Float()
	if md.serverVersion >= protocol.MinServerVerMdSizeMultiplier && md.serverVersion < protocol.MinServerVerSizeRules {
		_ = dec.Int() // mdSizeMultiplier, unused
	}
	orderTypes := dec.String()
	validExchanges := dec.String()
	if version >= 2 {
		_ = dec.String() // nextOptionDate
		_ = dec.String() // nextOptionType
		_ = dec.Bool()   // nextOptionPartial
		_ = dec.String() // notes
	}
	var longName string
	if version >= 4 {
		longName = dec.String()
	}
	var timeZoneID, tradingHours, liquidHours string
	if md.serverVersion >= protocol.MinServerVerBondTradingHours {
		timeZoneID = dec.String()
		tradingHours = dec.String()
		liquidHours = dec.String()
	}
	if version >= 6 {
		_ = dec.String() // evRule
		_ = dec.Float()  // evMultiplier
	}
	if version >= 5 {
		secIDCount := dec.Int()
		for i := 0; i < secIDCount; i++ {
			_ = dec.String() // secIdList tag
			_ = dec.String() // secIdList value
		}
	}
	if md.serverVersion >= protocol.MinServerVerAggGroup {
		_ = dec.Int() // aggGroup
	}
	if md.serverVersion >= protocol.MinServerVerMarketRules {
		_ = dec.String() // marketRuleIds
	}
	if md.serverVersion >= protocol.MinServerVerSizeRules {
		_ = dec.Decimal() // minSize
		_ = dec.Decimal() // sizeIncrement
		_ = dec.Decimal() // suggestedSizeIncrement
	}

	send(md.ctx, md.ch.Contracts, event.ContractDetails{
		ReqID: reqID, Symbol: symbol, SecType: secType,
		Exchange: exchange, Currency: currency,
		TradingClass: tradingClass, ConID: conID, MinTick: minTick,
		MarketName: marketName, LongName: longName, OrderTypes: orderTypes,
		ValidExchanges: validExchanges, TimeZoneID: timeZoneID,
		TradingHours: tradingHours, LiquidHours: liquidHours,
	})
}

// ---------------------------------------------------------------------------
// Channel emit helper
// ---------------------------------------------------------------------------

// send delivers an event to a channel, blocking until the consumer
// accepts it or ctx is cancelled. Delivery is lossless: the unbounded
// queue between the socket reader and the dispatcher absorbs bursts, so
// blocking here never backpressures the socket — it only paces this
// dispatcher, exactly like the official clients' single callback thread.
// A send is abandoned only on shutdown.
func send[T any](ctx context.Context, ch chan<- T, evt T) {
	select {
	case ch <- evt:
	case <-ctx.Done():
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func severityToLevel(s event.ErrorSeverity) slog.Level {
	switch s {
	case event.ErrorSeverityInfo:
		return slog.LevelInfo
	case event.ErrorSeverityWarning:
		return slog.LevelWarn
	case event.ErrorSeverityError, event.ErrorSeveritySystem:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
