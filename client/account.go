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
	if err := c.send(ctx, protocol.EncodeReqPositions()); err != nil {
		return err
	}
	c.logger.Debug("requested positions")
	return nil
}

// CancelPositions cancels the position subscription.
func (c *Client) CancelPositions(ctx context.Context) error {
	if err := c.send(ctx, protocol.EncodeCancelPositions()); err != nil {
		return err
	}
	c.logger.Debug("cancelled positions")
	return nil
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

	msg := protocol.EncodeReqAccountUpdates(subscribe, acctCode)

	if err := c.send(ctx, msg); err != nil {
		return err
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
}

// ReqExecutions requests today's executions matching the given filter.
// Results arrive on the Executions() channel. The final event has Done=true.
// Commission reports arrive on the Commissions() channel, correlated by ExecID.
func (c *Client) ReqExecutions(ctx context.Context, filter ExecutionFilter) (reqID int, err error) {
	reqID = c.NextReqID()
	msg := protocol.EncodeReqExecutions(
		reqID, filter.ClientID, filter.Account, filter.Time,
		filter.Symbol, filter.SecType, filter.Exchange, filter.Side,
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
	msg := protocol.EncodeReqAccountSummary(reqID, group, tags)
	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	c.logger.Debug("requested account summary", "req_id", reqID, "group", group, "tags", tags)
	return reqID, nil
}

// CancelAccountSummary cancels a previous account summary subscription.
func (c *Client) CancelAccountSummary(ctx context.Context, reqID int) error {
	msg := protocol.EncodeCancelAccountSummary(reqID)
	if err := c.send(ctx, msg); err != nil {
		return err
	}
	c.logger.Debug("cancelled account summary", "req_id", reqID)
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
	msg := protocol.EncodeReqMarketDataType(marketDataType)
	if err := c.send(ctx, msg); err != nil {
		return err
	}
	c.logger.Debug("requested market data type", "type", marketDataType)
	return nil
}
