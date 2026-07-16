package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// ---------------------------------------------------------------------------
// Financial Advisor (FA)
// ---------------------------------------------------------------------------

// Financial Advisor (FA) configuration data type values, matching the
// official FaDataTypeEnum. FADataTypeProfiles (2) was desupported at
// server >= 177 (MIN_SERVER_VER_FA_PROFILE_DESUPPORT); newer TWS/Gateway
// versions reject requests for it.
const (
	FADataTypeGroups   = 1
	FADataTypeProfiles = 2 // Desupported at server >= 177.
	FADataTypeAliases  = 3
)

// RequestFA requests Financial Advisor configuration data from TWS.
// faDataType is FADataTypeGroups or FADataTypeAliases (FADataTypeProfiles
// is desupported at server >= 177). The result arrives on the FA()
// channel with DataType/XML populated.
func (c *Client) RequestFA(ctx context.Context, faDataType int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeReqFAProto(faDataType)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("requested FA configuration", "fa_data_type", faDataType)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeReqFA(faDataType)); err != nil {
		return err
	}
	c.logger.Debug("requested FA configuration", "fa_data_type", faDataType)
	return nil
}

// ReplaceFA modifies Financial Advisor configuration data. The result
// arrives on the FA() channel as a terminal event with ReqID/Text
// populated and Done=true (the official replaceFAEnd callback).
func (c *Client) ReplaceFA(ctx context.Context, faDataType int, xml string) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages1 {
		msg, err := protocol.EncodeReplaceFAProto(reqID, faDataType, xml)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
		c.logger.Debug("replaced FA configuration", "req_id", reqID, "fa_data_type", faDataType)
		return reqID, nil
	}

	msg := protocol.EncodeReplaceFA(c.ServerVersion(), reqID, faDataType, xml)
	if err := c.send(ctx, msg); err != nil {
		return 0, err
	}
	c.logger.Debug("replaced FA configuration", "req_id", reqID, "fa_data_type", faDataType)
	return reqID, nil
}
