package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithRefData() (Channels, chan event.FA, chan event.SoftDollarTiers,
	chan event.FamilyCodes, chan event.SmartComponents, chan event.MarketRule,
	chan event.Tick, chan event.System, chan event.ContractDetails, chan event.IBError) {

	fa := make(chan event.FA, 8)
	softDollarTiers := make(chan event.SoftDollarTiers, 8)
	familyCodes := make(chan event.FamilyCodes, 8)
	smartComponents := make(chan event.SmartComponents, 8)
	marketRules := make(chan event.MarketRule, 8)
	ticks := make(chan event.Tick, 16)
	system := make(chan event.System, 16)
	contracts := make(chan event.ContractDetails, 16)
	errs := make(chan event.IBError, 16)

	ch := Channels{
		Ticks:           ticks,
		Orders:          make(chan event.Order, 16),
		Bars:            make(chan event.Bar, 16),
		Errors:          errs,
		Positions:       make(chan event.Position, 16),
		Account:         make(chan event.Account, 16),
		System:          system,
		Contracts:       contracts,
		FA:              fa,
		SoftDollarTiers: softDollarTiers,
		FamilyCodes:     familyCodes,
		SmartComponents: smartComponents,
		MarketRules:     marketRules,
	}
	return ch, fa, softDollarTiers, familyCodes, smartComponents, marketRules, ticks, system, contracts, errs
}

func TestDispatch_ReceiveFA(t *testing.T) {
	ch, fa, _, _, _, _, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// receiveFA: msgType=16, version, faDataType, xml. The version field is
	// hidden by Python's reflection dispatch but present per EDecoder.cs
	// ReceiveFAEvent.
	d.Dispatch(encodeMsg(protocol.InReceiveFA, 1, 1, "<groups/>"))

	select {
	case evt := <-fa:
		if evt.DataType != 1 || evt.XML != "<groups/>" || evt.Done {
			t.Errorf("receiveFA = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for receiveFA")
	}
}

func TestDispatch_ReplaceFAEnd(t *testing.T) {
	ch, fa, _, _, _, _, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// replaceFAEnd: msgType=103, reqId, text (no version field).
	d.Dispatch(encodeMsg(protocol.InReplaceFAEnd, 401, "Configuration replaced"))

	select {
	case evt := <-fa:
		if evt.ReqID != 401 || evt.Text != "Configuration replaced" || !evt.Done {
			t.Errorf("replaceFAEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for replaceFAEnd")
	}
}

func TestDispatch_SoftDollarTiers(t *testing.T) {
	ch, _, softDollarTiers, _, _, _, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// softDollarTiers: msgType=77, reqId, count, per tier (name, val,
	// displayName). No version field.
	d.Dispatch(encodeMsg(protocol.InSoftDollarTiers, 402, 2,
		"Tier A", "0.01", "Tier A Display",
		"Tier B", "0.02", "Tier B Display"))

	select {
	case evt := <-softDollarTiers:
		if evt.ReqID != 402 || len(evt.Tiers) != 2 ||
			evt.Tiers[0].Name != "Tier A" || evt.Tiers[0].Value != "0.01" || evt.Tiers[0].DisplayName != "Tier A Display" ||
			evt.Tiers[1].Name != "Tier B" || evt.Tiers[1].Value != "0.02" || evt.Tiers[1].DisplayName != "Tier B Display" {
			t.Errorf("softDollarTiers = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for softDollarTiers")
	}
}

func TestDispatch_FamilyCodes(t *testing.T) {
	ch, _, _, familyCodes, _, _, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// familyCodes: msgType=78, count, per code (accountID, familyCodeStr).
	// No version field.
	d.Dispatch(encodeMsg(protocol.InFamilyCodes, 2,
		"DU123", "DU123_FAMILY",
		"DU456", "DU456_FAMILY"))

	select {
	case evt := <-familyCodes:
		if len(evt.Codes) != 2 ||
			evt.Codes[0].AccountID != "DU123" || evt.Codes[0].FamilyCode != "DU123_FAMILY" ||
			evt.Codes[1].AccountID != "DU456" || evt.Codes[1].FamilyCode != "DU456_FAMILY" {
			t.Errorf("familyCodes = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for familyCodes")
	}
}

func TestDispatch_SmartComponents(t *testing.T) {
	ch, _, _, _, smartComponents, _, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// smartComponents: msgType=82, reqId, count, per component (bitNumber,
	// exchange, exchangeLetter). No version field.
	d.Dispatch(encodeMsg(protocol.InSmartComponents, 403, 2,
		1, "NYSE", "N",
		2, "NASDAQ", "Q"))

	select {
	case evt := <-smartComponents:
		if evt.ReqID != 403 || len(evt.Components) != 2 ||
			evt.Components[0].BitNumber != 1 || evt.Components[0].Exchange != "NYSE" || evt.Components[0].ExchangeLetter != "N" ||
			evt.Components[1].BitNumber != 2 || evt.Components[1].Exchange != "NASDAQ" || evt.Components[1].ExchangeLetter != "Q" {
			t.Errorf("smartComponents = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for smartComponents")
	}
}

func TestDispatch_MarketRule(t *testing.T) {
	ch, _, _, _, _, marketRules, _, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// marketRule: msgType=93, marketRuleId, count, per increment (lowEdge,
	// increment). No version field.
	d.Dispatch(encodeMsg(protocol.InMarketRule, 26, 2,
		0.0, 0.01,
		1.0, 0.05))

	select {
	case evt := <-marketRules:
		if evt.RuleID != 26 || len(evt.Increments) != 2 ||
			evt.Increments[0].LowEdge != 0.0 || evt.Increments[0].Increment != 0.01 ||
			evt.Increments[1].LowEdge != 1.0 || evt.Increments[1].Increment != 0.05 {
			t.Errorf("marketRule = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for marketRule")
	}
}

func TestDispatch_TickEFP(t *testing.T) {
	ch, _, _, _, _, _, ticks, _, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// tickEFP: msgType=47, version, reqId, tickType, basisPoints,
	// formattedBasisPoints, impliedFuturesPrice, holdDays,
	// futureLastTradeDate, dividendImpact, dividendsToLastTradeDate. The
	// version field is hidden by Python's reflection dispatch but present
	// per EDecoder.cs TickEFPEvent.
	d.Dispatch(encodeMsg(protocol.InTickEFP, 1, 501, 38,
		12.5, "12.5%", 190.25, 30, "20261218", 0.15, 0.45))

	select {
	case evt := <-ticks:
		if evt.ReqID != 501 || evt.TickType != 38 || evt.EFP == nil {
			t.Fatalf("tickEFP = %+v", evt)
		}
		efp := evt.EFP
		if efp.BasisPoints != 12.5 || efp.FormattedBasisPoints != "12.5%" ||
			efp.ImpliedFuturesPrice != 190.25 || efp.HoldDays != 30 ||
			efp.FutureLastTradeDate != "20261218" || efp.DividendImpact != 0.15 ||
			efp.DividendsToLastTradeDate != 0.45 {
			t.Errorf("tickEFP = %+v", efp)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tickEFP")
	}
}

func TestDispatch_DeltaNeutralValidation(t *testing.T) {
	ch, _, _, _, _, _, _, system, _, _ := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// deltaNeutralValidation: msgType=56, version, reqId, conId, delta,
	// price (both Python and C# read a leading version).
	d.Dispatch(encodeMsg(protocol.InDeltaNeutralValidation, 1, 601, 265598, 0.5, 190.25))

	select {
	case evt := <-system:
		if evt.Type != event.SystemTypeDeltaNeutralValidation || evt.ReqID != 601 || evt.ConID != 265598 ||
			evt.Message != "delta=0.5 price=190.25" {
			t.Errorf("deltaNeutralValidation = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for deltaNeutralValidation")
	}
}

func TestDispatch_BondContractData(t *testing.T) {
	ch, _, _, _, _, _, _, _, contracts, errs := testChannelsWithRefData()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// bondContractData: msgType=18. At server 176 (>= SIZE_RULES=164) no
	// leading version field is read from the wire; version is implicitly 6,
	// so reqId (version>=3), the version>=2/4/5/6 blocks, aggGroup,
	// marketRuleIds, and the SIZE_RULES trio are all present.
	d.Dispatch(encodeMsg(protocol.InBondContractData,
		701,                 // reqId
		"912828U40", "BOND", // symbol, secType
		"912828U40", 2.375, // cusip, coupon
		"20261115", // lastTradeDateOrContractMonth
		"20161115", // issueDate
		"AAA",      // ratings
		"CORP",     // bondType
		"FIXED",    // couponType
		0, 0, 0,    // convertible, callable, putable
		"desc",         // descAppend
		"SMART", "USD", // exchange, currency
		"BOND MKT", "BOND", // marketName, tradingClass
		912828, 0.01, // conId, minTick
		"ACTIVETIM", "SMART", // orderTypes, validExchanges
		"", "", 0, "", // nextOptionDate, nextOptionType, nextOptionPartial, notes (version>=2)
		"US Treasury Bond", // longName (version>=4)
		"", 0.0,            // evRule, evMultiplier (version>=6)
		0,             // secIdListCount (version>=5)
		26,            // aggGroup
		"26",          // marketRuleIds
		"1", "1", "1", // minSize, sizeIncrement, suggestedSizeIncrement (SIZE_RULES)
	))

	select {
	case evt := <-contracts:
		if evt.ReqID != 701 || evt.Symbol != "912828U40" || evt.SecType != "BOND" ||
			evt.ConID != 912828 || evt.Exchange != "SMART" || evt.Currency != "USD" ||
			evt.LongName != "US Treasury Bond" {
			t.Errorf("bondContractData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for bondContractData")
	}

	select {
	case err := <-errs:
		t.Fatalf("unexpected BAD_MESSAGE error: %+v", err)
	default:
	}
}
