package protopb

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

// TestRoundTrip is a smoke test for the generated bindings: construct a
// message, marshal it, unmarshal it back, and verify field-level equality.
func TestRoundTrip(t *testing.T) {
	orig := &ExecutionRequest{
		ReqId: proto.Int32(1),
		ExecutionFilter: &ExecutionFilter{
			ClientId: proto.Int32(7),
			AcctCode: proto.String("DU12345"),
			Symbol:   proto.String("AAPL"),
		},
	}

	data, err := proto.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got ExecutionRequest
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !proto.Equal(orig, &got) {
		t.Errorf("round-trip mismatch:\n orig: %v\n got:  %v", orig, &got)
	}
	if got.GetReqId() != 1 {
		t.Errorf("ReqId = %d, want 1", got.GetReqId())
	}
	if got.GetExecutionFilter().GetAcctCode() != "DU12345" {
		t.Errorf("AcctCode = %q, want DU12345", got.GetExecutionFilter().GetAcctCode())
	}
}
