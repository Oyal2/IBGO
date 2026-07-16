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

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_MARKET_DATA (206).
	if c.ServerVersion() >= protocol.MinServerVerProtobufMarketData {
		msg, err := protocol.EncodeReqMarketDataProto(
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
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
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
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_MARKET_DATA (206).
	if c.ServerVersion() >= protocol.MinServerVerProtobufMarketData {
		msg, err := protocol.EncodeCancelMarketDataProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeCancelMarketData(reqID)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}

	c.logger.Debug("cancelled market data", "req_id", reqID)
	return nil
}

// ReqMktDepth subscribes to the order book (market depth) for a
// contract. numRows caps the book depth. Set isSmartDepth for
// SMART-aggregated depth across exchanges; otherwise the contract must
// be direct-routed to an exchange. Updates arrive on the Depth()
// channel with the returned request ID.
func (c *Client) ReqMktDepth(ctx context.Context, con contract.Contract, numRows int, isSmartDepth bool) (reqID int, err error) {
	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_MARKET_DATA (206).
	if c.ServerVersion() >= protocol.MinServerVerProtobufMarketData {
		msg, err := protocol.EncodeReqMktDepthProto(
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
			numRows,
			isSmartDepth,
		)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqMktDepth(
			c.ServerVersion(),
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
			numRows,
			isSmartDepth,
		)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested market depth",
		"req_id", reqID,
		"symbol", con.Symbol,
		"num_rows", numRows,
		"smart_depth", isSmartDepth,
	)

	return reqID, nil
}

// CancelMktDepth cancels a market depth subscription. isSmartDepth must
// match the value used in ReqMktDepth.
func (c *Client) CancelMktDepth(ctx context.Context, reqID int, isSmartDepth bool) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_MARKET_DATA (206).
	if c.ServerVersion() >= protocol.MinServerVerProtobufMarketData {
		msg, err := protocol.EncodeCancelMktDepthProto(reqID, isSmartDepth)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelMktDepth(c.ServerVersion(), reqID, isSmartDepth))
}

// ReqMktDepthExchanges requests the list of exchanges offering market
// depth. The response arrives on the DepthExchanges() channel.
func (c *Client) ReqMktDepthExchanges(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeReqMktDepthExchangesProto()
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqMktDepthExchanges())
}

// ReqTickByTickData subscribes to tick-by-tick data. tickType is "Last",
// "AllLast", "BidAsk", or "MidPoint". numberOfTicks requests a snapshot
// of historical ticks before the live stream (0 = live only); ignoreSize
// suppresses size-only updates for BidAsk. Ticks arrive on the
// TickByTick() channel with the returned request ID.
func (c *Client) ReqTickByTickData(ctx context.Context, con contract.Contract, tickType string, numberOfTicks int, ignoreSize bool) (reqID int, err error) {
	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_HISTORICAL_DATA (208).
	if c.ServerVersion() >= protocol.MinServerVerProtobufHistoricalData {
		msg, err := protocol.EncodeReqTickByTickDataProto(reqID, con, tickType, numberOfTicks, ignoreSize)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqTickByTickData(
			c.ServerVersion(),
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
			tickType,
			numberOfTicks,
			ignoreSize,
		)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested tick-by-tick data",
		"req_id", reqID,
		"symbol", con.Symbol,
		"tick_type", tickType,
	)

	return reqID, nil
}

// CancelTickByTickData cancels a tick-by-tick subscription.
func (c *Client) CancelTickByTickData(ctx context.Context, reqID int) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_HISTORICAL_DATA (208).
	if c.ServerVersion() >= protocol.MinServerVerProtobufHistoricalData {
		msg, err := protocol.EncodeCancelTickByTickDataProto(reqID)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelTickByTickData(reqID))
}

// ReqHistoricalTicks requests up to 1000 historical ticks. Set exactly
// one of startDateTime/endDateTime ("YYYYMMDD HH:MM:SS TMZ" format);
// whatToShow is "TRADES", "BID_ASK", or "MIDPOINT". Batches arrive on
// the HistoricalTicks() channel; the final batch has Done=true. Use
// CancelHistoricalData with the returned reqID to cancel.
func (c *Client) ReqHistoricalTicks(ctx context.Context, con contract.Contract,
	startDateTime, endDateTime string, numberOfTicks int,
	whatToShow string, useRTH bool, ignoreSize bool) (reqID int, err error) {

	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_HISTORICAL_DATA (208).
	if c.ServerVersion() >= protocol.MinServerVerProtobufHistoricalData {
		msg, err := protocol.EncodeReqHistoricalTicksProto(reqID, con, startDateTime, endDateTime, numberOfTicks, whatToShow, useRTH, ignoreSize)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqHistoricalTicks(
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
			startDateTime,
			endDateTime,
			numberOfTicks,
			whatToShow,
			useRTH,
			ignoreSize,
		)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested historical ticks",
		"req_id", reqID,
		"symbol", con.Symbol,
		"what_to_show", whatToShow,
	)

	return reqID, nil
}
