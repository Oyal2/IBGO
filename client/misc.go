package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// SetServerLogLevel sets the amount of log detail the server sends back
// via the Errors() channel. The default detail level is ERROR (level 4);
// see IB's API Logging documentation for the available levels
// (1=SYSTEM, 2=ERROR, 3=WARNING, 4=INFORMATION, 5=DETAIL).
func (c *Client) SetServerLogLevel(ctx context.Context, level int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeSetServerLogLevelProto(level)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("set server log level", "level", level)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeSetServerLogLevel(level)); err != nil {
		return err
	}
	c.logger.Debug("set server log level", "level", level)
	return nil
}

// ReqCurrentTimeInMillis asks for the current system time on the server
// side, in milliseconds. The result arrives on the System() channel as a
// SystemTypeServerTime event. Requires server >= 197
// (CURRENT_TIME_IN_MILLIS).
func (c *Client) ReqCurrentTimeInMillis(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeReqCurrentTimeInMillisProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("requested current time in millis")
		return nil
	}

	if err := c.send(ctx, protocol.EncodeReqCurrentTimeInMillis()); err != nil {
		return err
	}
	c.logger.Debug("requested current time in millis")
	return nil
}

// ReqUserInfo requests the account's white-branding ID. The result
// arrives on the System() channel as a SystemTypeUserInfo event, with
// Message carrying the white-branding ID.
func (c *Client) ReqUserInfo(ctx context.Context) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqUserInfoProto(reqID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("requested user info", "req_id", reqID)
		return reqID, nil
	}

	if err := c.send(ctx, protocol.EncodeReqUserInfo(reqID)); err != nil {
		return 0, err
	}
	c.logger.Debug("requested user info", "req_id", reqID)
	return reqID, nil
}

// ---------------------------------------------------------------------------
// Reference data
// ---------------------------------------------------------------------------

// ReqSoftDollarTiers requests the account's pre-defined soft dollar tiers.
// This is only supported for registered professional advisors and hedge
// and mutual funds who have configured soft dollar tiers in Account
// Management. The result arrives on the SoftDollarTiers() channel.
func (c *Client) ReqSoftDollarTiers(ctx context.Context) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqSoftDollarTiersProto(reqID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("requested soft dollar tiers", "req_id", reqID)
		return reqID, nil
	}

	if err := c.send(ctx, protocol.EncodeReqSoftDollarTiers(reqID)); err != nil {
		return 0, err
	}
	c.logger.Debug("requested soft dollar tiers", "req_id", reqID)
	return reqID, nil
}

// ReqFamilyCodes requests the account's family codes. The result arrives
// on the FamilyCodes() channel.
func (c *Client) ReqFamilyCodes(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqFamilyCodesProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("requested family codes")
		return nil
	}

	if err := c.send(ctx, protocol.EncodeReqFamilyCodes()); err != nil {
		return err
	}
	c.logger.Debug("requested family codes")
	return nil
}

// ReqSmartComponents resolves the SMART-routing exchange bit map for a BBO
// exchange (as reported on a tick's TickReqParams.BBOExchange). The result
// arrives on the SmartComponents() channel.
func (c *Client) ReqSmartComponents(ctx context.Context, bboExchange string) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqSmartComponentsProto(reqID, bboExchange)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("requested smart components", "req_id", reqID, "bbo_exchange", bboExchange)
		return reqID, nil
	}

	if err := c.send(ctx, protocol.EncodeReqSmartComponents(reqID, bboExchange)); err != nil {
		return 0, err
	}
	c.logger.Debug("requested smart components", "req_id", reqID, "bbo_exchange", bboExchange)
	return reqID, nil
}

// ReqMarketRule requests the price increment schedule for a market rule ID
// (as seen on ContractDetails' MarketRuleIds). The result arrives on the
// MarketRules() channel.
func (c *Client) ReqMarketRule(ctx context.Context, marketRuleID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages2 {
		msg, err := protocol.EncodeReqMarketRuleProto(marketRuleID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("requested market rule", "market_rule_id", marketRuleID)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeReqMarketRule(marketRuleID)); err != nil {
		return err
	}
	c.logger.Debug("requested market rule", "market_rule_id", marketRuleID)
	return nil
}
