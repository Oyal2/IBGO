package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// testChannelsProtoRefdata builds a minimal Channels set for tier-212
// reference-data decode tests.
func testChannelsProtoRefdata() (Channels, *testRecvRefdata) {
	optionChains := make(chan event.OptionChainParams, 8)
	softDollarTiers := make(chan event.SoftDollarTiers, 8)
	familyCodes := make(chan event.FamilyCodes, 8)
	symbolSamples := make(chan event.SymbolSamples, 8)
	smartComponents := make(chan event.SmartComponents, 8)
	marketRules := make(chan event.MarketRule, 8)
	system := make(chan event.System, 16)

	ch := Channels{
		Ticks:           make(chan event.Tick, 16),
		Orders:          make(chan event.Order, 16),
		Bars:            make(chan event.Bar, 16),
		Errors:          make(chan event.IBError, 16),
		Positions:       make(chan event.Position, 16),
		Account:         make(chan event.Account, 16),
		System:          system,
		Contracts:       make(chan event.ContractDetails, 16),
		OptionChains:    optionChains,
		SoftDollarTiers: softDollarTiers,
		FamilyCodes:     familyCodes,
		SymbolSamples:   symbolSamples,
		SmartComponents: smartComponents,
		MarketRules:     marketRules,
	}
	return ch, &testRecvRefdata{
		optionChains:    optionChains,
		softDollarTiers: softDollarTiers,
		familyCodes:     familyCodes,
		symbolSamples:   symbolSamples,
		smartComponents: smartComponents,
		marketRules:     marketRules,
		system:          system,
	}
}

type testRecvRefdata struct {
	optionChains    chan event.OptionChainParams
	softDollarTiers chan event.SoftDollarTiers
	familyCodes     chan event.FamilyCodes
	symbolSamples   chan event.SymbolSamples
	smartComponents chan event.SmartComponents
	marketRules     chan event.MarketRule
	system          chan event.System
}

// TestDispatchProto_SecurityDefOptParams decodes a protobuf
// SecDefOptParameter (IN 75) and asserts expirations/strikes are deduped
// while preserving first-seen order.
func TestDispatchProto_SecurityDefOptParams(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.SecDefOptParameter{
		ReqId:           proto.Int32(40),
		Exchange:        proto.String("SMART"),
		UnderlyingConId: proto.Int32(265598),
		TradingClass:    proto.String("AAPL"),
		Multiplier:      proto.String("100"),
		Expirations:     []string{"20250620", "20250718", "20250620"}, // duplicate
		Strikes:         []float64{150, 155, 150},                     // duplicate
	}
	d.Dispatch(protoMsg(t, protocol.InSecurityDefOptParams, msg))

	select {
	case evt := <-recv.optionChains:
		if evt.ReqID != 40 || evt.Exchange != "SMART" || evt.UnderlyingConID != 265598 {
			t.Errorf("ids: %+v", evt)
		}
		if len(evt.Expirations) != 2 || evt.Expirations[0] != "20250620" || evt.Expirations[1] != "20250718" {
			t.Errorf("expirations = %v, want deduped [20250620 20250718]", evt.Expirations)
		}
		if len(evt.Strikes) != 2 || evt.Strikes[0] != 150 || evt.Strikes[1] != 155 {
			t.Errorf("strikes = %v, want deduped [150 155]", evt.Strikes)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for secDefOptParams event")
	}
}

// TestDispatchProto_SecurityDefOptParams_AbsentReqID asserts the
// NO_VALID_ID (-1) default.
func TestDispatchProto_SecurityDefOptParams_AbsentReqID(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InSecurityDefOptParams, &protopb.SecDefOptParameter{}))

	select {
	case evt := <-recv.optionChains:
		if evt.ReqID != -1 {
			t.Errorf("ReqID = %d, want -1", evt.ReqID)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for secDefOptParams event")
	}
}

// TestDispatchProto_SecurityDefOptParamsEnd decodes a protobuf
// SecDefOptParameterEnd (IN 76).
func TestDispatchProto_SecurityDefOptParamsEnd(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InSecurityDefOptParamsEnd, &protopb.SecDefOptParameterEnd{ReqId: proto.Int32(40)}))

	select {
	case evt := <-recv.optionChains:
		if evt.ReqID != 40 || !evt.Done {
			t.Errorf("end event = %+v, want ReqID=40 Done=true", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for secDefOptParamsEnd event")
	}
}

// TestDispatchProto_SoftDollarTiers decodes a protobuf SoftDollarTiers
// (IN 77).
func TestDispatchProto_SoftDollarTiers(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.SoftDollarTiers{
		ReqId: proto.Int32(50),
		SoftDollarTiers: []*protopb.SoftDollarTier{
			{Name: proto.String("Tier1"), Value: proto.String("v1"), DisplayName: proto.String("Display1")},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InSoftDollarTiers, msg))

	select {
	case evt := <-recv.softDollarTiers:
		if evt.ReqID != 50 || len(evt.Tiers) != 1 || evt.Tiers[0].Name != "Tier1" {
			t.Errorf("softDollarTiers = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for softDollarTiers event")
	}
}

// TestDispatchProto_FamilyCodes decodes a protobuf FamilyCodes (IN 78).
func TestDispatchProto_FamilyCodes(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.FamilyCodes{
		FamilyCodes: []*protopb.FamilyCode{
			{AccountId: proto.String("U123456"), FamilyCode: proto.String("FAM1")},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InFamilyCodes, msg))

	select {
	case evt := <-recv.familyCodes:
		if len(evt.Codes) != 1 || evt.Codes[0].AccountID != "U123456" || evt.Codes[0].FamilyCode != "FAM1" {
			t.Errorf("familyCodes = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for familyCodes event")
	}
}

// TestDispatchProto_SymbolSamples decodes a protobuf SymbolSamples (IN 79):
// a 2-level nested repeated structure.
func TestDispatchProto_SymbolSamples(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.SymbolSamples{
		ReqId: proto.Int32(60),
		ContractDescriptions: []*protopb.ContractDescription{
			{
				Contract: &protopb.Contract{
					ConId:    proto.Int32(265598),
					Symbol:   proto.String("AAPL"),
					SecType:  proto.String("STK"),
					Currency: proto.String("USD"),
				},
				DerivativeSecTypes: []string{"OPT", "WAR"},
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMatchingSymbol, msg))

	select {
	case evt := <-recv.symbolSamples:
		if evt.ReqID != 60 || len(evt.Descriptions) != 1 {
			t.Fatalf("symbolSamples = %+v", evt)
		}
		desc := evt.Descriptions[0]
		if desc.Contract.Symbol != "AAPL" || desc.Contract.ConID != 265598 {
			t.Errorf("contract = %+v", desc.Contract)
		}
		if len(desc.DerivativeSecTypes) != 2 || desc.DerivativeSecTypes[0] != "OPT" || desc.DerivativeSecTypes[1] != "WAR" {
			t.Errorf("derivativeSecTypes = %v", desc.DerivativeSecTypes)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for symbolSamples event")
	}
}

// TestDecodeSmartComponentsProto_MapAndSentinel proves decodeSmartComponentsProto
// mirrors decoder_utils.decodeSmartComponents exactly: it returns a Go MAP
// (map[int32]event.SmartComponent), not a list — later entries for a
// duplicate bitNumber overwrite earlier ones (Python dict-assignment
// semantics) — and an absent exchangeLetter defaults to a single space " ",
// not "".
func TestDecodeSmartComponentsProto_MapAndSentinel(t *testing.T) {
	components := []*protopb.SmartComponent{
		{BitNumber: proto.Int32(1), Exchange: proto.String("ARCA"), ExchangeLetter: proto.String("A")},
		// Absent exchangeLetter -> " " sentinel (the trap).
		{BitNumber: proto.Int32(2), Exchange: proto.String("NYSE")},
		// Duplicate bitNumber 1: overwrites the first entry (dict semantics).
		{BitNumber: proto.Int32(1), Exchange: proto.String("ISLAND"), ExchangeLetter: proto.String("Q")},
	}

	m := decodeSmartComponentsProto(components)

	// Must be a map, not a slice — this is a compile-time assertion: if
	// decodeSmartComponentsProto's return type ever changes to a slice,
	// this line fails to compile. The explicit type is required for the
	// assertion to be meaningful (m[1] would still compile against a slice).
	//nolint:staticcheck // QF1011: explicit type is intentional, see comment above
	var _ map[int32]event.SmartComponent = m

	if len(m) != 2 {
		t.Fatalf("len(m) = %d, want 2 (bitNumber 1 deduped, bitNumber 2 present)", len(m))
	}

	got1, ok := m[1]
	if !ok {
		t.Fatalf("missing bitNumber 1 entry")
	}
	if got1.Exchange != "ISLAND" || got1.ExchangeLetter != "Q" {
		t.Errorf("bitNumber 1 = %+v, want the later (overwriting) entry ISLAND/Q", got1)
	}

	got2, ok := m[2]
	if !ok {
		t.Fatalf("missing bitNumber 2 entry")
	}
	if got2.Exchange != "NYSE" {
		t.Errorf("bitNumber 2 exchange = %q, want NYSE", got2.Exchange)
	}
	if got2.ExchangeLetter != " " {
		t.Errorf("bitNumber 2 exchangeLetter = %q, want single space sentinel \" \" (not empty)", got2.ExchangeLetter)
	}
}

// TestDispatchProto_SmartComponents decodes a protobuf SmartComponents
// (IN 82) end-to-end and asserts the channel delivers a plain
// []event.SmartComponent sorted by bitNumber (matching IBGO's existing
// legacy channel shape — the map from decodeSmartComponentsProto is
// flattened before delivery).
func TestDispatchProto_SmartComponents(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.SmartComponents{
		ReqId: proto.Int32(70),
		SmartComponents: []*protopb.SmartComponent{
			{BitNumber: proto.Int32(3), Exchange: proto.String("BATS"), ExchangeLetter: proto.String("Z")},
			{BitNumber: proto.Int32(1), Exchange: proto.String("ARCA"), ExchangeLetter: proto.String("A")},
			{BitNumber: proto.Int32(2), Exchange: proto.String("NYSE")}, // absent letter -> " "
		},
	}
	d.Dispatch(protoMsg(t, protocol.InSmartComponents, msg))

	select {
	case evt := <-recv.smartComponents:
		if evt.ReqID != 70 {
			t.Errorf("ReqID = %d, want 70", evt.ReqID)
		}
		if len(evt.Components) != 3 {
			t.Fatalf("len(Components) = %d, want 3", len(evt.Components))
		}
		// Sorted by bitNumber ascending: 1, 2, 3.
		if evt.Components[0].BitNumber != 1 || evt.Components[1].BitNumber != 2 || evt.Components[2].BitNumber != 3 {
			t.Errorf("Components not sorted by bitNumber: %+v", evt.Components)
		}
		if evt.Components[1].ExchangeLetter != " " {
			t.Errorf("Components[1].ExchangeLetter = %q, want \" \"", evt.Components[1].ExchangeLetter)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for smartComponents event")
	}
}

// TestDispatchProto_MarketRule decodes a protobuf MarketRule (IN 93) —
// note there is no reqId, matching the legacy wire and the outgoing
// EncodeReqMarketRuleProto.
func TestDispatchProto_MarketRule(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.MarketRule{
		MarketRuleId: proto.Int32(26),
		PriceIncrements: []*protopb.PriceIncrement{
			{LowEdge: proto.Float64(0), Increment: proto.Float64(0.01)},
			{LowEdge: proto.Float64(1), Increment: proto.Float64(0.005)},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InMarketRule, msg))

	select {
	case evt := <-recv.marketRules:
		if evt.RuleID != 26 || len(evt.Increments) != 2 {
			t.Fatalf("marketRule = %+v", evt)
		}
		if evt.Increments[0].Increment != 0.01 || evt.Increments[1].LowEdge != 1 {
			t.Errorf("increments = %+v", evt.Increments)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for marketRule event")
	}
}

// TestDispatchProto_UserInfo decodes a protobuf UserInfo (IN 107), the
// response to the tier-212 reqUserInfo request.
func TestDispatchProto_UserInfo(t *testing.T) {
	ch, recv := testChannelsProtoRefdata()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages2, testLogger(), Callbacks{})

	msg := &protopb.UserInfo{
		ReqId:           proto.Int32(80),
		WhiteBrandingId: proto.String("wb-123"),
	}
	d.Dispatch(protoMsg(t, protocol.InUserInfo, msg))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeUserInfo || evt.ReqID != 80 || evt.Message != "wb-123" {
			t.Errorf("userInfo = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for userInfo event")
	}
}
