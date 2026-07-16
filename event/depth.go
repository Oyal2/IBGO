package event

import (
	"time"

	"github.com/Oyal2/IBGO/decimal"
)

// Market depth operation codes (MarketDepth.Operation).
const (
	DepthInsert = 0
	DepthUpdate = 1
	DepthDelete = 2
)

// Market depth side codes (MarketDepth.Side).
const (
	DepthAsk = 0
	DepthBid = 1
)

// MarketDepth is one order-book update from ReqMktDepth, mirroring the
// official updateMktDepth/updateMktDepthL2 callbacks. L2 updates carry
// the market maker and set IsL2.
type MarketDepth struct {
	ReqID     int
	Position  int // Row in the book being updated.
	Operation int // DepthInsert, DepthUpdate, or DepthDelete.
	Side      int // DepthAsk or DepthBid.
	Price     float64
	Size      decimal.Decimal

	// L2 fields (updateMktDepthL2 only).
	IsL2         bool
	MarketMaker  string
	IsSmartDepth bool

	Timestamp time.Time
}

// DepthMktDataDescription describes one exchange offering market depth,
// as returned by ReqMktDepthExchanges.
type DepthMktDataDescription struct {
	Exchange        string
	SecType         string
	ListingExch     string
	ServiceDataType string
	AggGroup        int
}

// DepthExchanges delivers the ReqMktDepthExchanges response.
type DepthExchanges struct {
	Descriptions []DepthMktDataDescription
	Timestamp    time.Time
}
