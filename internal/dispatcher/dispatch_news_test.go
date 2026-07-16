package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithNews() (Channels, chan event.NewsBulletin, chan event.NewsProviders,
	chan event.NewsArticle, chan event.HistoricalNews, chan event.TickNews, chan event.Wsh) {

	newsBulletins := make(chan event.NewsBulletin, 8)
	newsProviders := make(chan event.NewsProviders, 8)
	newsArticles := make(chan event.NewsArticle, 8)
	historicalNews := make(chan event.HistoricalNews, 8)
	tickNews := make(chan event.TickNews, 8)
	wsh := make(chan event.Wsh, 8)

	ch := Channels{
		Ticks:          make(chan event.Tick, 16),
		Orders:         make(chan event.Order, 16),
		Bars:           make(chan event.Bar, 16),
		Errors:         make(chan event.IBError, 16),
		Positions:      make(chan event.Position, 16),
		Account:        make(chan event.Account, 16),
		System:         make(chan event.System, 16),
		Contracts:      make(chan event.ContractDetails, 16),
		NewsBulletins:  newsBulletins,
		NewsProviders:  newsProviders,
		NewsArticles:   newsArticles,
		HistoricalNews: historicalNews,
		TickNews:       tickNews,
		Wsh:            wsh,
	}
	return ch, newsBulletins, newsProviders, newsArticles, historicalNews, tickNews, wsh
}

func TestDispatch_NewsBulletin(t *testing.T) {
	ch, newsBulletins, _, _, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// updateNewsBulletin: msgType=14, version, msgId, msgType, message,
	// originExch. The version field is hidden by Python's reflection
	// dispatch but present per EDecoder.cs NewsBulletinsEvent.
	d.Dispatch(encodeMsg(protocol.InNewsBulletins, 1, 401, 1, "Exchange closed for maintenance", "NYSE"))

	select {
	case evt := <-newsBulletins:
		if evt.MsgID != 401 || evt.MsgType != 1 || evt.Message != "Exchange closed for maintenance" || evt.OriginExch != "NYSE" {
			t.Errorf("newsBulletin = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for newsBulletin")
	}
}

func TestDispatch_NewsProviders(t *testing.T) {
	ch, _, newsProviders, _, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// newsProviders: msgType=85, count, then code/name pairs (no version field).
	d.Dispatch(encodeMsg(protocol.InNewsProviders, 2,
		"BRFG", "Briefing.com General Market Columns",
		"DJNL", "Dow Jones Newsletters"))

	select {
	case evt := <-newsProviders:
		if len(evt.Providers) != 2 ||
			evt.Providers[0].Code != "BRFG" || evt.Providers[0].Name != "Briefing.com General Market Columns" ||
			evt.Providers[1].Code != "DJNL" || evt.Providers[1].Name != "Dow Jones Newsletters" {
			t.Errorf("newsProviders = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for newsProviders")
	}
}

func TestDispatch_NewsArticle(t *testing.T) {
	ch, _, _, newsArticles, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// newsArticle: msgType=83, reqId, articleType, articleText (no version field).
	d.Dispatch(encodeMsg(protocol.InNewsArticle, 301, 0, "<html>Article body</html>"))

	select {
	case evt := <-newsArticles:
		if evt.ReqID != 301 || evt.ArticleType != 0 || evt.ArticleText != "<html>Article body</html>" {
			t.Errorf("newsArticle = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for newsArticle")
	}
}

func TestDispatch_HistoricalNews(t *testing.T) {
	ch, _, _, _, historicalNews, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// historicalNews: msgType=86, reqId, time, providerCode, articleId,
	// headline (no version field).
	d.Dispatch(encodeMsg(protocol.InHistoricalNews, 302,
		"2024-01-01 09:30:00.0", "BRFG", "BRFG$0abc12345", "Market opens higher"))

	select {
	case evt := <-historicalNews:
		if evt.ReqID != 302 || evt.Time != "2024-01-01 09:30:00.0" || evt.ProviderCode != "BRFG" ||
			evt.ArticleID != "BRFG$0abc12345" || evt.Headline != "Market opens higher" || evt.Done {
			t.Errorf("historicalNews = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalNews")
	}
}

func TestDispatch_HistoricalNewsEnd(t *testing.T) {
	ch, _, _, _, historicalNews, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// historicalNewsEnd: msgType=87, reqId, hasMore (no version field).
	d.Dispatch(encodeMsg(protocol.InHistoricalNewsEnd, 302, 1))

	select {
	case evt := <-historicalNews:
		if evt.ReqID != 302 || !evt.HasMore || !evt.Done {
			t.Errorf("historicalNewsEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalNewsEnd")
	}
}

func TestDispatch_TickNews(t *testing.T) {
	ch, _, _, _, _, tickNews, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// tickNews: msgType=84, reqId, timeStamp(epoch ms), providerCode,
	// articleId, headline, extraData (no version field).
	d.Dispatch(encodeMsg(protocol.InTickNews, 401, int64(1704100200000),
		"BRFG", "BRFG$0def67890", "AAPL upgraded to buy", "extra"))

	select {
	case evt := <-tickNews:
		if evt.ReqID != 401 || evt.TimeStamp != 1704100200000 || evt.ProviderCode != "BRFG" ||
			evt.ArticleID != "BRFG$0def67890" || evt.Headline != "AAPL upgraded to buy" || evt.ExtraData != "extra" {
			t.Errorf("tickNews = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickNews")
	}
}

func TestDispatch_WshMetaData(t *testing.T) {
	ch, _, _, _, _, _, wsh := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// wshMetaData: msgType=104, reqId, dataJson (no version field).
	d.Dispatch(encodeMsg(protocol.InWshMetaData, 303, `{"event_types":[]}`))

	select {
	case evt := <-wsh:
		if evt.ReqID != 303 || evt.IsEvent || evt.DataJSON != `{"event_types":[]}` {
			t.Errorf("wshMetaData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for wshMetaData")
	}
}

func TestDispatch_WshEventData(t *testing.T) {
	ch, _, _, _, _, _, wsh := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// wshEventData: msgType=105, reqId, dataJson (no version field).
	d.Dispatch(encodeMsg(protocol.InWshEventData, 304, `{"data":[{"conid":8314}]}`))

	select {
	case evt := <-wsh:
		if evt.ReqID != 304 || !evt.IsEvent || evt.DataJSON != `{"data":[{"conid":8314}]}` {
			t.Errorf("wshEventData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for wshEventData")
	}
}
