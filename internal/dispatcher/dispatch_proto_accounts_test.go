package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// testChannelsAccounts wires up every channel touched by the tier-207
// accounts/positions protobuf decoders (Account, Portfolio, Positions,
// AccountSummary, PositionsMulti, AccountMulti, System), mirroring
// testChannelsWithMulti's shape for the additional Portfolio/AccountSummary
// channels those tests don't need.
func testChannelsAccounts() (Channels, *testRecvAccounts) {
	account := make(chan event.Account, 8)
	portfolio := make(chan event.Portfolio, 8)
	positions := make(chan event.Position, 8)
	accountSummary := make(chan event.AccountSummary, 8)
	positionsMulti := make(chan event.PositionMulti, 8)
	accountMulti := make(chan event.AccountMulti, 8)
	system := make(chan event.System, 8)

	ch := Channels{
		Ticks:          make(chan event.Tick, 8),
		Orders:         make(chan event.Order, 8),
		Bars:           make(chan event.Bar, 8),
		Errors:         make(chan event.IBError, 8),
		Positions:      positions,
		Account:        account,
		System:         system,
		Contracts:      make(chan event.ContractDetails, 8),
		Portfolio:      portfolio,
		AccountSummary: accountSummary,
		PositionsMulti: positionsMulti,
		AccountMulti:   accountMulti,
	}
	return ch, &testRecvAccounts{
		account:        account,
		portfolio:      portfolio,
		positions:      positions,
		accountSummary: accountSummary,
		positionsMulti: positionsMulti,
		accountMulti:   accountMulti,
		system:         system,
	}
}

type testRecvAccounts struct {
	account        chan event.Account
	portfolio      chan event.Portfolio
	positions      chan event.Position
	accountSummary chan event.AccountSummary
	positionsMulti chan event.PositionMulti
	accountMulti   chan event.AccountMulti
	system         chan event.System
}

// TestDispatchProto_AccountValue_ValueStaysRawString proves that
// AccountValue.value is carried straight into event.Account.Value as a raw
// string and is NEVER parsed into a numeric/Decimal type, even for a
// classically-numeric tag like NetLiquidation — mirroring decoder.py
// processAccountValueMsgProtoBuf, which reads `.value` directly with no
// Decimal(...) wrapping (contrast with TestDispatchProto_Position_PositionBecomesDecimal
// below, where the analogous `.position` field IS parsed).
func TestDispatchProto_AccountValue_ValueStaysRawString(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.AccountValue{
		Key:         proto.String("NetLiquidation"),
		Value:       proto.String("100000.50"),
		Currency:    proto.String("USD"),
		AccountName: proto.String("DU12345"),
	}
	d.Dispatch(protoMsg(t, protocol.InAcctValue, msg))

	select {
	case evt := <-recv.account:
		if evt.Key != "NetLiquidation" || evt.Currency != "USD" || evt.Account != "DU12345" {
			t.Errorf("account value = %+v", evt)
		}
		// The value must be the exact wire string, of type string (Go's type
		// system already enforces this — event.Account.Value is a string
		// field, not decimal.Decimal), and must not have been reformatted.
		if evt.Value != "100000.50" {
			t.Errorf("Value = %q, want raw wire string %q (unparsed)", evt.Value, "100000.50")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for account value event")
	}
}

// TestDispatchProto_Position_PositionBecomesDecimal proves the contrasting
// behavior: Position.position IS parsed into decimal.Decimal at decode
// time, unlike AccountValue.value/AccountSummary.value/
// AccountUpdateMulti.value above/below, which stay raw strings.
func TestDispatchProto_Position_PositionBecomesDecimal(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.Position{
		Account: proto.String("DU12345"),
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Exchange: proto.String("SMART"),
			Currency: proto.String("USD"),
		},
		Position: proto.String("100.5"),
		AvgCost:  proto.Float64(150.25),
	}
	d.Dispatch(protoMsg(t, protocol.InPositionData, msg))

	select {
	case evt := <-recv.positions:
		if evt.Account != "DU12345" || evt.ConID != 265598 || evt.Symbol != "AAPL" ||
			evt.SecType != "STK" || evt.Exchange != "SMART" || evt.Currency != "USD" {
			t.Errorf("position contract fields = %+v", evt)
		}
		if evt.Quantity != decimal.Decimal("100.5") {
			t.Errorf("Quantity = %q, want decimal.Decimal(%q)", evt.Quantity, "100.5")
		}
		if evt.AvgCost != 150.25 || evt.Done {
			t.Errorf("position numerics = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for position event")
	}
}

// TestDispatchProto_Position_NoContract asserts the early-return: a
// Position message with no contract sub-message delivers nothing.
func TestDispatchProto_Position_NoContract(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPositionData, &protopb.Position{
		Account:  proto.String("DU12345"),
		Position: proto.String("100"),
	}))

	select {
	case evt := <-recv.positions:
		t.Fatalf("expected no event when contract is absent, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
		// expected: nothing delivered
	}
}

// TestDispatchProto_PositionEnd_EmptyMessage proves that PositionEnd, which
// has zero proto fields, still unmarshals as a no-op and fires the
// zero-arg Done=true completion event.
func TestDispatchProto_PositionEnd_EmptyMessage(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPositionEnd, &protopb.PositionEnd{}))

	select {
	case evt := <-recv.positions:
		if !evt.Done {
			t.Errorf("positionEnd = %+v, want Done=true", evt)
		}
		if evt.Account != "" || evt.ConID != 0 || evt.Symbol != "" {
			t.Errorf("positionEnd should carry no data, got %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for positionEnd event")
	}
}

// TestDispatchProto_PortfolioValue decodes a PortfolioValue and asserts
// contract + numeric fields, and that position decodes to decimal.Decimal.
func TestDispatchProto_PortfolioValue(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.PortfolioValue{
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Exchange: proto.String("SMART"),
			Currency: proto.String("USD"),
		},
		Position:      proto.String("50.25"),
		MarketPrice:   proto.Float64(185.5),
		MarketValue:   proto.Float64(9321.4),
		AverageCost:   proto.Float64(150.0),
		UnrealizedPNL: proto.Float64(1785.4),
		RealizedPNL:   proto.Float64(0),
		AccountName:   proto.String("DU12345"),
	}
	d.Dispatch(protoMsg(t, protocol.InPortfolioValue, msg))

	select {
	case evt := <-recv.portfolio:
		if evt.Account != "DU12345" || evt.ConID != 265598 || evt.Symbol != "AAPL" ||
			evt.SecType != "STK" || evt.Exchange != "SMART" || evt.Currency != "USD" {
			t.Errorf("portfolio contract fields = %+v", evt)
		}
		if evt.Quantity != decimal.Decimal("50.25") {
			t.Errorf("Quantity = %q, want decimal.Decimal(%q)", evt.Quantity, "50.25")
		}
		if evt.MarketPrice != 185.5 || evt.MarketValue != 9321.4 || evt.AvgCost != 150.0 || evt.UnrealizedPNL != 1785.4 {
			t.Errorf("portfolio numerics = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for portfolio event")
	}
}

// TestDispatchProto_PortfolioValue_NoContract asserts the early-return: a
// PortfolioValue with no contract sub-message delivers nothing.
func TestDispatchProto_PortfolioValue_NoContract(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPortfolioValue, &protopb.PortfolioValue{
		Position: proto.String("50"),
	}))

	select {
	case evt := <-recv.portfolio:
		t.Fatalf("expected no event when contract is absent, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
		// expected: nothing delivered
	}
}

// TestDispatchProto_AcctUpdateTime asserts the timestamp is delivered as an
// Account event keyed "AccountTime", matching the legacy handler.
func TestDispatchProto_AcctUpdateTime(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InAcctUpdateTime, &protopb.AccountUpdateTime{
		TimeStamp: proto.String("12:34"),
	}))

	select {
	case evt := <-recv.account:
		if evt.Key != "AccountTime" || evt.Value != "12:34" {
			t.Errorf("acctUpdateTime = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for acctUpdateTime event")
	}
}

// TestDispatchProto_AccountDataEnd asserts the Done end-event carries the
// account name.
func TestDispatchProto_AccountDataEnd(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InAcctDownloadEnd, &protopb.AccountDataEnd{
		AccountName: proto.String("DU12345"),
	}))

	select {
	case evt := <-recv.account:
		if evt.Account != "DU12345" || !evt.Done {
			t.Errorf("accountDataEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountDataEnd event")
	}
}

// TestDispatchProto_ManagedAccounts proves accountsList (a single
// comma-separated string field, not a repeated proto type) is split/trimmed
// into the OnManagedAccounts callback exactly like the legacy handler,
// while the raw comma-separated string is preserved verbatim on the
// System event's Message field.
func TestDispatchProto_ManagedAccounts(t *testing.T) {
	ch, recv := testChannelsAccounts()
	var gotAccounts []string
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{
		OnManagedAccounts: func(accounts []string) { gotAccounts = accounts },
	})

	d.Dispatch(protoMsg(t, protocol.InManagedAccts, &protopb.ManagedAccounts{
		AccountsList: proto.String("DU12345, DU67890"),
	}))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeConnected || evt.Message != "DU12345, DU67890" {
			t.Errorf("managedAccounts system event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for managedAccounts system event")
	}

	if len(gotAccounts) != 2 || gotAccounts[0] != "DU12345" || gotAccounts[1] != "DU67890" {
		t.Errorf("OnManagedAccounts callback = %v, want [DU12345 DU67890]", gotAccounts)
	}
}

// TestDispatchProto_AccountSummary_ValueStaysRawString mirrors the
// AccountValue test above for the reqAccountSummary family: value stays a
// raw wire string.
func TestDispatchProto_AccountSummary_ValueStaysRawString(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.AccountSummary{
		ReqId:    proto.Int32(9),
		Account:  proto.String("DU12345"),
		Tag:      proto.String("NetLiquidation"),
		Value:    proto.String("100000.50"),
		Currency: proto.String("USD"),
	}
	d.Dispatch(protoMsg(t, protocol.InAccountSummary, msg))

	select {
	case evt := <-recv.accountSummary:
		if evt.ReqID != 9 || evt.Account != "DU12345" || evt.Tag != "NetLiquidation" || evt.Currency != "USD" {
			t.Errorf("accountSummary = %+v", evt)
		}
		if evt.Value != "100000.50" {
			t.Errorf("Value = %q, want raw wire string %q (unparsed)", evt.Value, "100000.50")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountSummary event")
	}
}

// TestDispatchProto_AccountSummaryEnd asserts the reqId defaults to
// NO_VALID_ID (-1) when absent from the wire.
func TestDispatchProto_AccountSummaryEnd(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InAccountSummaryEnd, &protopb.AccountSummaryEnd{}))

	select {
	case evt := <-recv.accountSummary:
		if !evt.Done || evt.ReqID != -1 {
			t.Errorf("accountSummaryEnd = %+v, want Done=true ReqID=-1 (NO_VALID_ID)", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountSummaryEnd event")
	}
}

// TestDispatchProto_PositionMulti decodes a PositionMulti and asserts
// position decodes to decimal.Decimal.
func TestDispatchProto_PositionMulti(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.PositionMulti{
		ReqId:   proto.Int32(5),
		Account: proto.String("DU12345"),
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Exchange: proto.String("SMART"),
			Currency: proto.String("USD"),
		},
		Position:  proto.String("25.75"),
		AvgCost:   proto.Float64(150.0),
		ModelCode: proto.String("TECH"),
	}
	d.Dispatch(protoMsg(t, protocol.InPositionMulti, msg))

	select {
	case evt := <-recv.positionsMulti:
		if evt.ReqID != 5 || evt.Account != "DU12345" || evt.ModelCode != "TECH" ||
			evt.ConID != 265598 || evt.Symbol != "AAPL" || evt.SecType != "STK" {
			t.Errorf("positionMulti = %+v", evt)
		}
		if evt.Position != decimal.Decimal("25.75") {
			t.Errorf("Position = %q, want decimal.Decimal(%q)", evt.Position, "25.75")
		}
		if evt.AvgCost != 150.0 || evt.Done {
			t.Errorf("positionMulti numerics = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for positionMulti event")
	}
}

// TestDispatchProto_PositionMulti_NoContract asserts the early-return.
func TestDispatchProto_PositionMulti_NoContract(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPositionMulti, &protopb.PositionMulti{
		ReqId:   proto.Int32(5),
		Account: proto.String("DU12345"),
	}))

	select {
	case evt := <-recv.positionsMulti:
		t.Fatalf("expected no event when contract is absent, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
		// expected: nothing delivered
	}
}

// TestDispatchProto_PositionMultiEnd asserts the Done end-event.
func TestDispatchProto_PositionMultiEnd(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPositionMultiEnd, &protopb.PositionMultiEnd{ReqId: proto.Int32(5)}))

	select {
	case evt := <-recv.positionsMulti:
		if !evt.Done || evt.ReqID != 5 {
			t.Errorf("positionMultiEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for positionMultiEnd event")
	}
}

// TestDispatchProto_AccountUpdateMulti_ValueStaysRawString mirrors the
// AccountValue/AccountSummary tests for the reqAccountUpdatesMulti family.
func TestDispatchProto_AccountUpdateMulti_ValueStaysRawString(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	msg := &protopb.AccountUpdateMulti{
		ReqId:     proto.Int32(9),
		Account:   proto.String("DU12345"),
		ModelCode: proto.String("TECH"),
		Key:       proto.String("NetLiquidation"),
		Value:     proto.String("100000.50"),
		Currency:  proto.String("USD"),
	}
	d.Dispatch(protoMsg(t, protocol.InAccountUpdateMulti, msg))

	select {
	case evt := <-recv.accountMulti:
		if evt.ReqID != 9 || evt.Account != "DU12345" || evt.ModelCode != "TECH" ||
			evt.Key != "NetLiquidation" || evt.Currency != "USD" {
			t.Errorf("accountUpdateMulti = %+v", evt)
		}
		if evt.Value != "100000.50" {
			t.Errorf("Value = %q, want raw wire string %q (unparsed)", evt.Value, "100000.50")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountUpdateMulti event")
	}
}

// TestDispatchProto_AccountUpdateMultiEnd asserts the Done end-event.
func TestDispatchProto_AccountUpdateMultiEnd(t *testing.T) {
	ch, recv := testChannelsAccounts()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufAccountsPositions, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InAccountUpdateMultiEnd, &protopb.AccountUpdateMultiEnd{ReqId: proto.Int32(9)}))

	select {
	case evt := <-recv.accountMulti:
		if !evt.Done || evt.ReqID != 9 {
			t.Errorf("accountUpdateMultiEnd = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for accountUpdateMultiEnd event")
	}
}
