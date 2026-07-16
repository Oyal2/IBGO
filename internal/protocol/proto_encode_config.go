package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protopb"
	"github.com/Oyal2/IBGO/twsconfig"
)

// This file ports the CONFIG-family protobuf encoders: reqConfig (gate
// MinServerVerConfig=219) and updateConfig (gate MinServerVerUpdateConfig
// =221). Unlike every other message in this codebase, the official client
// (client.py reqConfigProtoBuf/updateConfigProtoBuf) takes a fully
// pre-built protobuf message from the CALLER rather than constructing one
// from flat parameters via a client_utils.py create*Proto helper — there is
// no official field-presence reference to port field-by-field. The
// presence rule applied here (attach a sub-message only when its Go
// pointer is non-nil; set a scalar only when it differs from the Go zero
// value) matches the convention used everywhere else in this codebase
// (see proto_encode_orders.go's header) for consistency, even though nothing
// in the official source dictates it for this specific message family.

// lockAndExitToProto converts a twsconfig.LockAndExit to its proto form.
// Returns nil if le is nil.
func lockAndExitToProto(le *twsconfig.LockAndExit) *protopb.LockAndExitConfig {
	if le == nil {
		return nil
	}
	p := &protopb.LockAndExitConfig{}
	if le.AutoLogoffTime != "" {
		p.AutoLogoffTime = proto.String(le.AutoLogoffTime)
	}
	if le.AutoLogoffPeriod != "" {
		p.AutoLogoffPeriod = proto.String(le.AutoLogoffPeriod)
	}
	if le.AutoLogoffType != "" {
		p.AutoLogoffType = proto.String(le.AutoLogoffType)
	}
	return p
}

// messagesToProto converts a []twsconfig.Message to its proto form.
// Returns nil for an empty list so the repeated field stays absent.
func messagesToProto(msgs []twsconfig.Message) []*protopb.MessageConfig {
	if len(msgs) == 0 {
		return nil
	}
	out := make([]*protopb.MessageConfig, 0, len(msgs))
	for _, m := range msgs {
		mp := &protopb.MessageConfig{
			Id:      proto.Int32(int32(m.ID)), // always set: 0 is a valid message id
			Enabled: proto.Bool(m.Enabled),    // always set: false is a valid, meaningful state
		}
		if m.Title != "" {
			mp.Title = proto.String(m.Title)
		}
		if m.Message != "" {
			mp.Message = proto.String(m.Message)
		}
		if m.DefaultAction != "" {
			mp.DefaultAction = proto.String(m.DefaultAction)
		}
		out = append(out, mp)
	}
	return out
}

// apiPrecautionsToProto converts a twsconfig.ApiPrecautions to its proto
// form. Bool fields are emitted only when true (this codebase's
// project-wide "0/false means unset" convention) — see the package doc in
// twsconfig for the resulting write-side limitation.
func apiPrecautionsToProto(p twsconfig.ApiPrecautions) *protopb.ApiPrecautionsConfig {
	out := &protopb.ApiPrecautionsConfig{}
	if p.BypassOrderPrecautions {
		out.BypassOrderPrecautions = proto.Bool(true)
	}
	if p.BypassBondWarning {
		out.BypassBondWarning = proto.Bool(true)
	}
	if p.BypassNegativeYieldConfirmation {
		out.BypassNegativeYieldConfirmation = proto.Bool(true)
	}
	if p.BypassCalledBondWarning {
		out.BypassCalledBondWarning = proto.Bool(true)
	}
	if p.BypassSameActionPairTradeWarning {
		out.BypassSameActionPairTradeWarning = proto.Bool(true)
	}
	if p.BypassFlaggedAccountsWarning {
		out.BypassFlaggedAccountsWarning = proto.Bool(true)
	}
	if p.BypassPriceBasedVolatilityWarning {
		out.BypassPriceBasedVolatilityWarning = proto.Bool(true)
	}
	if p.BypassRedirectOrderWarning {
		out.BypassRedirectOrderWarning = proto.Bool(true)
	}
	if p.BypassNoOverfillProtection {
		out.BypassNoOverfillProtection = proto.Bool(true)
	}
	if p.BypassRouteMarketableToBBO {
		out.BypassRouteMarketableToBBO = proto.Bool(true)
	}
	return out
}

// apiSettingsToProto converts a twsconfig.ApiSettings to its proto form.
func apiSettingsToProto(s twsconfig.ApiSettings) *protopb.ApiSettingsConfig {
	out := &protopb.ApiSettingsConfig{}
	if s.ReadOnlyApi {
		out.ReadOnlyApi = proto.Bool(true)
	}
	if s.TotalQuantityForMutualFunds {
		out.TotalQuantityForMutualFunds = proto.Bool(true)
	}
	if s.DownloadOpenOrdersOnConnection {
		out.DownloadOpenOrdersOnConnection = proto.Bool(true)
	}
	if s.IncludeVirtualFxPositions {
		out.IncludeVirtualFxPositions = proto.Bool(true)
	}
	if s.PrepareDailyPnL {
		out.PrepareDailyPnL = proto.Bool(true)
	}
	if s.SendStatusUpdatesForVolatilityOrders {
		out.SendStatusUpdatesForVolatilityOrders = proto.Bool(true)
	}
	if s.EncodeApiMessages != "" {
		out.EncodeApiMessages = proto.String(s.EncodeApiMessages)
	}
	if s.SocketPort != 0 {
		out.SocketPort = proto.Int32(int32(s.SocketPort))
	}
	if s.UseNegativeAutoRange {
		out.UseNegativeAutoRange = proto.Bool(true)
	}
	if s.CreateApiMessageLogFile {
		out.CreateApiMessageLogFile = proto.Bool(true)
	}
	if s.IncludeMarketDataInLogFile {
		out.IncludeMarketDataInLogFile = proto.Bool(true)
	}
	if s.ExposeTradingScheduleToApi {
		out.ExposeTradingScheduleToApi = proto.Bool(true)
	}
	if s.SplitInsuredDepositFromCashBalance {
		out.SplitInsuredDepositFromCashBalance = proto.Bool(true)
	}
	if s.SendZeroPositionsForTodayOnly {
		out.SendZeroPositionsForTodayOnly = proto.Bool(true)
	}
	if s.LetApiAccountRequestsSwitchSubscription {
		out.LetApiAccountRequestsSwitchSubscription = proto.Bool(true)
	}
	if s.UseAccountGroupsWithAllocationMethods {
		out.UseAccountGroupsWithAllocationMethods = proto.Bool(true)
	}
	if s.LoggingLevel != "" {
		out.LoggingLevel = proto.String(s.LoggingLevel)
	}
	if s.MasterClientID != 0 {
		out.MasterClientId = proto.Int32(int32(s.MasterClientID))
	}
	if s.BulkDataTimeout != 0 {
		out.BulkDataTimeout = proto.Int32(int32(s.BulkDataTimeout))
	}
	if s.ComponentExchSeparator != "" {
		out.ComponentExchSeparator = proto.String(s.ComponentExchSeparator)
	}
	if s.ShowForexDataIn1_10Pips {
		out.ShowForexDataIn1_10Pips = proto.Bool(true)
	}
	if s.AllowForexTradingIn1_10Pips {
		out.AllowForexTradingIn1_10Pips = proto.Bool(true)
	}
	if s.RoundAccountValuesToNearestWholeNumber {
		out.RoundAccountValuesToNearestWholeNumber = proto.Bool(true)
	}
	if s.SendMarketDataInLotsForUsStocks {
		out.SendMarketDataInLotsForUsStocks = proto.Bool(true)
	}
	if s.ShowAdvancedOrderRejectInUI {
		out.ShowAdvancedOrderRejectInUi = proto.Bool(true)
	}
	if s.RejectMessagesAboveMaxRate {
		out.RejectMessagesAboveMaxRate = proto.Bool(true)
	}
	if s.MaintainConnectionOnIncorrectFields {
		out.MaintainConnectionOnIncorrectFields = proto.Bool(true)
	}
	if s.CompatibilityModeNasdaqStocks {
		out.CompatibilityModeNasdaqStocks = proto.Bool(true)
	}
	if s.SendInstrumentTimezone != "" {
		out.SendInstrumentTimezone = proto.String(s.SendInstrumentTimezone)
	}
	if s.SendForexDataInCompatibilityMode {
		out.SendForexDataInCompatibilityMode = proto.Bool(true)
	}
	if s.MaintainAndResubmitOrdersOnReconnect {
		out.MaintainAndResubmitOrdersOnReconnect = proto.Bool(true)
	}
	if s.HistoricalDataMaxSize != 0 {
		out.HistoricalDataMaxSize = proto.Int32(int32(s.HistoricalDataMaxSize))
	}
	if s.AutoReportNettingEventContractTrades {
		out.AutoReportNettingEventContractTrades = proto.Bool(true)
	}
	if s.OptionExerciseRequestType != "" {
		out.OptionExerciseRequestType = proto.String(s.OptionExerciseRequestType)
	}
	if s.AllowLocalhostOnly {
		out.AllowLocalhostOnly = proto.Bool(true)
	}
	if len(s.TrustedIPs) > 0 {
		out.TrustedIPs = s.TrustedIPs
	}
	return out
}

// apiToProto converts a twsconfig.Api to its proto form. Returns nil if a
// is nil.
func apiToProto(a *twsconfig.Api) *protopb.ApiConfig {
	if a == nil {
		return nil
	}
	return &protopb.ApiConfig{
		Precautions: apiPrecautionsToProto(a.Precautions),
		Settings:    apiSettingsToProto(a.Settings),
	}
}

// ordersToProto converts a twsconfig.Orders to its proto form. Returns nil
// if o is nil.
func ordersToProto(o *twsconfig.Orders) *protopb.OrdersConfig {
	if o == nil {
		return nil
	}
	sr := o.SmartRouting
	out := &protopb.OrdersConfig{
		SmartRouting: &protopb.OrdersSmartRoutingConfig{},
	}
	if sr.SeekPriceImprovement {
		out.SmartRouting.SeekPriceImprovement = proto.Bool(true)
	}
	if sr.PreOpenReroute {
		out.SmartRouting.PreOpenReroute = proto.Bool(true)
	}
	if sr.DoNotRouteToDarkPools {
		out.SmartRouting.DoNotRouteToDarkPools = proto.Bool(true)
	}
	if sr.DefaultAlgorithm != "" {
		out.SmartRouting.DefaultAlgorithm = proto.String(sr.DefaultAlgorithm)
	}
	return out
}

// updateConfigWarningsToProto converts []twsconfig.Warning (as accepted
// warnings echoed back on a retry) to its proto form.
func updateConfigWarningsToProto(warnings []twsconfig.Warning) []*protopb.UpdateConfigWarning {
	if len(warnings) == 0 {
		return nil
	}
	out := make([]*protopb.UpdateConfigWarning, 0, len(warnings))
	for _, w := range warnings {
		wp := &protopb.UpdateConfigWarning{
			MessageId: proto.Int32(int32(w.MessageID)),
		}
		if w.Title != "" {
			wp.Title = proto.String(w.Title)
		}
		if w.Message != "" {
			wp.Message = proto.String(w.Message)
		}
		out = append(out, wp)
	}
	return out
}

// EncodeReqConfigProto builds the protobuf-framed reqConfig message
// (client.py reqConfigProtoBuf; the official client takes a caller-built
// ConfigRequestProto, so this constructs one from reqID directly). reqID
// is always set (isValidIntValue convention: 0 is a valid reqId, only
// unsetInt is not — matching every other reqID param in this file set,
// see proto_encode.go's isValidIntValue).
func EncodeReqConfigProto(reqID int) ([]byte, error) {
	req := &protopb.ConfigRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ConfigRequest: %w", err)
	}
	return FrameProto(MsgReqConfig, body), nil
}

// EncodeUpdateConfigProto builds the protobuf-framed updateConfig message
// (client.py updateConfigProtoBuf). settings' non-nil sub-messages are
// attached; a nil LockAndExit/Api/Orders leaves that section of TWS's
// configuration unchanged.
func EncodeUpdateConfigProto(reqID int, settings twsconfig.Settings, acceptedWarnings []twsconfig.Warning, resetAPIOrderSequence bool) ([]byte, error) {
	req := &protopb.UpdateConfigRequest{
		LockAndExit:      lockAndExitToProto(settings.LockAndExit),
		Messages:         messagesToProto(settings.Messages),
		Api:              apiToProto(settings.Api),
		Orders:           ordersToProto(settings.Orders),
		AcceptedWarnings: updateConfigWarningsToProto(acceptedWarnings),
	}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}
	if resetAPIOrderSequence {
		req.ResetAPIOrderSequence = proto.Bool(true)
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal UpdateConfigRequest: %w", err)
	}
	return FrameProto(MsgUpdateConfig, body), nil
}
