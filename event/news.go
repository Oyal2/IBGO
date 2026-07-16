package event

import "time"

// NewsBulletin is an IB system news bulletin delivered after
// ReqNewsBulletins (the official updateNewsBulletin callback). MsgType is
// 1 (regular bulletin), 2 (exchange no longer available for trading), or
// 3 (exchange available for trading again).
type NewsBulletin struct {
	MsgID      int
	MsgType    int
	Message    string
	OriginExch string

	Timestamp time.Time
}

// NewsProvider is one news source available to the account (e.g. Briefing.com).
type NewsProvider struct {
	Code string
	Name string
}

// NewsProviders delivers the full list of news providers available to the
// account, in response to ReqNewsProviders.
type NewsProviders struct {
	Providers []NewsProvider
	Timestamp time.Time
}

// NewsArticle delivers the body of a news article requested via
// ReqNewsArticle. ArticleType is 0 for plain text/HTML, 1 for a binary/PDF
// article (ArticleText then carries a base64-encoded payload).
type NewsArticle struct {
	ReqID       int
	ArticleType int
	ArticleText string

	Timestamp time.Time
}

// HistoricalNews is one headline from a ReqHistoricalNews request. The
// final event of a request has Done=true and no headline data; HasMore
// reports whether more historical results exist beyond the requested
// totalResults (carried on the terminal historicalNewsEnd message).
type HistoricalNews struct {
	ReqID int

	Time         string
	ProviderCode string
	ArticleID    string
	Headline     string

	Done    bool
	HasMore bool

	Timestamp time.Time
}

// TickNews is a real-time news headline tied to a market data subscription
// (tickType NEWS on the tick-by-tick feed). TimeStamp is the article's
// epoch time in milliseconds, as delivered on the wire.
type TickNews struct {
	ReqID     int
	TimeStamp int64

	ProviderCode string
	ArticleID    string
	Headline     string
	ExtraData    string

	Timestamp time.Time
}

// Wsh delivers a Wall Street Horizon (WSH) response: either the event-types
// metadata document (ReqWshMetaData, IsEvent=false) or the corporate-event
// data for a contract (ReqWshEventData, IsEvent=true). DataJSON carries the
// raw JSON payload verbatim.
type Wsh struct {
	ReqID    int
	IsEvent  bool
	DataJSON string

	Timestamp time.Time
}
