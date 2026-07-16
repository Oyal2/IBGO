package event

import "time"

// FA delivers Financial Advisor configuration data, in response to
// RequestFA (DataType+XML populated) or ReplaceFA (ReqID+Text populated,
// Done=true, the terminal replaceFAEnd confirmation).
type FA struct {
	ReqID    int
	DataType int
	XML      string

	Text string
	Done bool

	Timestamp time.Time
}
