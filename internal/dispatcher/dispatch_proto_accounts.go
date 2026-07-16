package dispatcher

import (
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the ACCOUNTS & POSITIONS-family incoming protobuf
// decoders (tier 207): decoder.py processAccountValueMsgProtoBuf,
// processPortfolioValueMsgProtoBuf, processAcctUpdateTimeMsgProtoBuf,
// processAccountDataEndMsgProtoBuf, processManagedAccountsMsgProtoBuf,
// processPositionMsgProtoBuf, processPositionEndMsgProtoBuf,
// processAccountSummaryMsgProtoBuf, processAccountSummaryEndMsgProtoBuf,
// processPositionMultiMsgProtoBuf, processPositionMultiEndMsgProtoBuf,
// processAccountUpdateMultiMsgProtoBuf and
// processAccountUpdateMultiEndMsgProtoBuf.
//
// Two contrasting conventions to preserve exactly:
//   - AccountValue.value, AccountSummary.value, AccountUpdateMulti.value are
//     proto string fields and stay raw strings at decode time (never parsed
//     as Decimal), matching the legacy handleAccountValue /
//     handleAccountSummary / handleAccountUpdateMulti handlers, which also
//     carry these as plain dec.String() reads into event.Account.Value /
//     event.AccountSummary.Value / event.AccountMulti.Value.
//   - PortfolioValue.position, Position.position, PositionMulti.position
//     ARE proto string fields but decode to decimal.Decimal (absent -> the
//     zero value "", which is decimal.Unset — the same sentinel the legacy
//     dec.Decimal() reader produces for an empty wire field), matching
//     handlePortfolioValue / handlePositionData / handlePositionMulti.
//
// ManagedAccounts.accountsList is a single comma-separated string field
// (not a repeated proto type); handleManagedAccountsProto reuses the same
// comma-split/trim logic as the legacy handleManagedAccounts so both paths
// feed OnManagedAccounts identically parsed accounts and the same raw
// System.Message string.

// handleAccountValueProto mirrors decoder.py processAccountValueMsgProtoBuf
// (IN 6, ACCT_VALUE).
func (md *MessageDispatcher) handleAccountValueProto(body []byte) {
	var msg protopb.AccountValue
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountValue proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Account, event.Account{
		Key:      msg.GetKey(),
		Value:    msg.GetValue(), // raw string, never parsed as Decimal
		Currency: msg.GetCurrency(),
		Account:  msg.GetAccountName(),
	})
}

// handlePortfolioValueProto mirrors decoder.py
// processPortfolioValueMsgProtoBuf (IN 7, PORTFOLIO_VALUE): the official
// handler returns early (delivering nothing) when the contract sub-message
// is absent.
func (md *MessageDispatcher) handlePortfolioValueProto(body []byte) {
	var msg protopb.PortfolioValue
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PortfolioValue proto", "err", err)
		return
	}
	if msg.GetContract() == nil {
		return
	}
	con := decodeContractProto(msg.GetContract())

	send(md.ctx, md.ch.Portfolio, event.Portfolio{
		Account:       msg.GetAccountName(),
		ConID:         con.ConID,
		Symbol:        con.Symbol,
		SecType:       con.SecType,
		Exchange:      con.Exchange,
		Currency:      con.Currency,
		Quantity:      decimal.Decimal(msg.GetPosition()), // absent -> Unset
		MarketPrice:   msg.GetMarketPrice(),
		MarketValue:   msg.GetMarketValue(),
		AvgCost:       msg.GetAverageCost(),
		UnrealizedPNL: msg.GetUnrealizedPNL(),
		RealizedPNL:   msg.GetRealizedPNL(),
	})
}

// handleAcctUpdateTimeProto mirrors decoder.py processAcctUpdateTimeMsgProtoBuf
// (IN 8, ACCT_UPDATE_TIME).
func (md *MessageDispatcher) handleAcctUpdateTimeProto(body []byte) {
	var msg protopb.AccountUpdateTime
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountUpdateTime proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Account, event.Account{
		Key:   "AccountTime",
		Value: msg.GetTimeStamp(),
	})
}

// handleAccountDataEndProto mirrors decoder.py
// processAccountDataEndMsgProtoBuf (IN 54, ACCT_DOWNLOAD_END).
func (md *MessageDispatcher) handleAccountDataEndProto(body []byte) {
	var msg protopb.AccountDataEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountDataEnd proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Account, event.Account{
		Account: msg.GetAccountName(),
		Done:    true,
	})
}

// handleManagedAccountsProto mirrors decoder.py
// processManagedAccountsMsgProtoBuf (IN 15, MANAGED_ACCTS). accountsList is
// a single comma-separated string field on the wire (not a repeated proto
// type); the parsed-slice / raw-string split matches handleManagedAccounts
// exactly so both paths deliver identical downstream data.
func (md *MessageDispatcher) handleManagedAccountsProto(body []byte) {
	var msg protopb.ManagedAccounts
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ManagedAccounts proto", "err", err)
		return
	}
	raw := msg.GetAccountsList()

	md.logger.Debug("managed accounts", "accounts", raw)

	var accounts []string
	for _, a := range strings.Split(raw, ",") {
		a = strings.TrimSpace(a)
		if a != "" {
			accounts = append(accounts, a)
		}
	}

	if md.cb.OnManagedAccounts != nil {
		md.cb.OnManagedAccounts(accounts)
	}

	send(md.ctx, md.ch.System, event.System{
		Type: event.SystemTypeConnected, Message: raw,
		Timestamp: time.Now(),
	})
}

// handlePositionProto mirrors decoder.py processPositionMsgProtoBuf
// (IN 61, POSITION_DATA): the official handler returns early (delivering
// nothing) when the contract sub-message is absent.
func (md *MessageDispatcher) handlePositionProto(body []byte) {
	var msg protopb.Position
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal Position proto", "err", err)
		return
	}
	if msg.GetContract() == nil {
		return
	}
	con := decodeContractProto(msg.GetContract())

	send(md.ctx, md.ch.Positions, event.Position{
		Account:                      msg.GetAccount(),
		ConID:                        con.ConID,
		LastTradeDateOrContractMonth: con.LastTradeDateOrContractMonth,
		Strike:                       con.Strike,
		Right:                        con.Right,
		Multiplier:                   con.Multiplier,
		Symbol:                       con.Symbol,
		LocalSymbol:                  con.LocalSymbol,
		TradingClass:                 con.TradingClass,
		SecType:                      con.SecType,
		Exchange:                     con.Exchange,
		Currency:                     con.Currency,
		Quantity:                     decimal.Decimal(msg.GetPosition()), // absent -> Unset
		AvgCost:                      msg.GetAvgCost(),
		Done:                         false,
	})
}

// handlePositionEndProto mirrors decoder.py processPositionEndMsgProtoBuf
// (IN 62, POSITION_END). PositionEnd carries zero fields; it is still
// parsed (a no-op) before firing the zero-arg completion event.
func (md *MessageDispatcher) handlePositionEndProto(body []byte) {
	var msg protopb.PositionEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PositionEnd proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Positions, event.Position{Done: true})
}

// handleAccountSummaryProto mirrors decoder.py
// processAccountSummaryMsgProtoBuf (IN 63, ACCOUNT_SUMMARY).
func (md *MessageDispatcher) handleAccountSummaryProto(body []byte) {
	var msg protopb.AccountSummary
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountSummary proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.AccountSummary, event.AccountSummary{
		ReqID:    reqID,
		Account:  msg.GetAccount(),
		Tag:      msg.GetTag(),
		Value:    msg.GetValue(), // raw string, never parsed as Decimal
		Currency: msg.GetCurrency(),
	})
}

// handleAccountSummaryEndProto mirrors decoder.py
// processAccountSummaryEndMsgProtoBuf (IN 64, ACCOUNT_SUMMARY_END).
func (md *MessageDispatcher) handleAccountSummaryEndProto(body []byte) {
	var msg protopb.AccountSummaryEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountSummaryEnd proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.AccountSummary, event.AccountSummary{
		ReqID: reqID, Done: true,
	})
}

// handlePositionMultiProto mirrors decoder.py
// processPositionMultiMsgProtoBuf (IN 71, POSITION_MULTI): the official
// handler returns early (delivering nothing) when the contract sub-message
// is absent.
func (md *MessageDispatcher) handlePositionMultiProto(body []byte) {
	var msg protopb.PositionMulti
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PositionMulti proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	if msg.GetContract() == nil {
		return
	}
	con := decodeContractProto(msg.GetContract())

	send(md.ctx, md.ch.PositionsMulti, event.PositionMulti{
		ReqID:                        reqID,
		Account:                      msg.GetAccount(),
		ModelCode:                    msg.GetModelCode(),
		ConID:                        con.ConID,
		Symbol:                       con.Symbol,
		SecType:                      con.SecType,
		LastTradeDateOrContractMonth: con.LastTradeDateOrContractMonth,
		Strike:                       con.Strike,
		Right:                        con.Right,
		Multiplier:                   con.Multiplier,
		Exchange:                     con.Exchange,
		Currency:                     con.Currency,
		LocalSymbol:                  con.LocalSymbol,
		TradingClass:                 con.TradingClass,
		Position:                     decimal.Decimal(msg.GetPosition()), // absent -> Unset
		AvgCost:                      msg.GetAvgCost(),
		Timestamp:                    time.Now(),
	})
}

// handlePositionMultiEndProto mirrors decoder.py
// processPositionMultiEndMsgProtoBuf (IN 72, POSITION_MULTI_END).
func (md *MessageDispatcher) handlePositionMultiEndProto(body []byte) {
	var msg protopb.PositionMultiEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal PositionMultiEnd proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.PositionsMulti, event.PositionMulti{
		ReqID:     reqID,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// handleAccountUpdateMultiProto mirrors decoder.py
// processAccountUpdateMultiMsgProtoBuf (IN 73, ACCOUNT_UPDATE_MULTI).
func (md *MessageDispatcher) handleAccountUpdateMultiProto(body []byte) {
	var msg protopb.AccountUpdateMulti
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountUpdateMulti proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.AccountMulti, event.AccountMulti{
		ReqID:     reqID,
		Account:   msg.GetAccount(),
		ModelCode: msg.GetModelCode(),
		Key:       msg.GetKey(),
		Value:     msg.GetValue(), // raw string, never parsed as Decimal
		Currency:  msg.GetCurrency(),
		Timestamp: time.Now(),
	})
}

// handleAccountUpdateMultiEndProto mirrors decoder.py
// processAccountUpdateMultiEndMsgProtoBuf (IN 74, ACCOUNT_UPDATE_MULTI_END).
func (md *MessageDispatcher) handleAccountUpdateMultiEndProto(body []byte) {
	var msg protopb.AccountUpdateMultiEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal AccountUpdateMultiEnd proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.AccountMulti, event.AccountMulti{
		ReqID:     reqID,
		Done:      true,
		Timestamp: time.Now(),
	})
}
