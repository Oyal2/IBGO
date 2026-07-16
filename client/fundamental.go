package client

import (
	"context"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protocol"
)

// ReqFundamentalData requests a Refinitiv/Reuters fundamental data report for
// the given contract. Returns the request ID used to correlate incoming events.
//
// Events are delivered on the FundamentalData() channel with matching ReqID.
// The response is a raw XML document — parse it with encoding/xml or a similar
// package. The XML structure varies by report type.
//
// reportType selects the report:
//
//   - "ReportSnapshot"       — Company overview, key ratios, ETF fund info (AUM)
//   - "ReportsFinSummary"    — Financial summary (income, balance sheet, cash flow)
//   - "ReportsFinStatements" — Full GAAP financial statements
//   - "ReportsOwnership"     — Institutional and insider ownership
//   - "RESC"                 — Analyst estimates and recommendations
//   - "CalendarReport"       — Earnings and dividend calendar
//
// Requires an active Refinitiv fundamental data subscription on your IB account.
// Without the subscription IB returns error code 430 on the Errors() channel.
func (c *Client) ReqFundamentalData(ctx context.Context, con contract.Contract, reportType string) (reqID int, err error) {
	reqID = c.NextReqID()

	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_SCAN_DATA (210).
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeReqFundamentalDataProto(reqID, con, reportType)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqFundamentalData(
			reqID,
			con.ConID,
			con.Symbol,
			con.SecType,
			con.Exchange,
			con.PrimaryExchange,
			con.Currency,
			con.LocalSymbol,
			reportType,
		)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested fundamental data",
		"req_id", reqID,
		"symbol", con.Symbol,
		"report_type", reportType,
	)

	return reqID, nil
}

// CancelFundamentalData cancels a fundamental data request.
func (c *Client) CancelFundamentalData(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufScanData {
		msg, err := protocol.EncodeCancelFundamentalDataProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		msg := protocol.EncodeCancelFundamentalData(reqID)
		if err := c.send(ctx, msg); err != nil {
			return err
		}
	}

	c.logger.Debug("cancelled fundamental data", "req_id", reqID)
	return nil
}
