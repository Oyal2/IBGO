package dispatcher

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// protoMsg marshals a protobuf message and wraps it in the raw-int framing
// the transport delivers to Dispatch (length prefix already stripped):
// [4-byte big-endian (msgId + ProtobufMsgIDOffset)][proto bytes].
func protoMsg(t *testing.T, rawMsgID int, m proto.Message) []byte {
	t.Helper()
	body, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := make([]byte, 4+len(body))
	binary.BigEndian.PutUint32(out[:4], uint32(rawMsgID+protocol.ProtobufMsgIDOffset))
	copy(out[4:], body)
	return out
}

// TestDispatchProto_ExecutionDetails decodes a protobuf ExecutionDetails at
// serverVersion 201 and asserts the mapped event.Execution fields.
func TestDispatchProto_ExecutionDetails(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	msg := &protopb.ExecutionDetails{
		ReqId: proto.Int32(7),
		Contract: &protopb.Contract{
			ConId:    proto.Int32(265598),
			Symbol:   proto.String("AAPL"),
			SecType:  proto.String("STK"),
			Currency: proto.String("USD"),
		},
		Execution: &protopb.Execution{
			OrderId:                proto.Int32(42),
			ExecId:                 proto.String("0001-abc"),
			Time:                   proto.String("20250101-09:30:00"),
			AcctNumber:             proto.String("DU123"),
			Exchange:               proto.String("SMART"),
			Side:                   proto.String("BOT"),
			Shares:                 proto.String("100"),
			Price:                  proto.Float64(185.5),
			PermId:                 proto.Int64(123456789),
			ClientId:               proto.Int32(5),
			IsLiquidation:          proto.Bool(true),
			CumQty:                 proto.String("100"),
			AvgPrice:               proto.Float64(185.5),
			OrderRef:               proto.String("ref1"),
			LastLiquidity:          proto.Int32(2),
			IsPriceRevisionPending: proto.Bool(true),
			Submitter:              proto.String("someone"),
		},
	}

	d.Dispatch(protoMsg(t, protocol.InExecutionData, msg))

	select {
	case evt := <-recv.executions:
		if evt.ReqID != 7 || evt.OrderID != 42 || evt.ExecID != "0001-abc" {
			t.Errorf("ids: %+v", evt)
		}
		if evt.ConID != 265598 || evt.Symbol != "AAPL" || evt.SecType != "STK" || evt.Currency != "USD" {
			t.Errorf("contract: %+v", evt)
		}
		if evt.Account != "DU123" || evt.Exchange != "SMART" || evt.Side != "BOT" {
			t.Errorf("exec strings: %+v", evt)
		}
		if string(evt.Shares) != "100" || string(evt.CumQty) != "100" {
			t.Errorf("decimals: shares=%q cumQty=%q", evt.Shares, evt.CumQty)
		}
		if evt.Price != 185.5 || evt.AvgPrice != 185.5 || evt.PermID != 123456789 || evt.ClientID != 5 {
			t.Errorf("numerics: %+v", evt)
		}
		if evt.Liquidation != 1 || !evt.PendingPriceRevision || evt.Submitter != "someone" || evt.LastLiquidity != 2 {
			t.Errorf("flags: %+v", evt)
		}
		want, _ := time.Parse("20060102-15:04:05", "20250101-09:30:00")
		if !evt.Time.Equal(want) {
			t.Errorf("time = %v, want %v", evt.Time, want)
		}
		if evt.Done {
			t.Errorf("Done should be false for a detail row")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for execution event")
	}
}

// TestDispatchProto_ExecutionDetailsEnd decodes a protobuf ExecutionDetailsEnd
// and asserts the Done end-event.
func TestDispatchProto_ExecutionDetailsEnd(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InExecDetailsEnd, &protopb.ExecutionDetailsEnd{ReqId: proto.Int32(7)}))

	select {
	case evt := <-recv.executions:
		if evt.ReqID != 7 || !evt.Done {
			t.Errorf("end event = %+v, want ReqID=7 Done=true", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for execution end event")
	}
}

// TestDispatchProto_CommissionReport decodes a protobuf
// CommissionAndFeesReport and asserts the mapped event.Commission fields
// (bondYield -> Yield; yieldRedemptionDate string -> int).
func TestDispatchProto_CommissionReport(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobuf, testLogger(), Callbacks{})

	msg := &protopb.CommissionAndFeesReport{
		ExecId:              proto.String("0001-abc"),
		CommissionAndFees:   proto.Float64(1.25),
		Currency:            proto.String("USD"),
		RealizedPNL:         proto.Float64(42.5),
		BondYield:           proto.Float64(3.14),
		YieldRedemptionDate: proto.String("20251231"),
	}

	d.Dispatch(protoMsg(t, protocol.InCommissionReport, msg))

	select {
	case evt := <-recv.commissions:
		if evt.ExecID != "0001-abc" || evt.Commission != 1.25 || evt.Currency != "USD" {
			t.Errorf("commission: %+v", evt)
		}
		if evt.RealizedPNL != 42.5 || evt.Yield != 3.14 || evt.YieldRedemptionDate != 20251231 {
			t.Errorf("commission numerics: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for commission event")
	}
}
