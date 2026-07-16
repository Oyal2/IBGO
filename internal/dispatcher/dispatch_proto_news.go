package dispatcher

import (
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the NEWS & WSH-family incoming protobuf decoders (tier
// 209): decoder.py processNewsBulletinMsgProtoBuf,
// processNewsArticleMsgProtoBuf, processNewsProvidersMsgProtoBuf,
// processHistoricalNewsMsgProtoBuf, processHistoricalNewsEndMsgProtoBuf,
// processWshMetaDataMsgProtoBuf, and processWshEventDataMsgProtoBuf.
//
// Absent-field convention: every field here is a proto3 optional whose
// official decoder falls back to a zero-ish default (0/""/false) when
// HasField is false — the generated Get*() accessors already return that
// same zero value for an absent field, so each decoder below reads fields
// directly through Get*() with no extra nil-handling, matching the legacy
// handler's own defaults in internal/dispatcher/dispatch.go exactly.

// handleNewsBulletinProto mirrors decoder.py processNewsBulletinMsgProtoBuf
// (IN 14, NEWS_BULLETINS).
func (md *MessageDispatcher) handleNewsBulletinProto(body []byte) {
	var msg protopb.NewsBulletin
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal NewsBulletin proto", "err", err)
		return
	}
	send(md.ctx, md.ch.NewsBulletins, event.NewsBulletin{
		MsgID:      int(msg.GetNewsMsgId()),
		MsgType:    int(msg.GetNewsMsgType()),
		Message:    msg.GetNewsMessage(),
		OriginExch: msg.GetOriginatingExch(),
		Timestamp:  time.Now(),
	})
}

// handleNewsProvidersProto mirrors decoder.py processNewsProvidersMsgProtoBuf
// (IN 85, NEWS_PROVIDERS).
func (md *MessageDispatcher) handleNewsProvidersProto(body []byte) {
	var msg protopb.NewsProviders
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal NewsProviders proto", "err", err)
		return
	}

	providers := make([]event.NewsProvider, 0, len(msg.GetNewsProviders()))
	for _, p := range msg.GetNewsProviders() {
		providers = append(providers, event.NewsProvider{
			Code: p.GetProviderCode(),
			Name: p.GetProviderName(),
		})
	}

	send(md.ctx, md.ch.NewsProviders, event.NewsProviders{
		Providers: providers,
		Timestamp: time.Now(),
	})
}

// handleNewsArticleProto mirrors decoder.py processNewsArticleMsgProtoBuf
// (IN 83, NEWS_ARTICLE).
func (md *MessageDispatcher) handleNewsArticleProto(body []byte) {
	var msg protopb.NewsArticle
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal NewsArticle proto", "err", err)
		return
	}
	send(md.ctx, md.ch.NewsArticles, event.NewsArticle{
		ReqID:       int(msg.GetReqId()),
		ArticleType: int(msg.GetArticleType()),
		ArticleText: msg.GetArticleText(),
		Timestamp:   time.Now(),
	})
}

// handleHistoricalNewsProto mirrors decoder.py
// processHistoricalNewsMsgProtoBuf (IN 86, HISTORICAL_NEWS). One event per
// headline row.
func (md *MessageDispatcher) handleHistoricalNewsProto(body []byte) {
	var msg protopb.HistoricalNews
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalNews proto", "err", err)
		return
	}
	send(md.ctx, md.ch.HistoricalNews, event.HistoricalNews{
		ReqID:        int(msg.GetReqId()),
		Time:         msg.GetTime(),
		ProviderCode: msg.GetProviderCode(),
		ArticleID:    msg.GetArticleId(),
		Headline:     msg.GetHeadline(),
		Timestamp:    time.Now(),
	})
}

// handleHistoricalNewsEndProto mirrors decoder.py
// processHistoricalNewsEndMsgProtoBuf (IN 87, HISTORICAL_NEWS_END). Terminal
// event of a ReqHistoricalNews request; hasMore reports whether more
// results exist beyond totalResults.
func (md *MessageDispatcher) handleHistoricalNewsEndProto(body []byte) {
	var msg protopb.HistoricalNewsEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal HistoricalNewsEnd proto", "err", err)
		return
	}
	send(md.ctx, md.ch.HistoricalNews, event.HistoricalNews{
		ReqID:     int(msg.GetReqId()),
		HasMore:   msg.GetHasMore(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleWshMetaDataProto mirrors decoder.py processWshMetaDataMsgProtoBuf
// (IN 104, WSH_META_DATA).
func (md *MessageDispatcher) handleWshMetaDataProto(body []byte) {
	var msg protopb.WshMetaData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal WshMetaData proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Wsh, event.Wsh{
		ReqID:     int(msg.GetReqId()),
		IsEvent:   false,
		DataJSON:  msg.GetDataJson(),
		Timestamp: time.Now(),
	})
}

// handleWshEventDataProto mirrors decoder.py processWshEventDataMsgProtoBuf
// (IN 105, WSH_EVENT_DATA).
func (md *MessageDispatcher) handleWshEventDataProto(body []byte) {
	var msg protopb.WshEventData
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal WshEventData proto", "err", err)
		return
	}
	send(md.ctx, md.ch.Wsh, event.Wsh{
		ReqID:     int(msg.GetReqId()),
		IsEvent:   true,
		DataJSON:  msg.GetDataJson(),
		Timestamp: time.Now(),
	})
}
