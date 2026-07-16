package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
)

// Golden protobuf transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) for the ORDERS-family
// requests, mirroring the shapes used in the legacy placeOrder golden
// battery (messagesout_golden_test.go). Framed as struct.pack('!I',
// 4+len(body)) + struct.pack('!I', msgId+200) + body, exactly like the
// tier-201 executions goldens.
//
// Capture harness (scratchpad): golden_capture_orders_proto.py — calls
// client_utils.createPlaceOrderRequestProto / createCancelOrderRequestProto
// / createGlobalCancelRequestProto / createOpenOrdersRequestProto /
// createAllOpenOrdersRequestProto / createAutoOpenOrdersRequestProto /
// createCompletedOrdersRequestProto directly (pure serializers, no FakeConn
// needed) and serializes with the default (non-deterministic) marshaler,
// matching what sendMsgProtoBuf does on the wire.
func TestGoldenProto_Orders(t *testing.T) {
	cases := []struct {
		name   string
		golden string
		got    func() ([]byte, error)
	}{
		{
			name: "placeOrder_MKT",
			golden: "00000081000000cb0801121608001201581a0353544b4205534d41525452035553441a5f0800180020" +
				"002a03425559320131380042034d4b545a03444159f00100f80100d80200f00200a80400b00400c004ffff" +
				"ffffffffffffff01e1040000000000000000c00500c9050000000000000000d9050000000000000000900" +
				"600ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(1,
					contract.Contract{Symbol: "X", SecType: "STK", Exchange: "SMART", Currency: "USD"},
					order.Order{Action: "BUY", TotalQuantity: "1", OrderType: "MKT", Tif: "DAY", Transmit: false})
			},
		},
		{
			name: "placeOrder_LMT",
			golden: "0000009d000000cb0807122308fe9a1012044141504c1a0353544b4205534d4152544a064e415344415" +
				"152035553441a6e0800180020002a0453454c4c3203313030380042034c4d5449cdccccccccdc5e405a034" +
				"75443f00100f80100d80200f00200900401a80400b00400c004ffffffffffffffffff01e1040000000000" +
				"000000c00500c9050000000000000000d9050000000000000000900600ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(7,
					contract.Contract{ConID: 265598, Symbol: "AAPL", SecType: "STK",
						Exchange: "SMART", PrimaryExchange: "NASDAQ", Currency: "USD"},
					order.Order{Action: "SELL", TotalQuantity: "100", OrderType: "LMT",
						LmtPrice: 123.45, Tif: "GTC", Transmit: true})
			},
		},
		{
			name: "placeOrder_bag",
			golden: "00000100000000cb08661272080012044141504c1a034241474205534d4152545203555344a2012d086" +
				"f10011a034255592205534d415254280130023a034c4f4340ffffffffffffffffff0149000000000000f8" +
				"3fa2012608de0110021a0453454c4c2205534d415254280130023a034c4f4340ffffffffffffffffff011a" +
				"81010800180020002a0342555932023130380042034c4d544900000000000016405a03444159f00100f80" +
				"100d80200f002008204120a0d4e6f6e47756172616e74656564120131900401a80400b00400c004ffffff" +
				"ffffffffffff01e1040000000000000000c00500c9050000000000000000d9050000000000000000900" +
				"600ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(102,
					contract.Contract{Symbol: "AAPL", SecType: "BAG", Exchange: "SMART", Currency: "USD",
						ComboLegs: []contract.ComboLeg{
							{ConID: 111, Ratio: 1, Action: "BUY", Exchange: "SMART", OpenClose: 1, ShortSaleSlot: 2, DesignatedLocation: "LOC", ExemptCode: -1},
							{ConID: 222, Ratio: 2, Action: "SELL", Exchange: "SMART", OpenClose: 1, ShortSaleSlot: 2, DesignatedLocation: "LOC", ExemptCode: -1},
						}},
					order.Order{
						Action: "BUY", TotalQuantity: "10", OrderType: "LMT", LmtPrice: 5.5, Tif: "DAY", Transmit: true,
						OrderComboLegs:          []order.OrderComboLeg{{Price: 1.5}, {}},
						SmartComboRoutingParams: []order.TagValue{{Tag: "NonGuaranteed", Value: "1"}},
					})
			},
		},
		{
			name:   "placeOrder_conditions",
			golden: "00000117000000cb08671219080012044141504c1a0353544b4205534d41525452035553441af1010800180020002a034255593203313030380042034c4d54490000000000d062405a03444159b9010000000000906240f00100f80100d80200f00200900401a80400b00400c004ffffffffffffffffff01e1040000000000000000c00500c9050000000000000000d9050000000000000000ea0503535450f1050000000000f06240f9050000000000b062408906000000000000f83f9006019906000000000000d03fa2061c08011001180120fe9a102a05534d415254510000000000d062405802a20624080310001800621c32303235303632302031303a30303a30302055532f4561737465726ea80601b00601ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(103,
					contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
					order.Order{
						Action: "BUY", TotalQuantity: "100", OrderType: "LMT", LmtPrice: 150.5, Tif: "DAY", Transmit: true,
						Conditions: []order.OrderConditioner{
							order.PriceCondition{ConID: 265598, Exchange: "SMART", IsMore: true, Price: 150.5, TriggerMethod: 2, Conj: order.ConjunctionAnd},
							order.TimeCondition{Time: "20250620 10:00:00 US/Eastern", IsMore: false, Conj: order.ConjunctionOr},
						},
						ConditionsIgnoreRth: true, ConditionsCancelOrder: true,
						AdjustedOrderType: "STP", TriggerPrice: 151.5, AdjustedStopPrice: 149.5, TrailStopPrice: 148.5,
						LmtPriceOffset: 0.25, AdjustedTrailingAmount: 1.5, AdjustableTrailingUnit: 1,
					})
			},
		},
		{
			name: "placeOrder_algo",
			golden: "000000c0000000cb08651219080012044141504c1a0353544b4205534d41525452035553441a9a01080" +
				"0180020002a034255593203313030380042034d4b545a03444159f00100f80100d80200f00200ea030841" +
				"64617074697665f2031a0a1061646170746976655072696f726974791206557267656e74fa03036169649" +
				"00401a80400b00400c004ffffffffffffffffff01e1040000000000000000a80501c00500c90500000000" +
				"00000000d9050000000000000000900600ba06026d63ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(101,
					contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
					order.Order{
						Action: "BUY", TotalQuantity: "100", OrderType: "MKT", Tif: "DAY", Transmit: true,
						AlgoStrategy: "Adaptive", AlgoParams: []order.TagValue{{Tag: "adaptivePriority", Value: "Urgent"}},
						AlgoID: "aid", ModelCode: "mc", Solicited: true,
					})
			},
		},
		{
			name:   "placeOrder_volatility",
			golden: "000000e0000000cb08691231080012044141504c1a0353544b4205534d41525452035553448a011508e70711000000000000e03f1900000000002059401aa2010800180020002a03425559320331303038004203564f4c5a03444159f00100f80100a902666666666666d63fb00202b80201c00201ca02034c4d54d102000000000000f83fd8027be202014fe80201f00202fa0202444e900401a80400b00400c004ffffffffffffffffff01ca04025346d204024341da04024349e1040000000000000000c00500c9050000000000000000d9050000000000000000900600ca06002200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(105,
					contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD",
						DeltaNeutralContract: &contract.DeltaNeutralContract{ConID: 999, Delta: 0.5, Price: 100.5}},
					order.Order{
						Action: "BUY", TotalQuantity: "100", OrderType: "VOL", Tif: "DAY", Transmit: true,
						Volatility: 0.35, VolatilityType: 2, DeltaNeutralOrderType: "LMT", DeltaNeutralAuxPrice: 1.5,
						DeltaNeutralConID: 123, DeltaNeutralSettlingFirm: "SF", DeltaNeutralClearingAccount: "CA",
						DeltaNeutralClearingIntent: "CI", DeltaNeutralOpenClose: "O", DeltaNeutralShortSale: true,
						DeltaNeutralShortSaleSlot: 2, DeltaNeutralDesignatedLocation: "DN", ContinuousUpdate: true,
						ReferencePriceType: 1,
					})
			},
		},
		{
			name:   "placeOrder_hedge",
			golden: "0000009b000000cb08c801121c080012034555521a04434153484208494445414c50524f52035553441a720800180020002a034255593203313030380042034d4b545a03444159f00100f80100d80200f00200da030144e20303302e39900401a80400b00400c004ffffffffffffffffff01e1040000000000000000c00500c9050000000000000000d9050000000000000000900600ca06008009e8072200",
			got: func() ([]byte, error) {
				return EncodePlaceOrderProto(200,
					contract.Contract{Symbol: "EUR", SecType: "CASH", Exchange: "IDEALPRO", Currency: "USD"},
					order.Order{
						Action: "BUY", TotalQuantity: "100", OrderType: "MKT", Tif: "DAY", Transmit: true,
						HedgeType: "D", HedgeParam: "0.9", HedgeMaxSize: 1000,
					})
			},
		},
		{
			name:   "cancelOrder",
			golden: "00000008000000cc08011200",
			got: func() ([]byte, error) {
				return EncodeCancelOrderProto(1)
			},
		},
		{
			name:   "reqGlobalCancel",
			golden: "00000006000001020a00",
			got: func() ([]byte, error) {
				return EncodeReqGlobalCancelProto()
			},
		},
		{
			name:   "reqOpenOrders",
			golden: "00000004000000cd",
			got: func() ([]byte, error) {
				return EncodeReqOpenOrdersProto()
			},
		},
		{
			name:   "reqAllOpenOrders",
			golden: "00000004000000d8",
			got: func() ([]byte, error) {
				return EncodeReqAllOpenOrdersProto()
			},
		},
		{
			name:   "reqAutoOpenOrders_true",
			golden: "00000006000000d70801",
			got: func() ([]byte, error) {
				return EncodeReqAutoOpenOrdersProto(true)
			},
		},
		{
			name:   "reqAutoOpenOrders_false",
			golden: "00000004000000d7",
			got: func() ([]byte, error) {
				return EncodeReqAutoOpenOrdersProto(false)
			},
		},
		{
			name:   "reqCompletedOrders_true",
			golden: "000000060000012b0801",
			got: func() ([]byte, error) {
				return EncodeReqCompletedOrdersProto(true)
			},
		},
		{
			name:   "reqCompletedOrders_false",
			golden: "000000040000012b",
			got: func() ([]byte, error) {
				return EncodeReqCompletedOrdersProto(false)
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
