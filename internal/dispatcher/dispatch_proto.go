package dispatcher

import (
	"strconv"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// dispatchProtoBuf routes a protobuf-encoded incoming message (serverVersion
// >= MinServerVerProtobuf, msgId already de-offset by ProtobufMsgIDOffset) to
// the matching decoder. msgType is the plain incoming message ID (e.g.
// InExecutionData); body is the serialized protobuf.
//
// Only the message types the server protobuf-encodes at the 201 tier
// (MIN_SERVER_VER_PROTOBUF) are handled here; later tiers add cases as they
// are ported. Unknown or out-of-tier proto types are logged and dropped,
// mirroring the graceful-drop behavior for unhandled legacy types.
//
// Each decoder mirrors the official decoder.py process*MsgProtoBuf +
// decoder_utils.decode* mapping EXACTLY: proto3 optional presence is honored
// via the generated Get*/Has* accessors, Decimal fields carry their wire
// string straight into decimal.Decimal, and time strings parse with the same
// layout as the legacy handler. This is the template for every later tier.
func (md *MessageDispatcher) dispatchProtoBuf(msgType int, body []byte) {
	switch msgType {
	case protocol.InErrMsg:
		md.handleErrMsgProto(body)
	case protocol.InTickPrice:
		md.handleTickPriceProto(body)
	case protocol.InTickSize:
		md.handleTickSizeProto(body)
	case protocol.InTickString:
		md.handleTickStringProto(body)
	case protocol.InTickGeneric:
		md.handleTickGenericProto(body)
	case protocol.InTickOptionComputation:
		md.handleTickOptionComputationProto(body)
	case protocol.InMarketDataType:
		md.handleMarketDataTypeProto(body)
	case protocol.InMarketDepth:
		md.handleMarketDepthProto(body)
	case protocol.InMarketDepthL2:
		md.handleMarketDepthL2Proto(body)
	case protocol.InTickSnapshotEnd:
		md.handleTickSnapshotEndProto(body)
	case protocol.InTickReqParams:
		md.handleTickReqParamsProto(body)
	case protocol.InExecutionData:
		md.handleExecutionDataProto(body)
	case protocol.InExecDetailsEnd:
		md.handleExecDetailsEndProto(body)
	case protocol.InCommissionReport:
		md.handleCommissionReportProto(body)
	case protocol.InOrderStatus:
		md.handleOrderStatusProto(body)
	case protocol.InOpenOrder:
		md.handleOpenOrderProto(body)
	case protocol.InOpenOrderEnd:
		md.handleOpenOrderEndProto(body)
	case protocol.InCompletedOrder:
		md.handleCompletedOrderProto(body)
	case protocol.InCompletedOrdersEnd:
		md.handleCompletedOrdersEndProto(body)
	case protocol.InContractData:
		md.handleContractDataProto(body)
	case protocol.InBondContractData:
		md.handleBondContractDataProto(body)
	case protocol.InContractDataEnd:
		md.handleContractDataEndProto(body)
	case protocol.InAcctValue:
		md.handleAccountValueProto(body)
	case protocol.InPortfolioValue:
		md.handlePortfolioValueProto(body)
	case protocol.InAcctUpdateTime:
		md.handleAcctUpdateTimeProto(body)
	case protocol.InAcctDownloadEnd:
		md.handleAccountDataEndProto(body)
	case protocol.InManagedAccts:
		md.handleManagedAccountsProto(body)
	case protocol.InPositionData:
		md.handlePositionProto(body)
	case protocol.InPositionEnd:
		md.handlePositionEndProto(body)
	case protocol.InAccountSummary:
		md.handleAccountSummaryProto(body)
	case protocol.InAccountSummaryEnd:
		md.handleAccountSummaryEndProto(body)
	case protocol.InPositionMulti:
		md.handlePositionMultiProto(body)
	case protocol.InPositionMultiEnd:
		md.handlePositionMultiEndProto(body)
	case protocol.InAccountUpdateMulti:
		md.handleAccountUpdateMultiProto(body)
	case protocol.InAccountUpdateMultiEnd:
		md.handleAccountUpdateMultiEndProto(body)
	case protocol.InReceiveFA:
		md.handleReceiveFAProto(body)
	case protocol.InReplaceFAEnd:
		md.handleReplaceFAEndProto(body)
	case protocol.InHistoricalData:
		md.handleHistoricalDataProto(body)
	case protocol.InHistoricalDataEnd:
		md.handleHistoricalDataEndProto(body)
	case protocol.InHistoricalDataUpdate:
		md.handleHistoricalDataUpdateProto(body)
	case protocol.InRealTimeBars:
		md.handleRealTimeBarProto(body)
	case protocol.InHeadTimestamp:
		md.handleHeadTimestampProto(body)
	case protocol.InHistogramData:
		md.handleHistogramDataProto(body)
	case protocol.InHistoricalTicks:
		md.handleHistoricalTicksProto(body)
	case protocol.InHistoricalTicksBidAsk:
		md.handleHistoricalTicksBidAskProto(body)
	case protocol.InHistoricalTicksLast:
		md.handleHistoricalTicksLastProto(body)
	case protocol.InTickByTick:
		md.handleTickByTickProto(body)
	case protocol.InHistoricalSchedule:
		md.handleHistoricalScheduleProto(body)
	case protocol.InNewsBulletins:
		md.handleNewsBulletinProto(body)
	case protocol.InNewsProviders:
		md.handleNewsProvidersProto(body)
	case protocol.InNewsArticle:
		md.handleNewsArticleProto(body)
	case protocol.InHistoricalNews:
		md.handleHistoricalNewsProto(body)
	case protocol.InHistoricalNewsEnd:
		md.handleHistoricalNewsEndProto(body)
	case protocol.InWshMetaData:
		md.handleWshMetaDataProto(body)
	case protocol.InWshEventData:
		md.handleWshEventDataProto(body)
	case protocol.InScannerParameters:
		md.handleScannerParametersProto(body)
	case protocol.InScannerData:
		md.handleScannerDataProto(body)
	case protocol.InFundamentalData:
		md.handleFundamentalDataProto(body)
	case protocol.InPnL:
		md.handlePnLProto(body)
	case protocol.InPnLSingle:
		md.handlePnLSingleProto(body)
	case protocol.InSecurityDefOptParams:
		md.handleSecurityDefOptParamsProto(body)
	case protocol.InSecurityDefOptParamsEnd:
		md.handleSecurityDefOptParamsEndProto(body)
	case protocol.InSoftDollarTiers:
		md.handleSoftDollarTiersProto(body)
	case protocol.InFamilyCodes:
		md.handleFamilyCodesProto(body)
	case protocol.InMatchingSymbol:
		md.handleSymbolSamplesProto(body)
	case protocol.InSmartComponents:
		md.handleSmartComponentsProto(body)
	case protocol.InMarketRule:
		md.handleMarketRuleProto(body)
	case protocol.InUserInfo:
		md.handleUserInfoProto(body)
	case protocol.InNextValidID:
		md.handleNextValidIDProto(body)
	case protocol.InCurrentTime:
		md.handleCurrentTimeProto(body)
	case protocol.InCurrentTimeInMillis:
		md.handleCurrentTimeInMillisProto(body)
	case protocol.InVerifyMessageAPI:
		md.handleVerifyMessageAPIProto(body)
	case protocol.InVerifyCompleted:
		md.handleVerifyCompletedProto(body)
	case protocol.InDisplayGroupList:
		md.handleDisplayGroupListProto(body)
	case protocol.InDisplayGroupUpdated:
		md.handleDisplayGroupUpdatedProto(body)
	case protocol.InMktDepthExchanges:
		md.handleMktDepthExchangesProto(body)
	case protocol.InConfigResponse:
		md.handleConfigResponseProto(body)
	case protocol.InUpdateConfigResponse:
		md.handleUpdateConfigResponseProto(body)
	// InOrderBound (IN 100) also arrives protobuf-encoded at these tiers
	// (decoder.py msgId2handleInfoProtoBuf), but the legacy dispatcher has
	// no orderBound handler or event either — both paths drop it via the
	// default arm below, keeping legacy/proto behavior identical.
	default:
		md.logger.Debug("received protobuf message type, no decoder for this tier",
			"msg_type", msgType,
			"body_len", len(body),
		)
	}
}

// handleExecutionDataProto mirrors decoder.py processExecutionDataMsgProtoBuf
// + decoder_utils.decodeContract/decodeExecution (IN 11, EXECUTION_DATA).
func (md *MessageDispatcher) handleExecutionDataProto(body []byte) {
	var msg protopb.ExecutionDetails
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ExecutionDetails proto", "err", err)
		return
	}

	// The official handler returns early (delivering nothing to execDetails)
	// when either the contract or execution sub-message is absent.
	contract := msg.GetContract()
	execution := msg.GetExecution()
	if contract == nil || execution == nil {
		return
	}

	evt := event.Execution{
		ReqID: int(msg.GetReqId()),

		// Contract fields (decodeContract).
		ConID:    int(contract.GetConId()),
		Symbol:   contract.GetSymbol(),
		SecType:  contract.GetSecType(),
		Currency: contract.GetCurrency(),

		// Execution fields (decodeExecution).
		OrderID:       int(execution.GetOrderId()),
		ExecID:        execution.GetExecId(),
		Account:       execution.GetAcctNumber(),
		Exchange:      execution.GetExchange(),
		Side:          execution.GetSide(),
		Price:         execution.GetPrice(),
		PermID:        int(execution.GetPermId()),
		ClientID:      int(execution.GetClientId()),
		AvgPrice:      execution.GetAvgPrice(),
		OrderRef:      execution.GetOrderRef(),
		LastLiquidity: int(execution.GetLastLiquidity()),
		Submitter:     execution.GetSubmitter(),
	}

	// Decimal fields: the proto carries them as strings; map directly into
	// the wire-string Decimal type (decodeExecution wraps them in Decimal()).
	if execution.Shares != nil {
		evt.Shares = decimal.Decimal(execution.GetShares())
	}
	if execution.CumQty != nil {
		evt.CumQty = decimal.Decimal(execution.GetCumQty())
	}

	// isLiquidation (bool) maps to the legacy 1/0 liquidation int.
	if execution.GetIsLiquidation() {
		evt.Liquidation = 1
	}
	evt.PendingPriceRevision = execution.GetIsPriceRevisionPending()

	// Time string uses the same layout as the legacy handler.
	var execTimeErr error
	evt.Time, execTimeErr = parseExecTime(execution.GetTime())
	if execTimeErr != nil {
		md.logger.Warn("execution time not fully parsed",
			"raw", execution.GetTime(), "exec_id", evt.ExecID, "error", execTimeErr)
	}

	send(md.ctx, md.ch.Executions, evt)
}

// handleExecDetailsEndProto mirrors decoder.py
// processExecutionDataEndMsgProtoBuf (IN 55, EXECUTION_DATA_END).
func (md *MessageDispatcher) handleExecDetailsEndProto(body []byte) {
	var msg protopb.ExecutionDetailsEnd
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal ExecutionDetailsEnd proto", "err", err)
		return
	}

	send(md.ctx, md.ch.Executions, event.Execution{
		ReqID: int(msg.GetReqId()),
		Done:  true,
	})
}

// handleCommissionReportProto mirrors decoder.py
// processCommissionAndFeesReportMsgProtoBuf (IN 59, COMMISSION_AND_FEES_REPORT).
// The proto's bondYield field maps to the legacy Yield; yieldRedemptionDate
// is carried as a string in the proto and parsed to the int the legacy
// handler emits.
func (md *MessageDispatcher) handleCommissionReportProto(body []byte) {
	var msg protopb.CommissionAndFeesReport
	if err := proto.Unmarshal(body, &msg); err != nil {
		md.logger.Debug("failed to unmarshal CommissionAndFeesReport proto", "err", err)
		return
	}

	evt := event.Commission{
		ExecID:      msg.GetExecId(),
		Commission:  msg.GetCommissionAndFees(),
		Currency:    msg.GetCurrency(),
		RealizedPNL: msg.GetRealizedPNL(),
		Yield:       msg.GetBondYield(),
	}
	if msg.YieldRedemptionDate != nil {
		// Official handler: int(proto.yieldRedemptionDate). The proto field
		// is a string; parse leniently, leaving 0 on malformed input.
		evt.YieldRedemptionDate = parseIntLenient(msg.GetYieldRedemptionDate())
	}

	send(md.ctx, md.ch.Commissions, evt)
}

// parseIntLenient converts a proto string field to an int, returning 0 for
// empty or non-numeric input (matching the official int(...) conversion
// where the server only ever sends numeric or empty values).
func parseIntLenient(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
