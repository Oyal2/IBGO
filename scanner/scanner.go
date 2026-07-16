// Package scanner defines the Subscription type used to parameterize
// market scanner requests (ReqScannerSubscription).
package scanner

// Subscription filters a market scanner request. Zero values mean
// "no filter": 0 for the numeric bounds and "" for strings.
type Subscription struct {
	NumberOfRows int    // 0 = IB default
	Instrument   string // e.g. "STK"
	LocationCode string // e.g. "STK.US.MAJOR"
	ScanCode     string // e.g. "TOP_PERC_GAIN"

	AbovePrice     float64
	BelowPrice     float64
	AboveVolume    int
	MarketCapAbove float64
	MarketCapBelow float64

	MoodyRatingAbove string
	MoodyRatingBelow string
	SPRatingAbove    string
	SPRatingBelow    string

	MaturityDateAbove string
	MaturityDateBelow string
	CouponRateAbove   float64
	CouponRateBelow   float64

	ExcludeConvertible       bool
	AverageOptionVolumeAbove int

	ScannerSettingPairs string // e.g. "Annual,true"
	StockTypeFilter     string // "ALL", "STOCK", "ETF"
}
