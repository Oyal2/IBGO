package dispatcher

import (
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/twsconfig"
)

// This file ports the CONFIG-family incoming protobuf decoders:
// processConfigResponseProtoBuf (IN 110, CONFIG_RESPONSE) and
// processUpdateConfigResponseProtoBuf (IN 111, UPDATE_CONFIG_RESPONSE).
// Both are delivered on the System() channel as SystemTypeConfig /
// SystemTypeConfigUpdate events, matching the precedent set by the
// tier-212 UserInfo response (a singleton request/response pair with no
// dedicated channel of its own).
//
// The official decoder.py handlers for these two messages are trivial
// (ParseFromString + a single wrapper callback passing the whole proto
// through unparsed — see decoder.py:2653/2659); there is no official
// field-by-field decode reference to port, so the mapping below (proto
// pointer present -> Go field set; absent -> Go zero value) follows this
// codebase's established HasField/Get* convention for consistency.

func lockAndExitFromProto(p *protopb.LockAndExitConfig) *twsconfig.LockAndExit {
	if p == nil {
		return nil
	}
	return &twsconfig.LockAndExit{
		AutoLogoffTime:   p.GetAutoLogoffTime(),
		AutoLogoffPeriod: p.GetAutoLogoffPeriod(),
		AutoLogoffType:   p.GetAutoLogoffType(),
	}
}

func messagesFromProto(ps []*protopb.MessageConfig) []twsconfig.Message {
	if len(ps) == 0 {
		return nil
	}
	out := make([]twsconfig.Message, 0, len(ps))
	for _, p := range ps {
		out = append(out, twsconfig.Message{
			ID:            int(p.GetId()),
			Title:         p.GetTitle(),
			Message:       p.GetMessage(),
			DefaultAction: p.GetDefaultAction(),
			Enabled:       p.GetEnabled(),
		})
	}
	return out
}

func apiPrecautionsFromProto(p *protopb.ApiPrecautionsConfig) twsconfig.ApiPrecautions {
	if p == nil {
		return twsconfig.ApiPrecautions{}
	}
	return twsconfig.ApiPrecautions{
		BypassOrderPrecautions:            p.GetBypassOrderPrecautions(),
		BypassBondWarning:                 p.GetBypassBondWarning(),
		BypassNegativeYieldConfirmation:   p.GetBypassNegativeYieldConfirmation(),
		BypassCalledBondWarning:           p.GetBypassCalledBondWarning(),
		BypassSameActionPairTradeWarning:  p.GetBypassSameActionPairTradeWarning(),
		BypassFlaggedAccountsWarning:      p.GetBypassFlaggedAccountsWarning(),
		BypassPriceBasedVolatilityWarning: p.GetBypassPriceBasedVolatilityWarning(),
		BypassRedirectOrderWarning:        p.GetBypassRedirectOrderWarning(),
		BypassNoOverfillProtection:        p.GetBypassNoOverfillProtection(),
		BypassRouteMarketableToBBO:        p.GetBypassRouteMarketableToBBO(),
	}
}

func apiSettingsFromProto(p *protopb.ApiSettingsConfig) twsconfig.ApiSettings {
	if p == nil {
		return twsconfig.ApiSettings{}
	}
	return twsconfig.ApiSettings{
		ReadOnlyApi:                             p.GetReadOnlyApi(),
		TotalQuantityForMutualFunds:             p.GetTotalQuantityForMutualFunds(),
		DownloadOpenOrdersOnConnection:          p.GetDownloadOpenOrdersOnConnection(),
		IncludeVirtualFxPositions:               p.GetIncludeVirtualFxPositions(),
		PrepareDailyPnL:                         p.GetPrepareDailyPnL(),
		SendStatusUpdatesForVolatilityOrders:    p.GetSendStatusUpdatesForVolatilityOrders(),
		EncodeApiMessages:                       p.GetEncodeApiMessages(),
		SocketPort:                              int(p.GetSocketPort()),
		UseNegativeAutoRange:                    p.GetUseNegativeAutoRange(),
		CreateApiMessageLogFile:                 p.GetCreateApiMessageLogFile(),
		IncludeMarketDataInLogFile:              p.GetIncludeMarketDataInLogFile(),
		ExposeTradingScheduleToApi:              p.GetExposeTradingScheduleToApi(),
		SplitInsuredDepositFromCashBalance:      p.GetSplitInsuredDepositFromCashBalance(),
		SendZeroPositionsForTodayOnly:           p.GetSendZeroPositionsForTodayOnly(),
		LetApiAccountRequestsSwitchSubscription: p.GetLetApiAccountRequestsSwitchSubscription(),
		UseAccountGroupsWithAllocationMethods:   p.GetUseAccountGroupsWithAllocationMethods(),
		LoggingLevel:                            p.GetLoggingLevel(),
		MasterClientID:                          int(p.GetMasterClientId()),
		BulkDataTimeout:                         int(p.GetBulkDataTimeout()),
		ComponentExchSeparator:                  p.GetComponentExchSeparator(),
		ShowForexDataIn1_10Pips:                 p.GetShowForexDataIn1_10Pips(),
		AllowForexTradingIn1_10Pips:             p.GetAllowForexTradingIn1_10Pips(),
		RoundAccountValuesToNearestWholeNumber:  p.GetRoundAccountValuesToNearestWholeNumber(),
		SendMarketDataInLotsForUsStocks:         p.GetSendMarketDataInLotsForUsStocks(),
		ShowAdvancedOrderRejectInUI:             p.GetShowAdvancedOrderRejectInUi(),
		RejectMessagesAboveMaxRate:              p.GetRejectMessagesAboveMaxRate(),
		MaintainConnectionOnIncorrectFields:     p.GetMaintainConnectionOnIncorrectFields(),
		CompatibilityModeNasdaqStocks:           p.GetCompatibilityModeNasdaqStocks(),
		SendInstrumentTimezone:                  p.GetSendInstrumentTimezone(),
		SendForexDataInCompatibilityMode:        p.GetSendForexDataInCompatibilityMode(),
		MaintainAndResubmitOrdersOnReconnect:    p.GetMaintainAndResubmitOrdersOnReconnect(),
		HistoricalDataMaxSize:                   int(p.GetHistoricalDataMaxSize()),
		AutoReportNettingEventContractTrades:    p.GetAutoReportNettingEventContractTrades(),
		OptionExerciseRequestType:               p.GetOptionExerciseRequestType(),
		AllowLocalhostOnly:                      p.GetAllowLocalhostOnly(),
		TrustedIPs:                              p.GetTrustedIPs(),
	}
}

func apiFromProto(p *protopb.ApiConfig) *twsconfig.Api {
	if p == nil {
		return nil
	}
	return &twsconfig.Api{
		Precautions: apiPrecautionsFromProto(p.GetPrecautions()),
		Settings:    apiSettingsFromProto(p.GetSettings()),
	}
}

func ordersFromProto(p *protopb.OrdersConfig) *twsconfig.Orders {
	if p == nil {
		return nil
	}
	sr := p.GetSmartRouting()
	return &twsconfig.Orders{
		SmartRouting: twsconfig.SmartRouting{
			SeekPriceImprovement:  sr.GetSeekPriceImprovement(),
			PreOpenReroute:        sr.GetPreOpenReroute(),
			DoNotRouteToDarkPools: sr.GetDoNotRouteToDarkPools(),
			DefaultAlgorithm:      sr.GetDefaultAlgorithm(),
		},
	}
}

func updateConfigWarningsFromProto(ps []*protopb.UpdateConfigWarning) []twsconfig.Warning {
	if len(ps) == 0 {
		return nil
	}
	out := make([]twsconfig.Warning, 0, len(ps))
	for _, p := range ps {
		out = append(out, twsconfig.Warning{
			MessageID: int(p.GetMessageId()),
			Title:     p.GetTitle(),
			Message:   p.GetMessage(),
		})
	}
	return out
}

// handleConfigResponseProto mirrors decoder.py processConfigResponseMsgProtoBuf
// (IN 110, CONFIG_RESPONSE), the response to reqConfig.
func (md *MessageDispatcher) handleConfigResponseProto(body []byte) {
	var msg protopb.ConfigResponse
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ConfigResponse proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.System, event.System{
		Type:  event.SystemTypeConfig,
		ReqID: reqID,
		Config: &twsconfig.Settings{
			LockAndExit: lockAndExitFromProto(msg.GetLockAndExit()),
			Messages:    messagesFromProto(msg.GetMessages()),
			Api:         apiFromProto(msg.GetApi()),
			Orders:      ordersFromProto(msg.GetOrders()),
		},
		Timestamp: time.Now(),
	})
}

// handleUpdateConfigResponseProto mirrors decoder.py
// processUpdateConfigResponseMsgProtoBuf (IN 111,
// UPDATE_CONFIG_RESPONSE), the response to updateConfig.
func (md *MessageDispatcher) handleUpdateConfigResponseProto(body []byte) {
	var msg protopb.UpdateConfigResponse
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal UpdateConfigResponse proto", "err", err)
		return
	}

	reqID := -1 // NO_VALID_ID
	if msg.ReqId != nil {
		reqID = int(msg.GetReqId())
	}

	send(md.ctx, md.ch.System, event.System{
		Type:  event.SystemTypeConfigUpdate,
		ReqID: reqID,
		ConfigUpdate: &twsconfig.UpdateResult{
			Status:        msg.GetStatus(),
			Message:       msg.GetMessage(),
			ChangedFields: msg.GetChangedFields(),
			Errors:        msg.GetErrors(),
			Warnings:      updateConfigWarningsFromProto(msg.GetWarnings()),
		},
		Timestamp: time.Now(),
	})
}
