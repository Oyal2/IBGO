package client

import (
	"context"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// ---------------------------------------------------------------------------
// News bulletins
// ---------------------------------------------------------------------------

// ReqNewsBulletins starts receiving IB system news bulletins. When allMsgs
// is true, all of the current day's existing bulletins are delivered in
// addition to new ones; when false, only new bulletins are delivered.
// Results arrive on the NewsBulletins() channel.
func (c *Client) ReqNewsBulletins(ctx context.Context, allMsgs bool) error {
	// Protobuf at/above MIN_SERVER_VER_PROTOBUF_NEWS_DATA (209).
	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqNewsBulletinsProto(allMsgs)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqNewsBulletins(allMsgs)); err != nil {
			return err
		}
	}
	c.logger.Debug("requested news bulletins", "all_msgs", allMsgs)
	return nil
}

// CancelNewsBulletins stops receiving IB system news bulletins.
func (c *Client) CancelNewsBulletins(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeCancelNewsBulletinsProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelNewsBulletins()); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled news bulletins")
	return nil
}

// ---------------------------------------------------------------------------
// News providers / articles
// ---------------------------------------------------------------------------

// ReqNewsProviders requests the list of news providers available to the
// account. The result arrives on the NewsProviders() channel.
func (c *Client) ReqNewsProviders(ctx context.Context) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqNewsProvidersProto()
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqNewsProviders()); err != nil {
			return err
		}
	}
	c.logger.Debug("requested news providers")
	return nil
}

// ReqNewsArticle requests the body of a news article. providerCode
// identifies the news source (see ReqNewsProviders) and articleID
// identifies the specific article (see ReqHistoricalNews). The result
// arrives on the NewsArticles() channel.
func (c *Client) ReqNewsArticle(ctx context.Context, providerCode, articleID string) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqNewsArticleProto(reqID, providerCode, articleID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqNewsArticle(c.ServerVersion(), reqID, providerCode, articleID)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested news article",
		"req_id", reqID,
		"provider_code", providerCode,
		"article_id", articleID,
	)
	return reqID, nil
}

// ReqHistoricalNews requests historical news headlines for a contract.
// providerCodes is a '+'-separated list of provider codes (see
// ReqNewsProviders); an empty string matches all providers. startDateTime
// and endDateTime use IB's "yyyy-MM-dd HH:mm:ss.0" format; only one needs
// to be set. Results arrive as a sequence of events on the
// HistoricalNews() channel; the final event has Done=true.
func (c *Client) ReqHistoricalNews(ctx context.Context, conID int,
	providerCodes, startDateTime, endDateTime string, totalResults int) (reqID int, err error) {

	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqHistoricalNewsProto(reqID, conID,
			providerCodes, startDateTime, endDateTime, totalResults)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqHistoricalNews(c.ServerVersion(), reqID, conID,
			providerCodes, startDateTime, endDateTime, totalResults)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested historical news",
		"req_id", reqID,
		"con_id", conID,
		"provider_codes", providerCodes,
	)
	return reqID, nil
}

// ---------------------------------------------------------------------------
// Wall Street Horizon (WSH) events
// ---------------------------------------------------------------------------

// WshEventData specifies the corporate-event data to request via
// ReqWshEventData. Filter is a JSON string describing the event filter
// (see IB's WSH documentation); FillWatchlist/FillPortfolio/FillCompetitors
// expand the request to the account's watchlist, portfolio, and
// competitors respectively. StartDate/EndDate use "YYYYMMDD" format.
// TotalLimit <= 0 means unlimited (unset).
type WshEventData struct {
	ConID int

	Filter          string
	FillWatchlist   bool
	FillPortfolio   bool
	FillCompetitors bool

	StartDate  string
	EndDate    string
	TotalLimit int
}

// ReqWshMetaData requests the Wall Street Horizon event-types metadata
// document. The result arrives on the Wsh() channel with IsEvent=false.
func (c *Client) ReqWshMetaData(ctx context.Context) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqWshMetaDataProto(reqID)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeReqWshMetaData(reqID)); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested WSH metadata", "req_id", reqID)
	return reqID, nil
}

// CancelWshMetaData cancels a ReqWshMetaData request.
func (c *Client) CancelWshMetaData(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeCancelWshMetaDataProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelWshMetaData(reqID)); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled WSH metadata", "req_id", reqID)
	return nil
}

// ReqWshEventData requests Wall Street Horizon corporate-event data
// described by data. The result arrives on the Wsh() channel with
// IsEvent=true.
func (c *Client) ReqWshEventData(ctx context.Context, data WshEventData) (reqID int, err error) {
	reqID = c.NextReqID()

	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeReqWshEventDataProto(reqID, data.ConID,
			data.Filter, data.FillWatchlist, data.FillPortfolio, data.FillCompetitors,
			data.StartDate, data.EndDate, data.TotalLimit)
		if err != nil {
			return 0, err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return 0, err
		}
	} else {
		msg := protocol.EncodeReqWshEventData(c.ServerVersion(), reqID, data.ConID,
			data.Filter, data.FillWatchlist, data.FillPortfolio, data.FillCompetitors,
			data.StartDate, data.EndDate, data.TotalLimit)
		if err := c.send(ctx, msg); err != nil {
			return 0, err
		}
	}

	c.logger.Debug("requested WSH event data", "req_id", reqID, "con_id", data.ConID)
	return reqID, nil
}

// CancelWshEventData cancels a ReqWshEventData request.
func (c *Client) CancelWshEventData(ctx context.Context, reqID int) error {
	if c.ServerVersion() >= protocol.MinServerVerProtobufNewsData {
		msg, err := protocol.EncodeCancelWshEventDataProto(reqID)
		if err != nil {
			return err
		}
		if err := c.sendProto(ctx, msg); err != nil {
			return err
		}
	} else {
		if err := c.send(ctx, protocol.EncodeCancelWshEventData(reqID)); err != nil {
			return err
		}
	}
	c.logger.Debug("cancelled WSH event data", "req_id", reqID)
	return nil
}
