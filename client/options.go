package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// ReqCalcImpliedVolatility asks IB to compute the implied volatility of
// an option given its price and the underlying price. The result arrives
// on the Ticks() channel as a tickOptionComputation update (Greeks set)
// with the returned request ID.
func (c *Client) ReqCalcImpliedVolatility(ctx context.Context, con contract.Contract, optionPrice, underPrice float64) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeReqCalcImpliedVolatilityProto(reqID, con, optionPrice, underPrice)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		return reqID, nil
	}

	msg := protocol.EncodeReqCalcImpliedVolatility(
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
		optionPrice,
		underPrice,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	return reqID, nil
}

// CancelCalcImpliedVolatility cancels a ReqCalcImpliedVolatility request.
func (c *Client) CancelCalcImpliedVolatility(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeCancelCalcImpliedVolatilityProto(reqID)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelCalcImpliedVolatility(reqID))
}

// ReqCalcOptionPrice asks IB to compute an option's model price given a
// volatility and the underlying price. The result arrives on the Ticks()
// channel as a tickOptionComputation update (Greeks set).
func (c *Client) ReqCalcOptionPrice(ctx context.Context, con contract.Contract, volatility, underPrice float64) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeReqCalcOptionPriceProto(reqID, con, volatility, underPrice)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		return reqID, nil
	}

	msg := protocol.EncodeReqCalcOptionPrice(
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
		volatility,
		underPrice,
	)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	return reqID, nil
}

// CancelCalcOptionPrice cancels a ReqCalcOptionPrice request.
func (c *Client) CancelCalcOptionPrice(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeCancelCalcOptionPriceProto(reqID)
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeCancelCalcOptionPrice(reqID))
}

// ReqSecDefOptParams requests the option chain parameters (expirations
// and strikes per exchange) for an underlying. Pass "" as futFopExchange
// for all exchanges. Results arrive on the OptionChains() channel,
// terminated by an event with Done=true.
func (c *Client) ReqSecDefOptParams(ctx context.Context, underlyingSymbol, futFopExchange, underlyingSecType string, underlyingConID int) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqSecDefOptParamsProto(reqID, underlyingSymbol, futFopExchange, underlyingSecType, underlyingConID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		return reqID, nil
	}

	msg := protocol.EncodeReqSecDefOptParams(reqID,
		underlyingSymbol, futFopExchange, underlyingSecType, underlyingConID)

	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	return reqID, nil
}
