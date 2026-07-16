package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/twsconfig"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for reqConfig/
// updateConfig. Unlike every other message family, these have no
// client_utils.py create*Proto helper to call — the official client takes
// a caller-built protobuf message directly — so the capture script
// (scratchpad golden_capture_config_proto.py) constructs the
// ConfigRequest/UpdateConfigRequest proto messages by hand, mirroring what
// EncodeReqConfigProto/EncodeUpdateConfigProto build from Go-native
// params. Framed as struct.pack('!I', 4+len(body)) +
// struct.pack('!I', msgId+200) + body, same as every other tier.
func TestGoldenProto_Config(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name:   "reqConfig",
			golden: "00000006000001340801",
			got: func() ([]byte, error) {
				return EncodeReqConfigProto(1)
			},
		},
		{
			name:   "reqConfig_zero",
			golden: "00000006000001340800",
			got: func() ([]byte, error) {
				return EncodeReqConfigProto(0)
			},
		},
		{
			name:   "updateConfig_minimal",
			golden: "00000006000001350802",
			got: func() ([]byte, error) {
				return EncodeUpdateConfigProto(2, twsconfig.Settings{}, nil, false)
			},
		},
		{
			name:   "updateConfig_full",
			golden: "0000006000000135080312160a0532333a303012054461696c791a064c6f676f66661a0508d54f280022220a0408011001121a40c93aa202093132372e302e302e31a2020831302e302e302e352a0e0a0c080122084164617074697665320308d54f3801",
			got: func() ([]byte, error) {
				return EncodeUpdateConfigProto(3, twsconfig.Settings{
					LockAndExit: &twsconfig.LockAndExit{
						AutoLogoffTime:   "23:00",
						AutoLogoffPeriod: "Daily",
						AutoLogoffType:   "Logoff",
					},
					Messages: []twsconfig.Message{
						{ID: 10197, Enabled: false},
					},
					Api: &twsconfig.Api{
						Precautions: twsconfig.ApiPrecautions{
							BypassOrderPrecautions: true,
							BypassBondWarning:      true,
						},
						Settings: twsconfig.ApiSettings{
							SocketPort: 7497,
							TrustedIPs: []string{"127.0.0.1", "10.0.0.5"},
						},
					},
					Orders: &twsconfig.Orders{
						SmartRouting: twsconfig.SmartRouting{
							SeekPriceImprovement: true,
							DefaultAlgorithm:     "Adaptive",
						},
					},
				}, []twsconfig.Warning{{MessageID: 10197}}, true)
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
