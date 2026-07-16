package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// ---------------------------------------------------------------------------
// Display groups (TWS window linking)
// ---------------------------------------------------------------------------

// QueryDisplayGroups requests the set of TWS color-grouped windows (display
// groups) currently available. TWS display groups are identified by an
// integer, currently ranging from 1 to 7, each mapped to a specific color
// in TWS. The result arrives on the DisplayGroups() channel as a
// displayGroupList event (Groups populated with a pipe-delimited list of
// group IDs, e.g. "1|2|3").
func (c *Client) QueryDisplayGroups(ctx context.Context) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeQueryDisplayGroupsProto(reqID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("queried display groups", "req_id", reqID)
		return reqID, nil
	}

	if err := c.send(ctx, protocol.EncodeQueryDisplayGroups(reqID)); err != nil {
		return 0, err
	}
	c.logger.Debug("queried display groups", "req_id", reqID)
	return reqID, nil
}

// SubscribeToGroupEvents subscribes to updates for a TWS display group
// (groupID, 1-7). TWS immediately replies with the group's currently
// selected contract, and again whenever that selection changes, both
// delivered on the DisplayGroups() channel as displayGroupUpdated events
// (Updated=true, ContractInfo populated).
func (c *Client) SubscribeToGroupEvents(ctx context.Context, groupID int) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeSubscribeToGroupEventsProto(reqID, groupID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("subscribed to group events", "req_id", reqID, "group_id", groupID)
		return reqID, nil
	}

	if err := c.send(ctx, protocol.EncodeSubscribeToGroupEvents(reqID, groupID)); err != nil {
		return 0, err
	}
	c.logger.Debug("subscribed to group events", "req_id", reqID, "group_id", groupID)
	return reqID, nil
}

// UpdateDisplayGroup sets the contract selected in a subscribed TWS display
// group. reqID is the ID returned by SubscribeToGroupEvents. contractInfo
// is the encoded contract selector: "" for no selection, "conID@exchange"
// for a non-combination contract (e.g. "8314@SMART" for IBM on SMART), or
// "combo" for a combo selection.
func (c *Client) UpdateDisplayGroup(ctx context.Context, reqID int, contractInfo string) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeUpdateDisplayGroupProto(reqID, contractInfo)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("updated display group", "req_id", reqID, "contract_info", contractInfo)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeUpdateDisplayGroup(reqID, contractInfo)); err != nil {
		return err
	}
	c.logger.Debug("updated display group", "req_id", reqID, "contract_info", contractInfo)
	return nil
}

// UnsubscribeFromGroupEvents cancels a display group subscription started
// with SubscribeToGroupEvents. reqID is the ID returned by
// SubscribeToGroupEvents.
func (c *Client) UnsubscribeFromGroupEvents(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeUnsubscribeFromGroupEventsProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("unsubscribed from group events", "req_id", reqID)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeUnsubscribeFromGroupEvents(reqID)); err != nil {
		return err
	}
	c.logger.Debug("unsubscribed from group events", "req_id", reqID)
	return nil
}
