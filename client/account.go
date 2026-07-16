package client

import (
	"context"
	"fmt"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// ReqPositions requests all current positions across all accounts.
// Results arrive on the Positions() channel. The final event has Done=true.
func (c *Client) ReqPositions(ctx context.Context) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqPositionsProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqPositions()); err != nil {
			return err
		}
	}
	c.logger.Debug("requested positions")
	return nil
}

// CancelPositions cancels the position subscription.
func (c *Client) CancelPositions(ctx context.Context) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeCancelPositionsProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelPositions()); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled positions")
	return nil
}

// ReqManagedAccts requests the list of managed accounts. The result
// arrives via the managedAccounts callback and as a System() channel
// event; see [Client.ManagedAccounts] for the resolved list. This request
// can only be made when connected to a FA-managed account.
func (c *Client) ReqManagedAccts(ctx context.Context) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqManagedAcctsProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqManagedAccts()); err != nil {
			return err
		}
	}
	c.logger.Debug("requested managed accounts")
	return nil
}

// ReqPnL subscribes to account-level daily/unrealized/realized PnL
// updates. Pass "" as account to auto-resolve the single managed
// account; modelCode is usually "". Updates arrive on the PnL() channel
// with the returned request ID. Cancel with CancelPnL.
func (c *Client) ReqPnL(ctx context.Context, account, modelCode string) (reqID int, err error) {
	account, err = c.resolveAccount(account)
	if err != nil {
		return 0, err
	}

	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_SCAN_DATA (210).
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeReqPnLProto(reqID, account, modelCode)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqPnL(reqID, account, modelCode)); err != nil {
			return 0, err
		}
	}
	c.logger.Debug("requested pnl", "req_id", reqID, "account", account)
	return reqID, nil
}

// CancelPnL cancels a ReqPnL subscription.
func (c *Client) CancelPnL(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeCancelPnLProto(reqID)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelPnL(reqID))
}

// ReqPnLSingle subscribes to PnL updates for one position, identified by
// conID. Events arrive on the PnL() channel with Single=true. Cancel
// with CancelPnLSingle.
func (c *Client) ReqPnLSingle(ctx context.Context, account, modelCode string, conID int) (reqID int, err error) {
	account, err = c.resolveAccount(account)
	if err != nil {
		return 0, err
	}

	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_SCAN_DATA (210).
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeReqPnLSingleProto(reqID, account, modelCode, conID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqPnLSingle(reqID, account, modelCode, conID)); err != nil {
			return 0, err
		}
	}
	c.logger.Debug("requested pnl single", "req_id", reqID, "account", account, "con_id", conID)
	return reqID, nil
}

// CancelPnLSingle cancels a ReqPnLSingle subscription.
func (c *Client) CancelPnLSingle(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeCancelPnLSingleProto(reqID)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelPnLSingle(reqID))
}

// ReqAccountUpdates subscribes to or unsubscribes from account value
// updates. When subscribed, updates arrive on the Account() channel.
//
// acctCode is the account number (e.g., "DU12345" for paper trading).
// Pass "" to auto-resolve: uses the single managed account, or returns
// an error if multiple accounts require an explicit choice.
func (c *Client) ReqAccountUpdates(ctx context.Context, subscribe bool, acctCode string) error {
	acctCode, err := c.resolveAccount(acctCode)
	if err != nil {
		return err
	}

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqAccountUpdatesProto(subscribe, acctCode)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeReqAccountUpdates(subscribe, acctCode)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}

	c.logger.Debug("account updates",
		"subscribe", subscribe,
		"account", acctCode,
	)
	return nil
}

// resolveAccount returns the account to use for a request. If acctCode
// is non-empty, it is returned as-is. If empty, it auto-resolves from
// [ManagedAccounts]: returns the sole account for single-account users,
// or an error for multi-account (FA) users who must specify explicitly.
func (c *Client) resolveAccount(acctCode string) (string, error) {
	if acctCode != "" {
		return acctCode, nil
	}

	accounts := c.ManagedAccounts()
	switch len(accounts) {
	case 0:
		return "", fmt.Errorf("ibgo: no managed accounts available; is the client connected?")
	case 1:
		return accounts[0], nil
	default:
		return "", fmt.Errorf("ibgo: multiple accounts %v; specify an account explicitly", accounts)
	}
}

// ReqContractDetails requests full contract details for the given contract.
// Returns the request ID used to correlate incoming ContractDetailsEvents.
//
// Events arrive on the Contracts() channel. The final event has Done=true.
func (c *Client) ReqContractDetails(ctx context.Context, con contract.Contract) (reqID int, err error) {
	reqID = c.NextReqID()

	// At/above MIN_SERVER_VER_PROTOBUF_CONTRACT_DATA (205) reqContractData
	// is sent as a protobuf message (common.py PROTOBUF_MSG_IDS[OUT.
	// REQ_CONTRACT_DATA]); below, the legacy NUL-delimited encoding is used.
	if c.ServerVersion() >= protocol.MinServerVerProtobufContractData {
		msg, err := protocol.EncodeReqContractDetailsProto(reqID, con)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqContractDetails(
			reqID,
			con.ConID,
			con.Symbol,
			con.SecType,
			con.LastTradeDateOrContractMonth,
			con.Strike,
			con.Right,
			con.Multiplier,
			con.Exchange,
			con.PrimaryExchange,
			con.Currency,
			con.LocalSymbol,
			con.TradingClass,
			con.IncludeExpired,
		)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested contract details",
		"req_id", reqID,
		"symbol", con.Symbol,
		"sec_type", con.SecType,
	)

	return reqID, nil
}

// ReqMatchingSymbols searches for contracts matching the given pattern.
// Results arrive on the Contracts() channel.
func (c *Client) ReqMatchingSymbols(ctx context.Context, pattern string) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqMatchingSymbolsProto(reqID, pattern)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("requested matching symbols",
			"req_id", reqID,
			"pattern", pattern,
		)
		return reqID, nil
	}

	msg := protocol.EncodeReqMatchingSymbols(reqID, pattern)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("requested matching symbols",
		"req_id", reqID,
		"pattern", pattern,
	)

	return reqID, nil
}

// ReqCurrentTime requests the current time from IB Gateway/TWS.
// The result arrives on the System() channel as a SystemEventTypeServerTime event.
func (c *Client) ReqCurrentTime(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeReqCurrentTimeProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("requested current time")
		return nil
	}

	if err := c.send(ctx, protocol.EncodeReqCurrentTime()); err != nil {
		return err
	}
	c.logger.Debug("requested current time")
	return nil
}

// ---------------------------------------------------------------------------
// Executions & commissions
// ---------------------------------------------------------------------------

// ExecutionFilter specifies criteria for filtering execution requests.
// Empty fields match all values.
type ExecutionFilter struct {
	ClientID int
	Account  string
	Time     string // Format: "yyyyMMdd-HH:mm:ss"
	Symbol   string
	SecType  string
	Exchange string
	Side     string // "BUY" or "SELL"

	// LastNDays and SpecificDates require server >= 200
	// (PARAMETRIZED_DAYS_OF_EXECUTIONS) and are silently ignored below it.
	// LastNDays of 0 means unset (no limit beyond IB's own defaults).
	LastNDays     int
	SpecificDates []int // Dates in YYYYMMDD form.
}

// ReqExecutions requests today's executions matching the given filter.
// Results arrive on the Executions() channel. The final event has Done=true.
// Commission reports arrive on the Commissions() channel, correlated by ExecID.
func (c *Client) ReqExecutions(ctx context.Context, filter ExecutionFilter) (reqID int, err error) {
	reqID = c.NextReqID()

	// At/above MIN_SERVER_VER_PROTOBUF (201) reqExecutions is sent as a
	// protobuf message (client.py: useProtoBuf(OUT.REQ_EXECUTIONS)); below,
	// the legacy NUL-delimited encoding is used.
	if c.ServerVersion() >= protocol.MinServerVerProtobuf {
		msg, err := protocol.EncodeReqExecutionsProto(
			reqID, filter.ClientID, filter.Account, filter.Time,
			filter.Symbol, filter.SecType, filter.Exchange, filter.Side,
			filter.LastNDays, filter.SpecificDates,
		)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("requested executions (protobuf)", "req_id", reqID)
		return reqID, nil
	}

	msg := protocol.EncodeReqExecutions(
		c.ServerVersion(), reqID, filter.ClientID, filter.Account, filter.Time,
		filter.Symbol, filter.SecType, filter.Exchange, filter.Side,
		filter.LastNDays, filter.SpecificDates,
	)
	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	c.logger.Debug("requested executions", "req_id", reqID)
	return reqID, nil
}

// ---------------------------------------------------------------------------
// Account summary
// ---------------------------------------------------------------------------

// ReqAccountSummary requests account values for all accounts matching the
// group. The tags parameter is a comma-separated list of values to subscribe
// to (e.g., "NetLiquidation,BuyingPower,AvailableFunds").
//
// Results arrive on the AccountSummary() channel. The final event has Done=true.
// Use "All" as the group to include all accounts.
func (c *Client) ReqAccountSummary(ctx context.Context, group, tags string) (reqID int, err error) {
	reqID = c.NextReqID()
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqAccountSummaryProto(reqID, group, tags)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqAccountSummary(reqID, group, tags)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}
	c.logger.Debug("requested account summary", "req_id", reqID, "group", group, "tags", tags)
	return reqID, nil
}

// CancelAccountSummary cancels a previous account summary subscription.
func (c *Client) CancelAccountSummary(ctx context.Context, reqID int) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeCancelAccountSummaryProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeCancelAccountSummary(reqID)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled account summary", "req_id", reqID)
	return nil
}

// ---------------------------------------------------------------------------
// Positions / account updates multi (model / FA subscriptions)
// ---------------------------------------------------------------------------

// ReqPositionsMulti requests positions for the given account and/or model.
// Unlike ReqPositions, account is not auto-resolved — pass it explicitly
// since these subscriptions may target any account, including FA model
// accounts identified only by modelCode.
//
// Results arrive on the PositionsMulti() channel. The final event of the
// snapshot has Done=true. Cancel with CancelPositionsMulti.
func (c *Client) ReqPositionsMulti(ctx context.Context, account, modelCode string) (reqID int, err error) {
	reqID = c.NextReqID()
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqPositionsMultiProto(reqID, account, modelCode)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqPositionsMulti(reqID, account, modelCode)); err != nil {
			return 0, err
		}
	}
	c.logger.Debug("requested positions multi",
		"req_id", reqID, "account", account, "model_code", modelCode)
	return reqID, nil
}

// CancelPositionsMulti cancels a ReqPositionsMulti subscription.
func (c *Client) CancelPositionsMulti(ctx context.Context, reqID int) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeCancelPositionsMultiProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelPositionsMulti(reqID)); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled positions multi", "req_id", reqID)
	return nil
}

// ReqAccountUpdatesMulti requests account value updates for the given
// account and/or model. Unlike ReqAccountUpdates, account is not
// auto-resolved — pass it explicitly since these subscriptions may target
// any account, including FA model accounts identified only by modelCode.
//
// Results arrive on the AccountMulti() channel. The final event of the
// snapshot has Done=true. Cancel with CancelAccountUpdatesMulti.
func (c *Client) ReqAccountUpdatesMulti(ctx context.Context, account, modelCode string, ledgerAndNLV bool) (reqID int, err error) {
	reqID = c.NextReqID()
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeReqAccountUpdatesMultiProto(reqID, account, modelCode, ledgerAndNLV)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqAccountUpdatesMulti(reqID, account, modelCode, ledgerAndNLV)); err != nil {
			return 0, err
		}
	}
	c.logger.Debug("requested account updates multi",
		"req_id", reqID, "account", account, "model_code", modelCode)
	return reqID, nil
}

// CancelAccountUpdatesMulti cancels a ReqAccountUpdatesMulti subscription.
func (c *Client) CancelAccountUpdatesMulti(ctx context.Context, reqID int) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_ACCOUNTS_POSITIONS (207).
	if c.ServerVersion() >= protocol.MinServerVerProtobufAccountsPositions {
		msg, err := protocol.EncodeCancelAccountUpdatesMultiProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelAccountUpdatesMulti(reqID)); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled account updates multi", "req_id", reqID)
	return nil
}

// ---------------------------------------------------------------------------
// Market data type
// ---------------------------------------------------------------------------

// MarketDataType constants for [ReqMarketDataType].
const (
	MarketDataTypeLive = iota + 1
	MarketDataTypeFrozen
	MarketDataTypeDelayed
	MarketDataTypeDelayedFrozen
)

// ReqMarketDataType switches the type of market data received for all
// subsequent market data subscriptions.
func (c *Client) ReqMarketDataType(ctx context.Context, marketDataType int) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_MARKET_DATA (206).
	if c.ServerVersion() >= protocol.MinServerVerProtobufMarketData {
		msg, err := protocol.EncodeReqMarketDataTypeProto(marketDataType)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeReqMarketDataType(marketDataType)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}
	c.logger.Debug("requested market data type", "type", marketDataType)
	return nil
}
