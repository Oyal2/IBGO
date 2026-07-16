package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/scanner"
)

// ReqScannerSubscription starts a market scanner subscription described
// by sub. Returns the request ID used to correlate incoming events.
//
// Result rows are delivered on the ScannerData() channel with matching
// ReqID; the final event of each scan snapshot has Done=true. The
// subscription streams a fresh snapshot roughly every 30 seconds until
// cancelled with CancelScannerSubscription.
func (c *Client) ReqScannerSubscription(ctx context.Context, sub scanner.Subscription) (reqID int, err error) {
	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_SCAN_DATA (210).
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeReqScannerSubscriptionProto(reqID, sub)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqScannerSubscription(c.ServerVersion(), reqID, sub)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested scanner subscription",
		"req_id", reqID,
		"instrument", sub.Instrument,
		"location_code", sub.LocationCode,
		"scan_code", sub.ScanCode,
	)

	return reqID, nil
}

// CancelScannerSubscription cancels a market scanner subscription.
func (c *Client) CancelScannerSubscription(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeCancelScannerSubscriptionProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelScannerSubscription(reqID)); err != nil {
			return err
		}
	}

	c.logger.Debug("cancelled scanner subscription", "req_id", reqID)
	return nil
}

// ReqScannerParameters requests the XML document describing all valid
// scanner instruments, location codes, and scan codes. The result
// arrives on the ScannerParams() channel.
func (c *Client) ReqScannerParameters(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeReqScannerParametersProto()
		if err != nil {
			return err
		}
		return c.sendProto(ctx, msg)
	}
	return c.send(ctx, protocol.EncodeReqScannerParameters())
}
