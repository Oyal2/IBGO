package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/order"
)

// PlaceOrder submits a new order or modifies an existing one.
// If orderID is 0, a new order ID is generated via NextOrderID().
// Returns the order ID used.
//
// Order events are delivered on the Orders() channel.
//
// Build ord with an order builder (order.Market, order.Limit, ...) or an
// order.Order literal; construct con with a contract builder. When
// constructing an Order literal directly, set Transmit explicitly — the
// Go zero value is false, whereas the conventional default is true.
//
// Under WithReadOnlyOrders(true) this returns ErrReadOnlyOrders unless
// ord.WhatIf is set. A what-if order is a margin and commission preview: IB
// computes the impact and replies on the Orders() channel with an
// order.OrderState, and never routes the order to an exchange, so it cannot
// fill. Permitting it is what lets a read-only client answer "what would this
// trade do to my margin" without being able to place the trade. Every other
// order — including one that differs only in having WhatIf false — is still
// refused.
func (c *Client) PlaceOrder(ctx context.Context, orderID int, con contract.Contract, ord order.Order) (int, error) {
	if c.opts.readOnlyOrders && !ord.WhatIf {
		return 0, ErrReadOnlyOrders
	}

	if orderID == 0 {
		orderID = c.NextOrderID()
	}

	// At/above MIN_SERVER_VER_PROTOBUF_PLACE_ORDER (203) placeOrder is sent
	// as a protobuf message (client.py: useProtoBuf(OUT.PLACE_ORDER));
	// below, the legacy NUL-delimited encoding is used.
	if c.ServerVersion() >= protocol.MinServerVerProtobufPlaceOrder {
		msg, err := protocol.EncodePlaceOrderProto(orderID, con, ord)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodePlaceOrder(c.ServerVersion(), orderID, con, ord)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("placed order",
		"order_id", orderID,
		"symbol", con.Symbol,
		"action", ord.Action,
		"quantity", ord.TotalQuantity,
		"order_type", ord.OrderType,
	)

	return orderID, nil
}

// CancelOrder cancels an open order by order ID.
func (c *Client) CancelOrder(ctx context.Context, orderID int) error {
	if c.opts.readOnlyOrders {
		return ErrReadOnlyOrders
	}

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_PLACE_ORDER (203); the
	// OrderCancel attributes stay at their defaults, as on the legacy path.
	if c.ServerVersion() >= protocol.MinServerVerProtobufPlaceOrder {
		msg, err := protocol.EncodeCancelOrderProto(orderID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeCancelOrder(c.ServerVersion(), orderID)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}

	c.logger.Debug("cancelled order", "order_id", orderID)
	return nil
}

// ReqOpenOrders requests all open orders for this client connection.
// Results arrive on the Orders() channel.
func (c *Client) ReqOpenOrders(ctx context.Context) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER (204).
	if c.ServerVersion() >= protocol.MinServerVerProtobufCompletedOrder {
		msg, err := protocol.EncodeReqOpenOrdersProto()
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqOpenOrders())
}

// ReqAllOpenOrders requests open orders from all connected clients.
// Results arrive on the Orders() channel.
func (c *Client) ReqAllOpenOrders(ctx context.Context) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER (204).
	if c.ServerVersion() >= protocol.MinServerVerProtobufCompletedOrder {
		msg, err := protocol.EncodeReqAllOpenOrdersProto()
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqAllOpenOrders())
}

// ReqIDs requests the next valid order ID from IB.
// The result can raise the internal counter, never lower it, and fires on the
// System() channel.
func (c *Client) ReqIDs(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeReqIDsProto(1) // numIds: legacy encoder also hardcodes 1
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqIDs())
}

// ReqCompletedOrders requests orders that were completed (filled or
// cancelled) in the current session and, for apiOnly=false, from TWS.
// Results arrive on the Orders() channel with Type OrderTypeCompleted,
// terminated by an event with Done=true.
func (c *Client) ReqCompletedOrders(ctx context.Context, apiOnly bool) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER (204).
	if c.ServerVersion() >= protocol.MinServerVerProtobufCompletedOrder {
		msg, err := protocol.EncodeReqCompletedOrdersProto(apiOnly)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqCompletedOrders(apiOnly))
}

// ReqAutoOpenOrders requests that newly created TWS orders be implicitly
// associated with this client connection. When autoBind is true, new TWS
// orders are fed back through the Orders() channel via openOrder/
// orderStatus events. Only valid for a client with clientId 0.
func (c *Client) ReqAutoOpenOrders(ctx context.Context, autoBind bool) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_COMPLETED_ORDER (204).
	if c.ServerVersion() >= protocol.MinServerVerProtobufCompletedOrder {
		msg, err := protocol.EncodeReqAutoOpenOrdersProto(autoBind)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqAutoOpenOrders(autoBind)); err != nil {
			return err
		}
	}
	c.logger.Debug("requested auto open orders", "auto_bind", autoBind)
	return nil
}

// ReqGlobalCancel cancels all open orders globally — both API and TWS
// orders, across all clients.
func (c *Client) ReqGlobalCancel(ctx context.Context) error {
	if c.opts.readOnlyOrders {
		return ErrReadOnlyOrders
	}

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_PLACE_ORDER (203).
	if c.ServerVersion() >= protocol.MinServerVerProtobufPlaceOrder {
		msg, err := protocol.EncodeReqGlobalCancelProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqGlobalCancel(c.ServerVersion())); err != nil {
			return err
		}
	}
	c.logger.Debug("requested global cancel")
	return nil
}

// ExerciseOptions exercises or lapses an option position.
// exerciseAction: 1 = exercise, 2 = lapse. override: 0 = no, 1 = yes —
// overrides IB's natural exercise/lapse decision (e.g. forces exercise of
// an out-of-the-money option).
//
// Results arrive on the Orders() and/or Errors() channels, matching the
// official client's behavior.
func (c *Client) ExerciseOptions(ctx context.Context, con contract.Contract,
	exerciseAction, exerciseQuantity int, account string, override int) (reqID int, err error) {

	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeExerciseOptionsProto(
			reqID, con, exerciseAction, exerciseQuantity, account, override != 0,
			"", "", false, // manualOrderTime, customerAccount, professionalCustomer: not exposed by this method
		)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("exercised options",
			"req_id", reqID,
			"symbol", con.Symbol,
			"exercise_action", exerciseAction,
			"exercise_quantity", exerciseQuantity,
			"account", account,
		)
		return reqID, nil
	}

	msg := protocol.EncodeExerciseOptions(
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
		con.Currency,
		con.LocalSymbol,
		con.TradingClass,
		exerciseAction,
		exerciseQuantity,
		account,
		override,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}

	c.logger.Debug("exercised options",
		"req_id", reqID,
		"symbol", con.Symbol,
		"exercise_action", exerciseAction,
		"exercise_quantity", exerciseQuantity,
		"account", account,
	)

	return reqID, nil
}
