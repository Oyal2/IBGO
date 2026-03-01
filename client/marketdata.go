package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// SubscribeMarketData requests streaming market data for the given contract.
// Returns the request ID used to correlate incoming TickEvents.
//
// Events are delivered on the Ticks() channel with matching ReqID.
// Call CancelMarketData with the returned ID to stop the stream.
//
// genericTickList is a comma-separated list of generic tick types
// (e.g., "233" for RTVolume). Pass "" for default ticks.
//
// If snapshot is true, a single snapshot is delivered and the stream
// ends with a TickSnapshotEnd event (TickType == -1).
func (c *Client) SubscribeMarketData(ctx context.Context, con contract.Contract,
	genericTickList string, snapshot, regulatorySnapshot bool) (reqID int, err error) {

	reqID = c.NextReqID()

	msg := protocol.EncodeReqMarketData(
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
		genericTickList,
		snapshot,
		regulatorySnapshot,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("subscribed market data",
		"req_id", reqID,
		"symbol", con.Symbol,
		"sec_type", con.SecType,
	)

	return reqID, nil
}

// CancelMarketData cancels a market data subscription.
func (c *Client) CancelMarketData(ctx context.Context, reqID int) error {
	msg := protocol.EncodeCancelMarketData(reqID)

	if err := c.send(ctx, msg); err != nil {
		return err
	}

	c.logger.Debug("cancelled market data", "req_id", reqID)
	return nil
}
