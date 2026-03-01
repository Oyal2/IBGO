package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// ReqHistoricalData requests historical OHLCV bars for the given contract.
// Returns the request ID used to correlate incoming BarEvents.
//
// Events are delivered on the Bars() channel with matching ReqID.
// The final bar has Done=true.
//
// Parameters:
//   - endDateTime: end of the query range, formatted as "YYYYMMDD HH:MM:SS TMZ"
//     or "" for the current time.
//   - barSize: bar size setting, e.g. "1 min", "5 mins", "1 hour", "1 day".
//   - duration: query duration, e.g. "1 D", "1 W", "1 M", "1 Y".
//   - useRTH: if true, only return bars from regular trading hours.
//   - whatToShow: data type, e.g. "TRADES", "MIDPOINT", "BID", "ASK".
//   - formatDate: 1 for "YYYYMMDD HH:MM:SS", 2 for Unix seconds.
//   - keepUpToDate: if true, keep receiving new bars as they complete.
func (c *Client) ReqHistoricalData(ctx context.Context, con contract.Contract,
	endDateTime, barSize, duration string,
	useRTH bool, whatToShow string,
	formatDate int, keepUpToDate bool) (reqID int, err error) {

	reqID = c.NextReqID()

	msg := protocol.EncodeReqHistoricalData(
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
		endDateTime,
		barSize,
		duration,
		useRTH,
		whatToShow,
		formatDate,
		keepUpToDate,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("requested historical data",
		"req_id", reqID,
		"symbol", con.Symbol,
		"bar_size", barSize,
		"duration", duration,
	)

	return reqID, nil
}

// CancelHistoricalData cancels a historical data request.
func (c *Client) CancelHistoricalData(ctx context.Context, reqID int) error {
	msg := protocol.EncodeCancelHistoricalData(reqID)

	if err := c.send(ctx, msg); err != nil {
		return err
	}

	c.logger.Debug("cancelled historical data", "req_id", reqID)
	return nil
}

// SubscribeRealTimeBars requests 5-second real-time bars for the
// given contract. Returns the request ID.
//
// Events are delivered on the Bars() channel with matching ReqID.
// Call CancelRealTimeBars with the returned ID to stop the stream.
//
// whatToShow is typically "TRADES", "MIDPOINT", "BID", or "ASK".
// useRTH filters to regular trading hours only.
func (c *Client) SubscribeRealTimeBars(ctx context.Context, con contract.Contract,
	whatToShow string, useRTH bool) (reqID int, err error) {

	reqID = c.NextReqID()

	msg := protocol.EncodeReqRealTimeBars(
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
		5, // IB only supports 5-second bars.
		whatToShow,
		useRTH,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("subscribed real-time bars",
		"req_id", reqID,
		"symbol", con.Symbol,
		"what_to_show", whatToShow,
	)

	return reqID, nil
}

// CancelRealTimeBars cancels a real-time bar subscription.
func (c *Client) CancelRealTimeBars(ctx context.Context, reqID int) error {
	msg := protocol.EncodeCancelRealTimeBars(reqID)

	if err := c.send(ctx, msg); err != nil {
		return err
	}

	c.logger.Debug("cancelled real-time bars", "req_id", reqID)
	return nil
}
