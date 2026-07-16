package dispatcher

import (
	"context"
	"testing"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/protocol"
)

func testChannelsWithDisplayGroupAndVerify() (Channels, chan event.DisplayGroup, chan event.Verify) {
	displayGroups := make(chan event.DisplayGroup, 8)
	verify := make(chan event.Verify, 8)

	ch := Channels{
		Ticks:         make(chan event.Tick, 16),
		Orders:        make(chan event.Order, 16),
		Bars:          make(chan event.Bar, 16),
		Errors:        make(chan event.IBError, 16),
		Positions:     make(chan event.Position, 16),
		Account:       make(chan event.Account, 16),
		System:        make(chan event.System, 16),
		Contracts:     make(chan event.ContractDetails, 16),
		DisplayGroups: displayGroups,
		Verify:        verify,
	}
	return ch, displayGroups, verify
}

func TestDispatch_DisplayGroupList(t *testing.T) {
	ch, displayGroups, _ := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// displayGroupList: msgType=67, version, reqId, groups. The version
	// field is hidden by Python's reflection dispatch but present per
	// EDecoder.cs DisplayGroupListEvent.
	d.Dispatch(encodeMsg(protocol.InDisplayGroupList, 1, 501, "1|2|3"))

	select {
	case evt := <-displayGroups:
		if evt.ReqID != 501 || evt.Groups != "1|2|3" || evt.Updated || evt.ContractInfo != "" {
			t.Errorf("displayGroupList = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for displayGroupList")
	}
}

func TestDispatch_DisplayGroupUpdated(t *testing.T) {
	ch, displayGroups, _ := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// displayGroupUpdated: msgType=68, version, reqId, contractInfo. Same
	// hidden-version situation as displayGroupList.
	d.Dispatch(encodeMsg(protocol.InDisplayGroupUpdated, 1, 502, "8314@SMART"))

	select {
	case evt := <-displayGroups:
		if evt.ReqID != 502 || evt.ContractInfo != "8314@SMART" || !evt.Updated || evt.Groups != "" {
			t.Errorf("displayGroupUpdated = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for displayGroupUpdated")
	}
}

func TestDispatch_VerifyMessageAPI(t *testing.T) {
	ch, _, verify := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// verifyMessageAPI: msgType=65, version, apiData. Hidden-version
	// situation same as displayGroupList.
	d.Dispatch(encodeMsg(protocol.InVerifyMessageAPI, 1, "some-api-data"))

	select {
	case evt := <-verify:
		if evt.ApiData != "some-api-data" || evt.Auth || evt.Completed {
			t.Errorf("verifyMessageAPI = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyMessageAPI")
	}
}

func TestDispatch_VerifyCompleted(t *testing.T) {
	ch, _, verify := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// verifyCompleted: msgType=66, version, isSuccessful ("true"/other
	// string, compared case-insensitively per EDecoder.cs), errorText.
	d.Dispatch(encodeMsg(protocol.InVerifyCompleted, 1, "true", ""))

	select {
	case evt := <-verify:
		if !evt.Completed || !evt.Successful || evt.ErrorText != "" || evt.Auth {
			t.Errorf("verifyCompleted = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyCompleted")
	}

	// A non-"true" value must decode as unsuccessful.
	d.Dispatch(encodeMsg(protocol.InVerifyCompleted, 1, "false", "denied"))
	select {
	case evt := <-verify:
		if !evt.Completed || evt.Successful || evt.ErrorText != "denied" {
			t.Errorf("verifyCompleted (failure) = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyCompleted (failure)")
	}
}

func TestDispatch_VerifyAndAuthMessageAPI(t *testing.T) {
	ch, _, verify := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// verifyAndAuthMessageAPI: msgType=69, version, apiData, xyzChallenge.
	// Hidden-version situation same as displayGroupList.
	d.Dispatch(encodeMsg(protocol.InVerifyAndAuthMessageAPI, 1, "some-api-data", "xyz-challenge"))

	select {
	case evt := <-verify:
		if evt.ApiData != "some-api-data" || evt.Challenge != "xyz-challenge" || !evt.Auth || evt.Completed {
			t.Errorf("verifyAndAuthMessageAPI = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyAndAuthMessageAPI")
	}
}

func TestDispatch_VerifyAndAuthCompleted(t *testing.T) {
	ch, _, verify := testChannelsWithDisplayGroupAndVerify()
	d := NewMessageDispatcher(context.Background(), ch, 176, testLogger(), Callbacks{})

	// verifyAndAuthCompleted: msgType=70, version, isSuccessful, errorText.
	d.Dispatch(encodeMsg(protocol.InVerifyAndAuthCompleted, 1, "true", ""))

	select {
	case evt := <-verify:
		if !evt.Auth || !evt.Completed || !evt.Successful || evt.ErrorText != "" {
			t.Errorf("verifyAndAuthCompleted = %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for verifyAndAuthCompleted")
	}
}
