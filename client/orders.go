package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// PlaceOrder submits a new order or modifies an existing one.
// If orderID is 0, a new order ID is generated via NextOrderID().
// Returns the order ID used.
//
// Order events are delivered on the Orders() channel.
//
// action is "BUY" or "SELL". orderType is "LMT", "MKT", "STP", etc.
// tif is "DAY", "GTC", "IOC", etc.
func (c *Client) PlaceOrder(ctx context.Context, orderID int, con contract.Contract,
	action string, quantity float64, orderType string,
	lmtPrice, auxPrice float64, tif string, transmit bool) (int, error) {

	if c.opts.readOnlyOrders {
		return 0, ErrReadOnlyOrders
	}

	if orderID == 0 {
		orderID = c.NextOrderID()
	}

	msg := protocol.EncodePlaceOrder(
		c.ServerVersion(),
		orderID,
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
		action,
		quantity,
		orderType,
		lmtPrice,
		auxPrice,
		tif,
		transmit,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("placed order",
		"order_id", orderID,
		"symbol", con.Symbol,
		"action", action,
		"quantity", quantity,
		"order_type", orderType,
	)

	return orderID, nil
}

// CancelOrder cancels an open order by order ID.
func (c *Client) CancelOrder(ctx context.Context, orderID int) error {
	if c.opts.readOnlyOrders {
		return ErrReadOnlyOrders
	}

	msg := protocol.EncodeCancelOrder(c.ServerVersion(), orderID)

	if err := c.send(ctx, msg); err != nil {
		return err
	}

	c.logger.Debug("cancelled order", "order_id", orderID)
	return nil
}

// ReqOpenOrders requests all open orders for this client connection.
// Results arrive on the Orders() channel.
func (c *Client) ReqOpenOrders(ctx context.Context) error {
	return c.send(ctx, protocol.EncodeReqOpenOrders())
}

// ReqAllOpenOrders requests open orders from all connected clients.
// Results arrive on the Orders() channel.
func (c *Client) ReqAllOpenOrders(ctx context.Context) error {
	return c.send(ctx, protocol.EncodeReqAllOpenOrders())
}

// ReqIDs requests the next valid order ID from IB.
// The result updates the internal counter and fires on the System() channel.
func (c *Client) ReqIDs(ctx context.Context) error {
	return c.send(ctx, protocol.EncodeReqIDs())
}
