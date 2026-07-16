package event

import "time"

// FundamentalData carries the raw XML report returned by IB's
// reqFundamentalData request.
//
// IB delivers fundamental data as a Refinitiv/Reuters XML document.
// The structure varies by report type:
//
//   - "ReportSnapshot"       — Company overview, key stats, ETF fund info (AUM)
//   - "ReportsFinSummary"    — Financial summary (income, balance, cash flow)
//   - "ReportsFinStatements" — Full financial statements
//   - "ReportsOwnership"     — Institutional and insider ownership
//   - "RESC"                 — Analyst estimates and recommendations
//   - "CalendarReport"       — Earnings calendar
//
// Requires an active Refinitiv fundamental data subscription on your
// IB account. Without it IB returns error code 430.
type FundamentalData struct {
	ReqID     int
	Data      string    // Raw Refinitiv/Reuters XML document.
	Timestamp time.Time // When the client received this response.
}
