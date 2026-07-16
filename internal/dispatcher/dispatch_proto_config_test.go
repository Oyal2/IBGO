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

// TestDispatchProto_ConfigResponse decodes a protobuf ConfigResponse
// (IN 110) and asserts the nested LockAndExit/Messages/Api/Orders map
// through onto twsconfig.Settings.
func TestDispatchProto_ConfigResponse(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.ConfigResponse{
		ReqId: proto.Int32(1),
		LockAndExit: &protopb.LockAndExitConfig{
			AutoLogoffTime: proto.String("23:00"),
		},
		Messages: []*protopb.MessageConfig{
			{Id: proto.Int32(10197), Enabled: proto.Bool(true)},
		},
		Api: &protopb.ApiConfig{
			Precautions: &protopb.ApiPrecautionsConfig{
				BypassBondWarning: proto.Bool(true),
			},
			Settings: &protopb.ApiSettingsConfig{
				SocketPort: proto.Int32(7497),
			},
		},
		Orders: &protopb.OrdersConfig{
			SmartRouting: &protopb.OrdersSmartRoutingConfig{
				DefaultAlgorithm: proto.String("Adaptive"),
			},
		},
	}

	d.Dispatch(protoMsg(t, protocol.InConfigResponse, msg))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeConfig || evt.ReqID != 1 {
			t.Fatalf("evt = %+v, want Type=Config ReqID=1", evt)
		}
		if evt.Config == nil {
			t.Fatal("Config is nil")
		}
		if evt.Config.LockAndExit == nil || evt.Config.LockAndExit.AutoLogoffTime != "23:00" {
			t.Errorf("LockAndExit = %+v", evt.Config.LockAndExit)
		}
		if len(evt.Config.Messages) != 1 || evt.Config.Messages[0].ID != 10197 || !evt.Config.Messages[0].Enabled {
			t.Errorf("Messages = %+v", evt.Config.Messages)
		}
		if evt.Config.Api == nil || !evt.Config.Api.Precautions.BypassBondWarning || evt.Config.Api.Settings.SocketPort != 7497 {
			t.Errorf("Api = %+v", evt.Config.Api)
		}
		if evt.Config.Orders == nil || evt.Config.Orders.SmartRouting.DefaultAlgorithm != "Adaptive" {
			t.Errorf("Orders = %+v", evt.Config.Orders)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for config response event")
	}
}

// TestDispatchProto_ConfigResponse_AbsentSubMessages asserts every
// sub-message stays nil when absent from the wire, rather than being
// populated with zero-value structs.
func TestDispatchProto_ConfigResponse_AbsentSubMessages(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	d.Dispatch(protoMsg(t, protocol.InConfigResponse, &protopb.ConfigResponse{ReqId: proto.Int32(2)}))

	select {
	case evt := <-recv.system:
		if evt.Config == nil {
			t.Fatal("Config is nil")
		}
		if evt.Config.LockAndExit != nil || evt.Config.Api != nil || evt.Config.Orders != nil || evt.Config.Messages != nil {
			t.Errorf("expected all sub-fields nil/empty, got %+v", evt.Config)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for config response event")
	}
}

// TestDispatchProto_UpdateConfigResponse decodes a protobuf
// UpdateConfigResponse (IN 111) and asserts status/message/changed
// fields/errors/warnings map through onto twsconfig.UpdateResult.
func TestDispatchProto_UpdateConfigResponse(t *testing.T) {
	ch, recv := testChannels()
	d := NewMessageDispatcher(context.Background(), ch, protocol.MinServerVerProtobufRestMessages3, testLogger(), Callbacks{})

	msg := &protopb.UpdateConfigResponse{
		ReqId:         proto.Int32(3),
		Status:        proto.String("PENDING_CONFIRMATION"),
		Message:       proto.String("confirmation required"),
		ChangedFields: []string{"api.settings.socketPort"},
		Errors:        []string{},
		Warnings: []*protopb.UpdateConfigWarning{
			{MessageId: proto.Int32(10197), Title: proto.String("Warning"), Message: proto.String("are you sure?")},
		},
	}

	d.Dispatch(protoMsg(t, protocol.InUpdateConfigResponse, msg))

	select {
	case evt := <-recv.system:
		if evt.Type != event.SystemTypeConfigUpdate || evt.ReqID != 3 {
			t.Fatalf("evt = %+v, want Type=ConfigUpdate ReqID=3", evt)
		}
		if evt.ConfigUpdate == nil {
			t.Fatal("ConfigUpdate is nil")
		}
		if evt.ConfigUpdate.Status != "PENDING_CONFIRMATION" || evt.ConfigUpdate.Message != "confirmation required" {
			t.Errorf("status/message: %+v", evt.ConfigUpdate)
		}
		if len(evt.ConfigUpdate.ChangedFields) != 1 || evt.ConfigUpdate.ChangedFields[0] != "api.settings.socketPort" {
			t.Errorf("ChangedFields = %+v", evt.ConfigUpdate.ChangedFields)
		}
		if len(evt.ConfigUpdate.Warnings) != 1 || evt.ConfigUpdate.Warnings[0].MessageID != 10197 {
			t.Errorf("Warnings = %+v", evt.ConfigUpdate.Warnings)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for update config response event")
	}
}
