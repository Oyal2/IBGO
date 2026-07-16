package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// TestDispatchProto_NewsBulletin decodes a protobuf NewsBulletin (IN 14)
// and asserts the mapped event.NewsBulletin fields.
func TestDispatchProto_NewsBulletin(t *testing.T) {
	ch, newsBulletins, _, _, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.NewsBulletin{
		NewsMsgId:       proto.Int32(401),
		NewsMsgType:     proto.Int32(1),
		NewsMessage:     proto.String("Exchange closed for maintenance"),
		OriginatingExch: proto.String("NYSE"),
	}
	d.Dispatch(protoMsg(t, protocol.InNewsBulletins, msg))

	select {
	case evt := <-newsBulletins:
		if evt.MsgID != 401 || evt.MsgType != 1 || evt.Message != "Exchange closed for maintenance" || evt.OriginExch != "NYSE" {
			t.Errorf("newsBulletin = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for newsBulletin")
	}
}

// TestDispatchProto_NewsProviders decodes a protobuf NewsProviders (IN 85)
// and asserts the mapped provider list.
func TestDispatchProto_NewsProviders(t *testing.T) {
	ch, _, newsProviders, _, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.NewsProviders{
		NewsProviders: []*protopb.NewsProvider{
			{ProviderCode: proto.String("BRFG"), ProviderName: proto.String("Briefing.com General Market Columns")},
			{ProviderCode: proto.String("DJNL"), ProviderName: proto.String("Dow Jones Newsletters")},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InNewsProviders, msg))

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

// TestDispatchProto_NewsProviders_Empty decodes a protobuf NewsProviders
// with no providers and asserts an empty (not nil-panicking) slice.
func TestDispatchProto_NewsProviders_Empty(t *testing.T) {
	ch, _, newsProviders, _, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InNewsProviders, &protopb.NewsProviders{}))

	select {
	case evt := <-newsProviders:
		if len(evt.Providers) != 0 {
			t.Errorf("newsProviders = %+v, want empty", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for empty newsProviders")
	}
}

// TestDispatchProto_NewsArticle decodes a protobuf NewsArticle (IN 83) and
// asserts the mapped event.NewsArticle fields.
func TestDispatchProto_NewsArticle(t *testing.T) {
	ch, _, _, newsArticles, _, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.NewsArticle{
		ReqId:       proto.Int32(301),
		ArticleType: proto.Int32(0),
		ArticleText: proto.String("<html>Article body</html>"),
	}
	d.Dispatch(protoMsg(t, protocol.InNewsArticle, msg))

	select {
	case evt := <-newsArticles:
		if evt.ReqID != 301 || evt.ArticleType != 0 || evt.ArticleText != "<html>Article body</html>" {
			t.Errorf("newsArticle = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for newsArticle")
	}
}

// TestDispatchProto_HistoricalNews decodes a protobuf HistoricalNews
// (IN 86) and asserts the mapped headline row.
func TestDispatchProto_HistoricalNews(t *testing.T) {
	ch, _, _, _, historicalNews, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.HistoricalNews{
		ReqId:        proto.Int32(302),
		Time:         proto.String("2024-01-01 09:30:00.0"),
		ProviderCode: proto.String("BRFG"),
		ArticleId:    proto.String("BRFG$0abc12345"),
		Headline:     proto.String("Market opens higher"),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalNews, msg))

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

// TestDispatchProto_HistoricalNewsEnd decodes a protobuf HistoricalNewsEnd
// (IN 87) and asserts the terminal Done/HasMore event.
func TestDispatchProto_HistoricalNewsEnd(t *testing.T) {
	ch, _, _, _, historicalNews, _, _ := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.HistoricalNewsEnd{
		ReqId:   proto.Int32(302),
		HasMore: proto.Bool(true),
	}
	d.Dispatch(protoMsg(t, protocol.InHistoricalNewsEnd, msg))

	select {
	case evt := <-historicalNews:
		if evt.ReqID != 302 || !evt.HasMore || !evt.Done {
			t.Errorf("historicalNewsEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for historicalNewsEnd")
	}
}

// TestDispatchProto_WshMetaData decodes a protobuf WshMetaData (IN 104)
// and asserts IsEvent=false.
func TestDispatchProto_WshMetaData(t *testing.T) {
	ch, _, _, _, _, _, wsh := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.WshMetaData{
		ReqId:    proto.Int32(303),
		DataJson: proto.String(`{"event_types":[]}`),
	}
	d.Dispatch(protoMsg(t, protocol.InWshMetaData, msg))

	select {
	case evt := <-wsh:
		if evt.ReqID != 303 || evt.IsEvent || evt.DataJSON != `{"event_types":[]}` {
			t.Errorf("wshMetaData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for wshMetaData")
	}
}

// TestDispatchProto_WshEventData decodes a protobuf WshEventData (IN 105)
// and asserts IsEvent=true.
func TestDispatchProto_WshEventData(t *testing.T) {
	ch, _, _, _, _, _, wsh := testChannelsWithNews()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufNewsData, testLogger(), Callbacks{})

	msg := &protopb.WshEventData{
		ReqId:    proto.Int32(304),
		DataJson: proto.String(`{"data":[{"conid":8314}]}`),
	}
	d.Dispatch(protoMsg(t, protocol.InWshEventData, msg))

	select {
	case evt := <-wsh:
		if evt.ReqID != 304 || !evt.IsEvent || evt.DataJSON != `{"data":[{"conid":8314}]}` {
			t.Errorf("wshEventData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for wshEventData")
	}
}
