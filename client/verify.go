package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// ---------------------------------------------------------------------------
// Verify/auth (third-party ISV vendor verification)
// ---------------------------------------------------------------------------
//
// These four methods support IB's internal ISV (independent software
// vendor) verification handshake for third-party programs. The official
// client.py refuses to send verifyRequest/verifyAndAuthRequest unless an
// "intent to authenticate" flag (extraAuth) was expressed during the
// initial connect request; IBGO implements only the wire encode/decode
// here and does not gate these on any such state — callers are responsible
// for only invoking them when appropriate.

// VerifyRequest sends a verifyRequest message. For IB's internal purpose;
// allows a means of verification between TWS and third-party programs. The
// result arrives on the Verify() channel as a verifyMessageAPI event
// (ApiData populated).
func (c *Client) VerifyRequest(ctx context.Context, apiName string, apiVersion string) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeVerifyRequestProto(apiName, apiVersion)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("sent verify request", "api_name", apiName, "api_version", apiVersion)
		return nil
	}

	if err := c.send(ctx, protocol.EncodeVerifyRequest(apiName, apiVersion)); err != nil {
		return err
	}
	c.logger.Debug("sent verify request", "api_name", apiName, "api_version", apiVersion)
	return nil
}

// VerifyMessage sends a verifyMessage message. The result arrives on the
// Verify() channel as a verifyCompleted event (Completed=true,
// Successful/ErrorText populated).
func (c *Client) VerifyMessage(ctx context.Context, apiData string) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufRestMessages3 {
		msg, err := protocol.EncodeVerifyMessageProto(apiData)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
		c.logger.Debug("sent verify message")
		return nil
	}

	if err := c.send(ctx, protocol.EncodeVerifyMessage(apiData)); err != nil {
		return err
	}
	c.logger.Debug("sent verify message")
	return nil
}

// VerifyAndAuthRequest sends a verifyAndAuthRequest message. The result
// arrives on the Verify() channel as a verifyAndAuthMessageAPI event
// (Auth=true, ApiData/Challenge populated).
func (c *Client) VerifyAndAuthRequest(ctx context.Context, apiName string, apiVersion string, opaqueIsvKey string) error {
	if err := c.send(ctx, protocol.EncodeVerifyAndAuthRequest(apiName, apiVersion, opaqueIsvKey)); err != nil {
		return err
	}
	c.logger.Debug("sent verify-and-auth request", "api_name", apiName, "api_version", apiVersion)
	return nil
}

// VerifyAndAuthMessage sends a verifyAndAuthMessage message. The result
// arrives on the Verify() channel as a verifyAndAuthCompleted event
// (Auth=true, Completed=true, Successful/ErrorText populated).
func (c *Client) VerifyAndAuthMessage(ctx context.Context, apiData string, xyzResponse string) error {
	if err := c.send(ctx, protocol.EncodeVerifyAndAuthMessage(apiData, xyzResponse)); err != nil {
		return err
	}
	c.logger.Debug("sent verify-and-auth message")
	return nil
}
