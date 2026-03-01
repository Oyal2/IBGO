// Package dispatcher decodes raw TWS messages and routes them
// to the appropriate typed event channels.
//
// The dispatcher runs as a single goroutine owned by the client.
// Because it is single-threaded, no locks are needed inside the
// routing logic — the only synchronization is the channels themselves.
package dispatcher

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// Channels holds all typed event channels that the dispatcher writes to.
// These are send-only from the dispatcher's perspective.
type Channels struct {
	Ticks          chan<- event.Tick
	Orders         chan<- event.Order
	Bars           chan<- event.Bar
	Errors         chan<- event.IBError
	Positions      chan<- event.Position
	Account        chan<- event.Account
	System         chan<- event.System
	Contracts      chan<- event.ContractDetails
	Portfolio      chan<- event.Portfolio
	Executions     chan<- event.Execution
	Commissions    chan<- event.Commission
	AccountSummary chan<- event.AccountSummary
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
	ch            Channels
	serverVersion int
	logger        *slog.Logger
	cb            Callbacks
}

// NewMessageDispatcher creates a MessageDispatcher that writes events to the provided channels.
func NewMessageDispatcher(ch Channels, serverVersion int, logger *slog.Logger, cb Callbacks) *MessageDispatcher {
	return &MessageDispatcher{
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
	dec := protocol.NewDecoder(data)
	msgType := dec.Int()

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
	default:
		md.logger.Debug("unhandled message type",
			"msg_type", msgType,
			"remaining_fields", dec.Remaining(),
		)
	}
}

// ---------------------------------------------------------------------------
// Market data handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleTickPrice(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	price := dec.Float()
	size := dec.Float()

	trySend(md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Price: price, Size: size,
		Timestamp: time.Now(),
	}, md.logger, "ticks")
}

func (md *MessageDispatcher) handleTickSize(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	size := dec.Float()

	trySend(md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Size: size,
		Timestamp: time.Now(),
	}, md.logger, "ticks")
}

func (md *MessageDispatcher) handleTickString(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	value := dec.String()

	trySend(md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Value: value,
		Timestamp: time.Now(),
	}, md.logger, "ticks")
}

func (md *MessageDispatcher) handleTickGeneric(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	tickType := dec.Int()
	value := dec.Float()

	trySend(md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: tickType, Price: value,
		Timestamp: time.Now(),
	}, md.logger, "ticks")
}

func (md *MessageDispatcher) handleTickSnapshotEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	trySend(md.ch.Ticks, event.Tick{
		ReqID: reqID, TickType: -1, // Sentinel: snapshot complete.
		Timestamp: time.Now(),
	}, md.logger, "ticks")
}

func (md *MessageDispatcher) handleMarketDataType(dec protocol.Decoder) {
	reqID := dec.Int()
	marketDataType := dec.Int()

	md.logger.Debug("market data type",
		"req_id", reqID,
		"market_data_type", marketDataType,
	)

	trySend(md.ch.System, event.System{
		Type:           event.SystemTypeMarketDataType,
		ReqID:          reqID,
		MarketDataType: marketDataType,
		Timestamp:      time.Now(),
	}, md.logger, "system")
}

// ---------------------------------------------------------------------------
// Order handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleOrderStatus(dec protocol.Decoder) {
	// v9.72+: no version field for orderStatus.
	orderID := dec.Int()
	status := dec.String()
	filled := dec.Float()
	remaining := dec.Float()
	avgFillPrice := dec.Float()
	permID := dec.Int()
	_ = dec.Int() // parentID
	lastFillPrice := dec.Float()
	clientID := dec.Int()
	whyHeld := dec.String()

	trySend(md.ch.Orders, event.Order{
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
	}, md.logger, "orders")
}

func (md *MessageDispatcher) handleOpenOrder(dec protocol.Decoder) {
	orderID := dec.Int()
	// Full openOrder parsing is complex (~80 fields depending on server version).
	// Phase 1 emits a minimal event. Full parsing comes in phase 2.
	trySend(md.ch.Orders, event.Order{
		Type: event.OrderTypeOpened, OrderID: orderID,
		Timestamp: time.Now(),
	}, md.logger, "orders")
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
	shares := dec.Float()
	price := dec.Float()
	permID := dec.Int()
	clientID := dec.Int()
	liquidation := dec.Int()
	cumQty := dec.Float()
	avgPrice := dec.Float()
	orderRef := dec.String()
	_ = dec.String() // evRule
	_ = dec.Float()  // evMultiplier
	_ = dec.String() // modelCode
	lastLiquidity := dec.Int()
	_ = dec.Int() // pendingPriceRevision

	execTime, _ := time.Parse("20060102-15:04:05", execTimeStr)

	trySend(md.ch.Executions, event.Execution{
		ReqID:         reqID,
		OrderID:       orderID,
		ExecID:        execID,
		Time:          execTime,
		Account:       account,
		Exchange:      exchange,
		Side:          side,
		Shares:        shares,
		Price:         price,
		PermID:        permID,
		ClientID:      clientID,
		Liquidation:   liquidation,
		CumQty:        cumQty,
		AvgPrice:      avgPrice,
		OrderRef:      orderRef,
		LastLiquidity: lastLiquidity,
		ConID:         conID,
		Symbol:        symbol,
		SecType:       secType,
		Currency:      currency,
	}, md.logger, "executions")
}

func (md *MessageDispatcher) handleExecDetailsEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	mustSend(md.ch.Executions, event.Execution{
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

	trySend(md.ch.System, event.System{
		Type: event.SystemTypeReady, NextOrderID: orderID,
		Timestamp: time.Now(),
	}, md.logger, "system")
}

func (md *MessageDispatcher) handleErrMsg(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	code := dec.Int()
	msg := dec.String()

	severity := event.ClassifyError(code)

	md.logger.Log(context.Background(),
		severityToLevel(severity), "ib error",
		"req_id", reqID,
		"code", code,
		"message", msg,
		"severity", severity,
	)

	trySend(md.ch.Errors, event.IBError{
		ReqID: reqID, Code: code, Message: msg, Severity: severity,
		Timestamp: time.Now(),
	}, md.logger, "errors")
}

func (md *MessageDispatcher) handleCurrentTime(dec protocol.Decoder) {
	_ = dec.Int() // version
	epoch := dec.Int64()

	trySend(md.ch.System, event.System{
		Type: event.SystemTypeServerTime, ServerTime: time.Unix(epoch, 0),
		Timestamp: time.Now(),
	}, md.logger, "system")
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

	trySend(md.ch.System, event.System{
		Type: event.SystemTypeConnected, Message: raw,
		Timestamp: time.Now(),
	}, md.logger, "system")
}

func (md *MessageDispatcher) handleCommissionReport(dec protocol.Decoder) {
	_ = dec.Int() // version
	execID := dec.String()
	commission := dec.Float()
	currency := dec.String()
	realizedPNL := dec.Float()
	yield := dec.Float()
	yieldRedemptionDate := dec.Int()

	trySend(md.ch.Commissions, event.Commission{
		ExecID:              execID,
		Commission:          commission,
		Currency:            currency,
		RealizedPNL:         realizedPNL,
		Yield:               yield,
		YieldRedemptionDate: yieldRedemptionDate,
	}, md.logger, "commissions")
}

// ---------------------------------------------------------------------------
// Historical / real-time bar handlers
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleHistoricalData(dec protocol.Decoder) {
	reqID := dec.Int()
	_ = dec.String() // startDate
	_ = dec.String() // endDate
	count := dec.Int()

	for i := 0; i < count; i++ {
		trySend(md.ch.Bars, event.Bar{
			ReqID: reqID,
			OHLCV: event.OHLCV{
				Date: dec.String(), Open: dec.Float(), High: dec.Float(),
				Low: dec.Float(), Close: dec.Float(), Volume: dec.Float(),
				WAP: dec.Float(), Count: dec.Int(),
			},
			Done: i == count-1,
		}, md.logger, "bars")
	}
}

func (md *MessageDispatcher) handleRealTimeBars(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	trySend(md.ch.Bars, event.Bar{
		ReqID: reqID,
		OHLCV: event.OHLCV{
			Date: dec.String(), Open: dec.Float(), High: dec.Float(),
			Low: dec.Float(), Close: dec.Float(), Volume: dec.Float(),
			WAP: dec.Float(), Count: dec.Int(),
		},
	}, md.logger, "bars")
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
	quantity := dec.Float()
	avgCost := dec.Float()

	trySend(md.ch.Positions,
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
		}, md.logger, "positions")
}

func (md *MessageDispatcher) handlePositionEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	mustSend(md.ch.Positions, event.Position{Done: true})
}

func (md *MessageDispatcher) handleAccountValue(dec protocol.Decoder) {
	_ = dec.Int() // version
	key := dec.String()
	value := dec.String()
	currency := dec.String()
	account := dec.String()

	trySend(md.ch.Account, event.Account{
		Key: key, Value: value, Currency: currency, Account: account,
	}, md.logger, "account")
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
	quantity := dec.Float()
	marketPrice := dec.Float()
	marketValue := dec.Float()
	avgCost := dec.Float()
	unrealizedPNL := dec.Float()
	realizedPNL := dec.Float()
	account := dec.String()

	trySend(md.ch.Portfolio, event.Portfolio{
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
	}, md.logger, "portfolio")
}

func (md *MessageDispatcher) handleAccountSummary(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	account := dec.String()
	tag := dec.String()
	value := dec.String()
	currency := dec.String()

	trySend(md.ch.AccountSummary, event.AccountSummary{
		ReqID:    reqID,
		Account:  account,
		Tag:      tag,
		Value:    value,
		Currency: currency,
	}, md.logger, "account_summary")
}

func (md *MessageDispatcher) handleAccountSummaryEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()

	mustSend(md.ch.AccountSummary, event.AccountSummary{
		ReqID: reqID, Done: true,
	})
}

// ---------------------------------------------------------------------------
// Contract data handler
// ---------------------------------------------------------------------------

func (md *MessageDispatcher) handleContractData(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // lastTradeDateOrContractMonth
	_ = dec.Float()  // strike
	_ = dec.String() // right
	exchange := dec.String()
	currency := dec.String()
	localSymbol := dec.String()
	marketName := dec.String()
	tradingClass := dec.String()
	conID := dec.Int()
	minTick := dec.Float()
	_ = dec.String() // mdSizeMultiplier
	_ = dec.String() // multiplier
	orderTypes := dec.String()
	validExchanges := dec.String()
	_ = dec.Int() // priceMagnifier
	_ = dec.Int() // underConID
	longName := dec.String()
	_ = dec.String() // primaryExchange
	_ = dec.String() // contractMonth
	_ = dec.String() // industry
	_ = dec.String() // category
	_ = dec.String() // subcategory
	timeZoneID := dec.String()
	tradingHours := dec.String()
	liquidHours := dec.String()

	trySend(md.ch.Contracts, event.ContractDetails{
		ReqID: reqID, Symbol: symbol, SecType: secType,
		Exchange: exchange, Currency: currency, LocalSymbol: localSymbol,
		TradingClass: tradingClass, ConID: conID, MinTick: minTick,
		MarketName: marketName, LongName: longName, OrderTypes: orderTypes,
		ValidExchanges: validExchanges, TimeZoneID: timeZoneID,
		TradingHours: tradingHours, LiquidHours: liquidHours,
	}, md.logger, "contracts")
}

func (md *MessageDispatcher) handleContractDataEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	reqID := dec.Int()
	mustSend(md.ch.Contracts, event.ContractDetails{
		ReqID: reqID, Done: true,
	})
}

func (md *MessageDispatcher) handleOpenOrderEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	mustSend(md.ch.Orders, event.Order{
		Done:      true,
		Timestamp: time.Now(),
	})
}

func (md *MessageDispatcher) handleAcctDownloadEnd(dec protocol.Decoder) {
	_ = dec.Int() // version
	account := dec.String()
	mustSend(md.ch.Account, event.Account{
		Account: account, Done: true,
	})
}

// ---------------------------------------------------------------------------
// Channel emit helper
// ---------------------------------------------------------------------------

// trySend attempts a non-blocking send to a channel. If the buffer is full,
// the event is dropped and a warning is loggemd.
func trySend[T any](ch chan<- T, evt T, logger *slog.Logger, name string) {
	select {
	case ch <- evt:
	default:
		logger.Warn("event dropped (buffer full)", "channel", name)
	}
}

// mustSend performs a blocking send to a channel. Use for sentinel events
// (Done=true, end markers) that consumers depend on to exit collection
// loops. Dropping a sentinel causes consumers to hang indefinitely.
func mustSend[T any](ch chan<- T, evt T) {
	ch <- evt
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
