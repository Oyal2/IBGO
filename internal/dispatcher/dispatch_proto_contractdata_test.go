package dispatcher

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// TestDispatchProto_ContractData decodes a protobuf ContractData (IN 10)
// and asserts the mapped event.ContractDetails fields, including a fund
// field and the ineligibility reason list to prove the tier-205 struct
// extension is wired end-to-end.
func TestDispatchProto_ContractData(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufContractData, testLogger(), Callbacks{})

	msg := &protopb.ContractData{
		ReqId: proto.Int32(7),
		Contract: &protopb.Contract{
			ConId:                        proto.Int32(265598),
			Symbol:                       proto.String("AAPL"),
			SecType:                      proto.String("STK"),
			LastTradeDateOrContractMonth: proto.String("20250620 09:30:00"),
			Exchange:                     proto.String("SMART"),
			Currency:                     proto.String("USD"),
			LocalSymbol:                  proto.String("AAPL"),
			TradingClass:                 proto.String("AAPL"),
			PrimaryExch:                  proto.String("NASDAQ"),
			LastTradeDate:                proto.String("20250620"),
		},
		ContractDetails: &protopb.ContractDetails{
			MarketName:     proto.String("AAPL"),
			MinTick:        proto.String("0.01"),
			OrderTypes:     proto.String("ACTIVETIM,ADJUST"),
			ValidExchanges: proto.String("SMART,AMEX"),
			LongName:       proto.String("APPLE INC"),
			Industry:       proto.String("Technology"),
			Category:       proto.String("Computers"),
			Subcategory:    proto.String("Computers"),
			TimeZoneId:     proto.String("US/Eastern"),
			TradingHours:   proto.String("20250620:0930-20250620:1600"),
			LiquidHours:    proto.String("20250620:0930-20250620:1600"),
			AggGroup:       proto.Int32(1),
			MarketRuleIds:  proto.String("26,26"),
			StockType:      proto.String("COMMON"),
			MinSize:        proto.String("1"),
			SizeIncrement:  proto.String("1"),

			// Fund fields (proves the new fund extension end-to-end).
			FundName:   proto.String("Example Fund"),
			FundFamily: proto.String("Example Family"),
			FundType:   proto.String("Open-End"),
			FundClosed: proto.Bool(true),

			// Ineligibility reasons (proves the new list extension
			// end-to-end).
			IneligibilityReasonList: []*protopb.IneligibilityReason{
				{Id: proto.String("REASON1"), Description: proto.String("Not eligible for trading")},
				{Id: proto.String("REASON2"), Description: proto.String("Restricted")},
			},
		},
	}

	d.Dispatch(protoMsg(t, protocol.InContractData, msg))

	select {
	case evt := <-recv.contracts:
		if evt.ReqID != 7 || evt.ConID != 265598 || evt.Symbol != "AAPL" {
			t.Fatalf("ids: %+v", evt)
		}
		if evt.LastTradeDateOrContractMonth != "20250620" || evt.LastTradeTime != "09:30:00" {
			t.Errorf("lastTradeDate split: dateOrMonth=%q time=%q, want 20250620 / 09:30:00",
				evt.LastTradeDateOrContractMonth, evt.LastTradeTime)
		}
		if evt.LastTradeDate != "20250620" {
			t.Errorf("LastTradeDate = %q, want 20250620 (Contract-level field, distinct from split)", evt.LastTradeDate)
		}
		if evt.PrimaryExchange != "NASDAQ" {
			t.Errorf("PrimaryExchange = %q, want NASDAQ", evt.PrimaryExchange)
		}
		if evt.MarketName != "AAPL" || evt.MinTick != 0.01 {
			t.Errorf("marketName/minTick: %+v", evt)
		}
		if evt.LongName != "APPLE INC" || evt.Industry != "Technology" {
			t.Errorf("longName/industry: %+v", evt)
		}
		if evt.AggGroup != 1 || evt.MarketRuleIDs != "26,26" || evt.StockType != "COMMON" {
			t.Errorf("aggGroup/marketRuleIds/stockType: %+v", evt)
		}
		if string(evt.MinSize) != "1" || string(evt.SizeIncrement) != "1" {
			t.Errorf("minSize/sizeIncrement: minSize=%q sizeIncrement=%q", evt.MinSize, evt.SizeIncrement)
		}
		if evt.FundName != "Example Fund" || evt.FundFamily != "Example Family" ||
			evt.FundType != "Open-End" || !evt.FundClosed {
			t.Errorf("fund fields: %+v", evt)
		}
		if len(evt.IneligibilityReasonList) != 2 ||
			evt.IneligibilityReasonList[0].ID != "REASON1" ||
			evt.IneligibilityReasonList[0].Description != "Not eligible for trading" ||
			evt.IneligibilityReasonList[1].ID != "REASON2" {
			t.Errorf("ineligibilityReasonList = %+v", evt.IneligibilityReasonList)
		}
		if evt.Done {
			t.Errorf("Done = true, want false for a data message")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for contract data event")
	}
}

// TestDispatchProto_ContractData_MissingSubMessage mirrors decoder.py
// processContractDataMsgProtoBuf's early return: absent contract or
// contractDetails delivers nothing.
func TestDispatchProto_ContractData_MissingSubMessage(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufContractData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InContractData, &protopb.ContractData{ReqId: proto.Int32(1)}))

	select {
	case evt := <-recv.contracts:
		t.Fatalf("expected no event for missing sub-message, got %+v", evt)
	case <-time.After(100 * time.Millisecond):
		// Expected: nothing delivered.
	}
}

// TestDispatchProto_BondContractData decodes a protobuf ContractData routed
// through IN_BOND_CONTRACT_DATA (IN 18) and asserts the bond-specific
// isBond=true split behavior: lastTradeDateOrContractMonth's first segment
// becomes Maturity (not LastTradeDateOrContractMonth), and a third
// whitespace segment overwrites TimeZoneID.
func TestDispatchProto_BondContractData(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufContractData, testLogger(), Callbacks{})

	msg := &protopb.ContractData{
		ReqId: proto.Int32(3),
		Contract: &protopb.Contract{
			ConId:                        proto.Int32(999),
			Symbol:                       proto.String("912828U40"),
			SecType:                      proto.String("BOND"),
			LastTradeDateOrContractMonth: proto.String("20301115 00:00:00 US/Central"),
			Exchange:                     proto.String("SMART"),
			Currency:                     proto.String("USD"),
		},
		ContractDetails: &protopb.ContractDetails{
			MarketName: proto.String("912828U40"),
			TimeZoneId: proto.String("US/Eastern"),
			Cusip:      proto.String("912828U40"),
			Ratings:    proto.String("AAA"),
			BondType:   proto.String("TREASURY"),
			Coupon:     proto.Float64(2.5),
			Callable:   proto.Bool(false),
			Puttable:   proto.Bool(false),
		},
	}

	d.Dispatch(protoMsg(t, protocol.InBondContractData, msg))

	select {
	case evt := <-recv.contracts:
		if evt.ReqID != 3 || evt.ConID != 999 {
			t.Fatalf("ids: %+v", evt)
		}
		if evt.Maturity != "20301115" {
			t.Errorf("Maturity = %q, want 20301115", evt.Maturity)
		}
		// For a bond, setLastTradeDate's split[0] only overwrites Maturity;
		// the contract-level LastTradeDateOrContractMonth field (set by
		// decodeContract from the raw wire value) is left untouched.
		if evt.LastTradeDateOrContractMonth != "20301115 00:00:00 US/Central" {
			t.Errorf("LastTradeDateOrContractMonth = %q, want raw unsplit value for a bond", evt.LastTradeDateOrContractMonth)
		}
		if evt.LastTradeTime != "00:00:00" {
			t.Errorf("LastTradeTime = %q, want 00:00:00", evt.LastTradeTime)
		}
		// The third split segment overwrites TimeZoneID (was "US/Eastern"
		// from contractDetailsProto.timeZoneId).
		if evt.TimeZoneID != "US/Central" {
			t.Errorf("TimeZoneID = %q, want US/Central (overwritten by 3rd split segment)", evt.TimeZoneID)
		}
		if evt.CUSIP != "912828U40" || evt.Ratings != "AAA" || evt.BondType != "TREASURY" || evt.Coupon != 2.5 {
			t.Errorf("bond fields: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for bond contract data event")
	}
}

// TestDispatchProto_ContractDataEnd decodes a protobuf ContractDataEnd
// (IN 52) and asserts the Done event.
func TestDispatchProto_ContractDataEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufContractData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InContractDataEnd, &protopb.ContractDataEnd{ReqId: proto.Int32(7)}))

	select {
	case evt := <-recv.contracts:
		if !evt.Done || evt.ReqID != 7 {
			t.Errorf("evt = %+v, want Done=true ReqID=7", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for contract data end event")
	}
}
