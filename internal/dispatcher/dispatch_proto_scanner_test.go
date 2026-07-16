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
	"github.com/Oyal2/IBGO/order"
)

// TestDispatchProto_ScannerParameters decodes a protobuf ScannerParameters
// (IN 19) and asserts the mapped XML document.
func TestDispatchProto_ScannerParameters(t *testing.T) {
	ch, _, scannerParams := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	const xml = "<?xml version=\"1.0\" encoding=\"UTF-8\"?><ScanParameterResponse/>"
	d.Dispatch(protoMsg(t, protocol.InScannerParameters, &protopb.ScannerParameters{Xml: proto.String(xml)}))

	select {
	case evt := <-scannerParams:
		if evt.XML != xml {
			t.Errorf("xml = %q, want %q", evt.XML, xml)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner parameters")
	}
}

// TestDispatchProto_ScannerData decodes a protobuf ScannerData (IN 20) with
// two elements and asserts both rows plus a synthesized terminal Done
// event, mirroring decoder.py processScannerDataMsgProtoBuf.
func TestDispatchProto_ScannerData(t *testing.T) {
	ch, scannerData, _ := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	msg := &protopb.ScannerData{
		ReqId: proto.Int32(61),
		ScannerDataElement: []*protopb.ScannerDataElement{
			{
				Rank: proto.Int32(1),
				Contract: &protopb.Contract{
					ConId:    proto.Int32(265598),
					Symbol:   proto.String("AAPL"),
					SecType:  proto.String("STK"),
					Exchange: proto.String("SMART"),
					Currency: proto.String("USD"),
				},
				MarketName: proto.String("NMS"),
			},
			{
				Rank: proto.Int32(2),
				Contract: &protopb.Contract{
					ConId:    proto.Int32(76792991),
					Symbol:   proto.String("TSLA"),
					SecType:  proto.String("STK"),
					Exchange: proto.String("SMART"),
					Currency: proto.String("USD"),
				},
				MarketName: proto.String("NMS"),
				Distance:   proto.String("distance"),
				Benchmark:  proto.String("benchmark"),
				Projection: proto.String("projection"),
				ComboKey:   proto.String("legs"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InScannerData, msg))

	select {
	case evt := <-scannerData:
		if evt.ReqID != 61 || evt.Rank != 1 || evt.ConID != 265598 ||
			evt.Symbol != "AAPL" || evt.SecType != "STK" || evt.Exchange != "SMART" ||
			evt.Currency != "USD" || evt.MarketName != "NMS" || evt.Done {
			t.Errorf("row[0] = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data row 0")
	}

	select {
	case evt := <-scannerData:
		if evt.ReqID != 61 || evt.Rank != 2 || evt.ConID != 76792991 ||
			evt.Symbol != "TSLA" || evt.Distance != "distance" ||
			evt.Benchmark != "benchmark" || evt.Projection != "projection" ||
			evt.LegsStr != "legs" || evt.MarketName != "NMS" || evt.Done {
			t.Errorf("row[1] = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data row 1")
	}

	select {
	case evt := <-scannerData:
		if !evt.Done || evt.ReqID != 61 || evt.Symbol != "" {
			t.Errorf("end event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data end")
	}
}

// TestDispatchProto_ScannerData_MarketNameGatedOnContract proves the quirk
// documented in handleScannerDataProto: marketName is populated ONLY when
// the element's contract sub-message is present, even though marketName
// itself is an independent optional field carried on the wire.
func TestDispatchProto_ScannerData_MarketNameGatedOnContract(t *testing.T) {
	ch, scannerData, _ := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	msg := &protopb.ScannerData{
		ReqId: proto.Int32(70),
		ScannerDataElement: []*protopb.ScannerDataElement{
			{
				// marketName carried on the wire, but contract is absent —
				// the official decoder still leaves marketName unset here.
				Rank:       proto.Int32(1),
				MarketName: proto.String("NMS"),
				Distance:   proto.String("d1"),
			},
		},
	}
	d.Dispatch(protoMsg(t, protocol.InScannerData, msg))

	select {
	case evt := <-scannerData:
		if evt.MarketName != "" {
			t.Errorf("MarketName = %q, want empty (contract absent)", evt.MarketName)
		}
		if evt.Rank != 1 || evt.Distance != "d1" || evt.ConID != 0 || evt.Symbol != "" {
			t.Errorf("row = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data row")
	}

	select {
	case evt := <-scannerData:
		if !evt.Done || evt.ReqID != 70 {
			t.Errorf("end event = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data end")
	}
}

// TestDispatchProto_ScannerData_EndFiresWithZeroElements proves the
// protobuf-only quirk that scannerDataEnd is synthesized unconditionally
// after the element loop — there is no dedicated wire-level end message,
// unlike the legacy NUL-delimited format's explicit row count.
func TestDispatchProto_ScannerData_EndFiresWithZeroElements(t *testing.T) {
	ch, scannerData, _ := testChannelsWithScanner()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InScannerData, &protopb.ScannerData{ReqId: proto.Int32(80)}))

	select {
	case evt := <-scannerData:
		if !evt.Done || evt.ReqID != 80 {
			t.Errorf("end event = %+v, want Done=true ReqID=80", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for scanner data end with zero elements")
	}

	select {
	case extra := <-scannerData:
		t.Errorf("unexpected extra scanner data event: %+v", extra)
	default:
	}
}

// TestDispatchProto_FundamentalData decodes a protobuf FundamentalsData
// (IN 51) and asserts the mapped XML report.
func TestDispatchProto_FundamentalData(t *testing.T) {
	fundamentalData := make(chan event.FundamentalData, 4)
	ch := Channels{
		Ticks:           make(chan event.Tick, 16),
		Orders:          make(chan event.Order, 16),
		Bars:            make(chan event.Bar, 16),
		Errors:          make(chan event.IBError, 16),
		Positions:       make(chan event.Position, 16),
		Account:         make(chan event.Account, 16),
		System:          make(chan event.System, 16),
		Contracts:       make(chan event.ContractDetails, 16),
		FundamentalData: fundamentalData,
	}
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	msg := &protopb.FundamentalsData{
		ReqId: proto.Int32(501),
		Data:  proto.String("<ReportSnapshot/>"),
	}
	d.Dispatch(protoMsg(t, protocol.InFundamentalData, msg))

	select {
	case evt := <-fundamentalData:
		if evt.ReqID != 501 || evt.Data != "<ReportSnapshot/>" {
			t.Errorf("fundamentalData = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for fundamentalData")
	}
}

// TestDispatchProto_PnL decodes a protobuf PnL (IN 94) and asserts
// Single=false with the mapped float fields.
func TestDispatchProto_PnL(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	msg := &protopb.PnL{
		ReqId:         proto.Int32(17),
		DailyPnL:      proto.Float64(125.5),
		UnrealizedPnL: proto.Float64(-30.25),
		RealizedPnL:   proto.Float64(10.0),
	}
	d.Dispatch(protoMsg(t, protocol.InPnL, msg))

	select {
	case evt := <-pnl:
		if evt.ReqID != 17 || evt.DailyPnL != 125.5 || evt.UnrealizedPnL != -30.25 || evt.RealizedPnL != 10.0 {
			t.Errorf("PnL = %+v", evt)
		}
		if evt.Single {
			t.Error("Single = true on account-level PnL")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnL event")
	}
}

// TestDispatchProto_PnL_AbsentFields asserts the UNSET_DOUBLE
// (math.MaxFloat64) fallback for absent optional PnL fields.
func TestDispatchProto_PnL_AbsentFields(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPnL, &protopb.PnL{ReqId: proto.Int32(17)}))

	select {
	case evt := <-pnl:
		if evt.DailyPnL != order.UnsetFloat || evt.UnrealizedPnL != order.UnsetFloat || evt.RealizedPnL != order.UnsetFloat {
			t.Errorf("absent PnL fields = %+v, want UnsetFloat", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnL event")
	}
}

// TestDispatchProto_PnLSingle decodes a protobuf PnLSingle (IN 95) and
// asserts Single=true with the Decimal position and float fields mapped.
func TestDispatchProto_PnLSingle(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	msg := &protopb.PnLSingle{
		ReqId:         proto.Int32(18),
		Position:      proto.String("100"),
		DailyPnL:      proto.Float64(5.5),
		UnrealizedPnL: proto.Float64(1.25),
		RealizedPnL:   proto.Float64(0.0),
		Value:         proto.Float64(15000.0),
	}
	d.Dispatch(protoMsg(t, protocol.InPnLSingle, msg))

	select {
	case evt := <-pnl:
		if !evt.Single {
			t.Error("Single = false on pnlSingle")
		}
		if evt.ReqID != 18 || evt.Position != decimal.Decimal("100") || evt.DailyPnL != 5.5 || evt.Value != 15000.0 {
			t.Errorf("PnLSingle = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnLSingle event")
	}
}

// TestDispatchProto_PnLSingle_AbsentPosition asserts the Decimal Unset
// ("") fallback for an absent position field.
func TestDispatchProto_PnLSingle_AbsentPosition(t *testing.T) {
	ch, pnl, _, _ := testChannelsWithPnL()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufScanData, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InPnLSingle, &protopb.PnLSingle{ReqId: proto.Int32(18)}))

	select {
	case evt := <-pnl:
		if evt.Position != decimal.Unset {
			t.Errorf("Position = %q, want Unset", evt.Position)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for PnLSingle event")
	}
}
