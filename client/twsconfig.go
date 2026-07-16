package client

import (
	"context"
	"fmt"

	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/twsconfig"
)

// ReqConfig requests TWS/Gateway's own current configuration (auto-logoff,
// suppressible warning dialogs, API settings, order smart-routing
// settings). Requires server version >= 219; unlike every other request in
// this package there is no legacy fallback below that version — the
// official client has none either, since this feature postdates protobuf
// support — so ReqConfig returns ErrServerVersionTooLow instead.
//
// The result arrives on the System() channel as a SystemTypeConfig event
// with the same ReqID returned here.
func (c *Client) ReqConfig(ctx context.Context) (reqID int, err error) {
	if c.ServerVersion() < protocol.MinServerVerConfig {
		return 0, fmt.Errorf("%w: config requests need server version >= %d, got %d",
			ErrServerVersionTooLow, protocol.MinServerVerConfig, c.ServerVersion())
	}

	reqID = c.NextReqID()
	msg, err := protocol.EncodeReqConfigProto(reqID)
	if err != nil {
		return 0, err
	}
	if err := c.sendProto(ctx, msg); err != nil {
		return 0, err
	}
	c.logger.Debug("requested config", "req_id", reqID)
	return reqID, nil
}

// UpdateConfig writes new TWS/Gateway configuration. settings' non-nil
// sub-messages (LockAndExit/Api/Orders) are applied; a nil sub-message
// leaves that section of TWS's configuration unchanged. acceptedWarnings
// echoes back Warning.MessageID values from a prior UpdateConfig response
// to proceed despite them on retry. Requires server version >= 221; like
// ReqConfig, there is no legacy fallback below that version.
//
// The result arrives on the System() channel as a SystemTypeConfigUpdate
// event with the same ReqID returned here.
func (c *Client) UpdateConfig(ctx context.Context, settings twsconfig.Settings, acceptedWarnings []twsconfig.Warning, resetAPIOrderSequence bool) (reqID int, err error) {
	if c.ServerVersion() < protocol.MinServerVerUpdateConfig {
		return 0, fmt.Errorf("%w: update config requests need server version >= %d, got %d",
			ErrServerVersionTooLow, protocol.MinServerVerUpdateConfig, c.ServerVersion())
	}

	reqID = c.NextReqID()
	msg, err := protocol.EncodeUpdateConfigProto(reqID, settings, acceptedWarnings, resetAPIOrderSequence)
	if err != nil {
		return 0, err
	}
	if err := c.sendProto(ctx, msg); err != nil {
		return 0, err
	}
	c.logger.Debug("updated config", "req_id", reqID)
	return reqID, nil
}
