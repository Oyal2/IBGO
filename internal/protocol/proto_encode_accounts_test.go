package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the ACCOUNTS &
// POSITIONS-family requests (tier 207). Framed as
// struct.pack('!I', 4+len(body)) + struct.pack('!I', msgId+200) + body,
// exactly like the tier-201/203/204/205 goldens.
//
// Capture harness (scratchpad): golden_capture_accounts_proto.py — calls
// client_utils.createAccountDataRequestProto / createManagedAccountsRequestProto
// / createPositionsRequestProto / createCancelPositionsRequestProto /
// createAccountSummaryRequestProto / createCancelAccountSummaryRequestProto /
// createPositionsMultiRequestProto / createCancelPositionsMultiRequestProto /
// createAccountUpdatesMultiRequestProto /
// createCancelAccountUpdatesMultiRequestProto directly (pure serializers, no
// FakeConn needed) and serializes with the default (non-deterministic)
// marshaler, matching what sendMsgProtoBuf does on the wire.
func TestGoldenProto_Accounts(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqAccountUpdates_subscribe",
			golden: "0000000f000000ce0801120744553132333435",
			got: func() ([]byte, error) {
				return EncodeReqAccountUpdatesProto(true, "DU12345")
			},
		},
		{
			name:   "reqAccountUpdates_unsubscribe_empty",
			golden: "00000004000000ce",
			got: func() ([]byte, error) {
				return EncodeReqAccountUpdatesProto(false, "")
			},
		},
		{
			name:   "reqManagedAccts",
			golden: "00000004000000d9",
			got: func() ([]byte, error) {
				return EncodeReqManagedAcctsProto()
			},
		},
		{
			name:   "reqPositions",
			golden: "0000000400000105",
			got: func() ([]byte, error) {
				return EncodeReqPositionsProto()
			},
		},
		{
			name:   "cancelPositions",
			golden: "0000000400000108",
			got: func() ([]byte, error) {
				return EncodeCancelPositionsProto()
			},
		},
		{
			name:   "reqAccountSummary_full",
			golden: "000000360000010608011203416c6c1a294e65744c69717569646174696f6e2c427579696e67506f7765722c417661696c61626c6546756e6473",
			got: func() ([]byte, error) {
				return EncodeReqAccountSummaryProto(1, "All", "NetLiquidation,BuyingPower,AvailableFunds")
			},
		},
		{
			name:   "reqAccountSummary_empty",
			golden: "00000006000001060802",
			got: func() ([]byte, error) {
				return EncodeReqAccountSummaryProto(2, "", "")
			},
		},
		{
			name:   "cancelAccountSummary",
			golden: "00000006000001070801",
			got: func() ([]byte, error) {
				return EncodeCancelAccountSummaryProto(1)
			},
		},
		{
			name:   "reqPositionsMulti_full",
			golden: "000000170000011208051207445531323334351a064d6f64656c31",
			got: func() ([]byte, error) {
				return EncodeReqPositionsMultiProto(5, "DU12345", "Model1")
			},
		},
		{
			name:   "reqPositionsMulti_account_only",
			golden: "0000000f000001120806120744553132333435",
			got: func() ([]byte, error) {
				return EncodeReqPositionsMultiProto(6, "DU12345", "")
			},
		},
		{
			name:   "cancelPositionsMulti",
			golden: "00000006000001130805",
			got: func() ([]byte, error) {
				return EncodeCancelPositionsMultiProto(5)
			},
		},
		{
			name:   "reqAccountUpdatesMulti_full",
			golden: "000000190000011408091207445531323334351a064d6f64656c312001",
			got: func() ([]byte, error) {
				return EncodeReqAccountUpdatesMultiProto(9, "DU12345", "Model1", true)
			},
		},
		{
			name:   "reqAccountUpdatesMulti_no_ledger",
			golden: "0000000f00000114080a120744553132333435",
			got: func() ([]byte, error) {
				return EncodeReqAccountUpdatesMultiProto(10, "DU12345", "", false)
			},
		},
		{
			name:   "cancelAccountUpdatesMulti",
			golden: "00000006000001150809",
			got: func() ([]byte, error) {
				return EncodeCancelAccountUpdatesMultiProto(9)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, err := hex.DecodeString(tc.golden)
			if err != nil {
				t.Fatalf("bad golden hex: %v", err)
			}
			got, err := tc.got()
			if err != nil {
				t.Fatalf("encode error: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("proto wire bytes differ from official client:\n want %x\n  got %x", want, got)
			}
		})
	}
}
