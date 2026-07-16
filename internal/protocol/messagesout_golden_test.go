package protocol

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
	"github.com/Oyal2/IBGO/scanner"
)

// Golden wire transcripts captured from the official IB Python client
// (ibapi 10.45.1, D:\TWS API\source\pythonclient) with a stubbed socket at
// a negotiated serverVersion of 176. Each hex string is the complete framed
// message the official client writes, including the 4-byte length prefix.
// IBGO's encoders must be byte-identical.
//
// Capture harness: scratchpad golden_capture.py / golden_capture2.py —
// EClient with FakeConn, serverVersion_=176, connState=CONNECTED.

const goldenServerVersion = 176

func TestGolden_OfficialByteParity(t *testing.T) {
	cases := []struct {
		name   string
		golden string // hex of official framed message
		got    []byte
	}{
		{
			name: "placeOrder_MKT",
			golden: "0000014b330031003000580053544b0000000000534d41525400005553440000000000425559003100" +
				"4d4b540000004441590000000030000030003000300030003000300030003000003000000000000000003000002d31" +
				"00300000003000000030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000300000" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b333038" +
				"0000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 1,
				contract.Contract{Symbol: "X", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{Action: "BUY", TotalQuantity: "1", OrderType: "MKT", Tif: "DAY", Transmit: false}),
		},
		{
			name: "placeOrder_LMT",
			golden: "0000016233003700323635353938004141504c0053544b0000000000534d415254004e41534441510055534400000000" +
				"0053454c4c00313030004c4d54003132332e34350000475443000000003000003100300030003000300030003000300000" +
				"3000000000000000003000002d3100300000003000000030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000300000" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b333038" +
				"0000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 7,
				contract.Contract{ConID: 265598, Symbol: "AAPL", SecType: "STK",
					Exchange: "SMART", PrimaryExchange: "NASDAQ", Currency: "USD"},
				order.Order{Action: "SELL", TotalQuantity: "100", OrderType: "LMT",
					LmtPrice: 123.45, Tif: "GTC", Transmit: true}),
		},
		{
			name:   "placeOrder_bracket",
			golden: "000001ad33003130300030004141504c0053544b0000000000534d4152540000555344000000000042555900313030004c4d54003135302e350000444159006f63613100445531323300003000726566003100313030003100310031300032003100310000300032303235303230312030393a33303a30302055532f4561737465726e0032303235303330312031363a30303a30302055532f4561737465726e00677270004e65744c69710035300000003000002d31003100000031003500302e350030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 100,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{
					Action: "BUY", TotalQuantity: "100", OrderType: "LMT", LmtPrice: 150.5, Tif: "DAY", Transmit: true,
					ParentID: 100, OCAGroup: "oca1", OCAType: 1, Account: "DU123", OrderRef: "ref",
					OutsideRTH: true, Hidden: true, DisplaySize: 10, TriggerMethod: 2,
					BlockOrder: true, SweepToFill: true, AllOrNone: true, MinQty: 5, PercentOffset: 0.5,
					GoodAfterTime: "20250201 09:30:00 US/Eastern", GoodTillDate: "20250301 16:00:00 US/Eastern",
					FAGroup: "grp", FAMethod: "NetLiq", FAPercentage: "50",
				}),
		},
		{
			name:   "placeOrder_algo",
			golden: "0000017933003130310030004141504c0053544b0000000000534d4152540000555344000000000042555900313030004d4b5400000044415900000000300000310030003000300030003000300030000030000000000000006d63003000002d310030000000300000003000300000300000000000003000000000003000000000000000000000003000000030003000416461707469766500310061646170746976655072696f7269747900557267656e740061696400300000310030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 101,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{
					Action: "BUY", TotalQuantity: "100", OrderType: "MKT", Tif: "DAY", Transmit: true,
					AlgoStrategy: "Adaptive", AlgoParams: []order.TagValue{{Tag: "adaptivePriority", Value: "Urgent"}},
					AlgoID: "aid", ModelCode: "mc", Solicited: true,
				}),
		},
		{
			name:   "placeOrder_bag",
			golden: "000001a633003130320030004141504c004241470000000000534d41525400005553440000000000425559003130004c4d5400352e3500004441590000000030000031003000300030003000300030003000320031313100310042555900534d41525400310032004c4f43002d310032323200320053454c4c00534d41525400310032004c4f43002d31003200312e35000031004e6f6e47756172616e74656564003100003000000000000000003000002d3100300000003000000030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 102,
				contract.Contract{Symbol: "AAPL", SecType: "BAG", Exchange: "SMART", Currency: "USD",
					ComboLegs: []contract.ComboLeg{
						{ConID: 111, Ratio: 1, Action: "BUY", Exchange: "SMART", OpenClose: 1, ShortSaleSlot: 2, DesignatedLocation: "LOC", ExemptCode: -1},
						{ConID: 222, Ratio: 2, Action: "SELL", Exchange: "SMART", OpenClose: 1, ShortSaleSlot: 2, DesignatedLocation: "LOC", ExemptCode: -1},
					}},
				order.Order{
					Action: "BUY", TotalQuantity: "10", OrderType: "LMT", LmtPrice: 5.5, Tif: "DAY", Transmit: true,
					OrderComboLegs:          []order.OrderComboLeg{{Price: 1.5}, {}},
					SmartComboRoutingParams: []order.TagValue{{Tag: "NonGuaranteed", Value: "1"}},
				}),
		},
		{
			name:   "placeOrder_conditions",
			golden: "0000015633003130330030004141504c0053544b0000000000534d4152540000555344000000000042555900313030004c4d54003135302e3500004441590000000030000031003000300030003000300030003000003000000000000000003000002d310030000000300000003000300000300000000000003000000000003000003134382e350000000000000000003000000030003000000030000030003000300032003100610031003135302e350032363535393800534d41525400320033006f00300032303235303632302031303a30303a30302055532f4561737465726e0031003100535450003135312e3500302e3235003134392e3500312e37393736393331333438363233313537652b33303800312e35003100000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 103,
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
				}),
		},
		{
			name:   "placeOrder_scale",
			golden: "000001ad33003130340030004141504c0053544b0000000000534d4152540000555344000000000042555900313030004c4d54003135302e3500004441590000000030000031003000300030003000300030003000003000000000000000003000002d3100300000003000000030003000003000000000000030000000000030000000003130003500302e323500302e3100363000302e303500310032003100310074626c0032303235303230312030393a33303a30302055532f4561737465726e0032303235303230312031363a30303a30302055532f4561737465726e000030000000300030000000300000300030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 104,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{
					Action: "BUY", TotalQuantity: "100", OrderType: "LMT", LmtPrice: 150.5, Tif: "DAY", Transmit: true,
					ScaleInitLevelSize: 10, ScaleSubsLevelSize: 5, ScalePriceIncrement: 0.25, ScalePriceAdjustValue: 0.1,
					ScalePriceAdjustInterval: 60, ScaleProfitOffset: 0.05, ScaleAutoReset: true, ScaleInitPosition: 2,
					ScaleInitFillQty: 1, ScaleRandomPercent: true, ScaleTable: "tbl",
					ActiveStartTime: "20250201 09:30:00 US/Eastern", ActiveStopTime: "20250201 16:00:00 US/Eastern",
				}),
		},
		{
			name:   "placeOrder_volatility",
			golden: "0000018233003130350030004141504c0053544b0000000000534d415254000055534400000000004255590031303000564f4c0000004441590000000030000031003000300030003000300030003000003000000000000000003000002d310030000000300000003000300000300000000000003000302e33350032004c4d5400312e3500313233005346004341004349004f0031003200444e0031003100000000000000000000300000003000310039393900302e35003130302e35000000300000300030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 105,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD",
					DeltaNeutralContract: &contract.DeltaNeutralContract{ConID: 999, Delta: 0.5, Price: 100.5}},
				order.Order{
					Action: "BUY", TotalQuantity: "100", OrderType: "VOL", Tif: "DAY", Transmit: true,
					Volatility: 0.35, VolatilityType: 2, DeltaNeutralOrderType: "LMT", DeltaNeutralAuxPrice: 1.5,
					DeltaNeutralConID: 123, DeltaNeutralSettlingFirm: "SF", DeltaNeutralClearingAccount: "CA",
					DeltaNeutralClearingIntent: "CI", DeltaNeutralOpenClose: "O", DeltaNeutralShortSale: true,
					DeltaNeutralShortSaleSlot: 2, DeltaNeutralDesignatedLocation: "DN", ContinuousUpdate: true,
					ReferencePriceType: 1,
				}),
		},
		{
			name:   "placeOrder_trailing",
			golden: "0000014d33003130360030004141504c0053544b0000000000534d4152540000555344000000000053454c4c0031303000545241494c000000444159000000003000003100300030003000300030003000300000302e3235000000000000000032004c4f4300310030004900534600300000003000300000300000000000003000000000003000003134352e3500322e35000000000000004400302e39003100434100434900310030000000310000300030003000300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000313030302e3500000000003100310031003100363000310030000000",
			got: EncodePlaceOrder(goldenServerVersion, 106,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{
					Action: "SELL", TotalQuantity: "100", OrderType: "TRAIL", Tif: "DAY", Transmit: true,
					TrailStopPrice: 145.5, TrailingPercent: 2.5, WhatIf: true, HedgeType: "D", HedgeParam: "0.9",
					OptOutSmartRouting: true, ClearingAccount: "CA", ClearingIntent: "CI", NotHeld: true, SettlingFirm: "SF",
					Rule80A: "I", ShortSaleSlot: 2, DesignatedLocation: "LOC", ExemptCode: 1, DiscretionaryAmt: 0.25,
					CashQty: 1000.5, DontUseAutoPriceForHedge: true, IsOmsContainer: true, DiscretionaryUpToLimitPrice: true,
					UsePriceMgmtAlgo: true, Duration: 60, PostToAts: 1,
				}),
		},
		{
			name:   "placeOrder_pegbench",
			golden: "0000017133003130370030004141504c0053544b0000000000534d4152540000555344000000000042555900313030005045472042454e43480000004441590000000030000031003000300030003000300030003000003000000000000000003000002d3100300000003000000030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000323635353938003100302e3500302e32350049534c414e4400300000312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b3330380000000000300030003000003231343734383336343700323134373438333634370030000000",
			got: EncodePlaceOrder(goldenServerVersion, 107,
				contract.Contract{Symbol: "AAPL", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{
					Action: "BUY", TotalQuantity: "100", OrderType: "PEG BENCH", Tif: "DAY", Transmit: true,
					ReferenceContractID: 265598, IsPeggedChangeAmountDecrease: true, PeggedChangeAmount: 0.5,
					ReferenceChangeAmount: 0.25, ReferenceExchangeID: "ISLAND",
				}),
		},
		{
			name:   "reqMktData",
			golden: "00000028310031310031003000580053544b0000000000534d41525400005553440000003000003000300000",
			got: EncodeReqMarketData(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				"", false, false),
		},
		{
			name:   "reqHistoricalData",
			golden: "0000003a32300031003000580053544b0000000000534d41525400005553440000003000003120686f757200312044003100545241444553003100300000",
			got: EncodeReqHistoricalData(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				false, "", "1 hour", "1 D", true, "TRADES", 1, false),
		},
		{
			name:   "reqContractDetails",
			golden: "000000243900380031003000580053544b0000000000534d41525400005553440000003000000000",
			got: EncodeReqContractDetails(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				false),
		},
		{
			name:   "reqRealTimeBars",
			golden: "0000002e3530003300343030003000580053544b0000000000534d4152540000555344000000350054524144455300310000",
			got: EncodeReqRealTimeBars(400, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				5, "TRADES", true),
		},
		{
			name:   "reqFundamentalData",
			golden: "0000002d353200320031003000580053544b00534d415254000055534400005265706f7274536e617073686f7400300000",
			got:    EncodeReqFundamentalData(1, 0, "X", "STK", "SMART", "", "USD", "", "ReportSnapshot"),
		},
		{
			name:   "reqExecutions",
			golden: "0000000e3700330031003000000000000000",
			got:    EncodeReqExecutions(goldenServerVersion, 1, 0, "", "", "", "", "", "", 0, nil),
		},
		{
			name:   "reqAccountSummary",
			golden: "0000001a36320031003100416c6c004e65744c69717569646174696f6e00",
			got:    EncodeReqAccountSummary(1, "All", "NetLiquidation"),
		},
		{
			name:   "cancelAccountSummary",
			golden: "0000000736330031003100",
			got:    EncodeCancelAccountSummary(1),
		},
		{
			name:   "reqMarketDataType",
			golden: "0000000735390031003100",
			got:    EncodeReqMarketDataType(1),
		},
		{
			name:   "cancelOrder",
			golden: "0000000734003100310000",
			got:    EncodeCancelOrder(goldenServerVersion, 1),
		},
		{
			name:   "reqPositions",
			golden: "000000053631003100",
			got:    EncodeReqPositions(),
		},
		{
			name:   "cancelPositions",
			golden: "000000053634003100",
			got:    EncodeCancelPositions(),
		},
		{
			name:   "reqAccountUpdates",
			golden: "0000000c360032003100445531323300",
			got:    EncodeReqAccountUpdates(true, "DU123"),
		},
		{
			name:   "reqOpenOrders",
			golden: "0000000435003100",
			got:    EncodeReqOpenOrders(),
		},
		{
			name:   "reqAllOpenOrders",
			golden: "000000053136003100",
			got:    EncodeReqAllOpenOrders(),
		},
		{
			name:   "reqIds",
			golden: "00000006380031003100",
			got:    EncodeReqIDs(),
		},
		{
			name:   "reqCurrentTime",
			golden: "000000053439003100",
			got:    EncodeReqCurrentTime(),
		},
		{
			name:   "reqMatchingSymbols",
			golden: "0000000c383100353030004141504c00",
			got:    EncodeReqMatchingSymbols(500, "AAPL"),
		},
		{
			name:   "cancelMktData",
			golden: "00000006320032003100",
			got:    EncodeCancelMarketData(1),
		},
		{
			name:   "cancelHistoricalData",
			golden: "0000000732350031003100",
			got:    EncodeCancelHistoricalData(1),
		},
		{
			name:   "cancelRealTimeBars",
			golden: "00000009353100310034303000",
			got:    EncodeCancelRealTimeBars(400),
		},
		{
			name:   "cancelFundamentalData",
			golden: "0000000735330031003100",
			got:    EncodeCancelFundamentalData(1),
		},
		{
			name:   "reqCompletedOrders",
			golden: "000000053939003000",
			got:    EncodeReqCompletedOrders(false),
		},
		{
			name:   "reqPnL",
			golden: "0000000d39320031370044553132330000",
			got:    EncodeReqPnL(17, "DU123", ""),
		},
		{
			name:   "reqPnLSingle",
			golden: "000000143934003138004455313233000032363535393800",
			got:    EncodeReqPnLSingle(18, "DU123", "", 265598),
		},
		{
			name:   "cancelPnL",
			golden: "00000006393300313700",
			got:    EncodeCancelPnL(17),
		},
		{
			name:   "cancelPnLSingle",
			golden: "00000006393500313800",
			got:    EncodeCancelPnLSingle(18),
		},
		{
			name:   "reqMktDepth_direct",
			golden: "0000002c313000350033310030004553004655540032303236303300000000434d450000555344000000313000300000",
			got: EncodeReqMktDepth(176, 31, 0, "ES", "FUT", "202603", 0, "", "", "CME", "", "USD", "", "",
				10, false),
		},
		{
			name:   "reqMktDepth_smart",
			golden: "00000029313000350033320030004141504c0053544b0000000000534d41525400005553440000003500310000",
			got: EncodeReqMktDepth(176, 32, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				5, true),
		},
		{
			name:   "cancelMktDepth",
			golden: "0000000a31310031003331003000",
			got:    EncodeCancelMktDepth(176, 31, false),
		},
		{
			name:   "cancelMktDepth_smart",
			golden: "0000000a31310031003332003100",
			got:    EncodeCancelMktDepth(176, 32, true),
		},
		{
			name:   "reqMktDepthExchanges",
			golden: "00000003383200",
			got:    EncodeReqMktDepthExchanges(),
		},
		{
			name:   "reqTickByTick_last",
			golden: "0000002b39370034310030004141504c0053544b0000000000534d41525400005553440000004c6173740030003000",
			got: EncodeReqTickByTickData(176, 41, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				"Last", 0, false),
		},
		{
			name:   "reqTickByTick_bidask",
			golden: "0000002e39370034320030004141504c0053544b0000000000534d415254000055534400000042696441736b003130003100",
			got: EncodeReqTickByTickData(176, 42, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "",
				"BidAsk", 10, true),
		},
		{
			name:   "cancelTickByTick",
			golden: "00000006393800343100",
			got:    EncodeCancelTickByTickData(41),
		},
		{
			name:   "reqHistoricalTicks",
			golden: "0000005239360034330030004141504c0053544b0000000000534d4152540000555344000000300032303235303130322030393a33303a30302055532f4561737465726e000031303000545241444553003100310000",
			got: EncodeReqHistoricalTicks(43, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "", false,
				"20250102 09:30:00 US/Eastern", "", 100, "TRADES", true, true),
		},
		{
			name:   "calcImpliedVolatility",
			golden: "0000003f353400330035310030004141504c004f5054003230323530363230003139302e3500430000534d415254000055534400000031322e35003138392e32350000",
			got: EncodeReqCalcImpliedVolatility(51, 0, "AAPL", "OPT", "20250620", 190.5, "C", "", "SMART", "",
				"USD", "", "", 12.5, 189.25),
		},
		{
			name:   "calcOptionPrice",
			golden: "0000003f353500330035320030004141504c004f5054003230323530363230003139302e3500430000534d4152540000555344000000302e3235003138392e32350000",
			got: EncodeReqCalcOptionPrice(52, 0, "AAPL", "OPT", "20250620", 190.5, "C", "", "SMART", "",
				"USD", "", "", 0.25, 189.25),
		},
		{
			name:   "cancelCalcImpliedVolatility",
			golden: "000000083536003100353100",
			got:    EncodeCancelCalcImpliedVolatility(51),
		},
		{
			name:   "cancelCalcOptionPrice",
			golden: "000000083537003100353200",
			got:    EncodeCancelCalcOptionPrice(52),
		},
		{
			name:   "reqSecDefOptParams",
			golden: "000000173738003533004141504c000053544b0032363535393800",
			got:    EncodeReqSecDefOptParams(53, "AAPL", "", "STK", 265598),
		},
		{
			name:   "reqHeadTimestamp",
			golden: "0000002f38370035340030004141504c0053544b0000000000534d415254000055534400000030003100545241444553003100",
			got: EncodeReqHeadTimestamp(54, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "", false,
				true, "TRADES", 1),
		},
		{
			name:   "cancelHeadTimestamp",
			golden: "00000006393000353400",
			got:    EncodeCancelHeadTimestamp(54),
		},
		{
			name:   "reqHistogramData",
			golden: "0000002d38380035350030004141504c0053544b0000000000534d41525400005553440000003000310033206461797300",
			got: EncodeReqHistogramData(55, 0, "AAPL", "STK", "", 0, "", "", "SMART", "", "USD", "", "", false,
				true, "3 days"),
		},
		{
			name:   "cancelHistogramData",
			golden: "00000006383900353500",
			got:    EncodeCancelHistogramData(55),
		},
		{
			name: "reqScannerSub_filtered",
			golden: "0000004532320036310032350053544b0053544b2e55532e4d414a4f5200544f505f504552435f4741494e" +
				"00352e350000313030303030000000000000000000000030000000000000",
			got: EncodeReqScannerSubscription(goldenServerVersion, 61, scanner.Subscription{
				Instrument: "STK", LocationCode: "STK.US.MAJOR", ScanCode: "TOP_PERC_GAIN",
				NumberOfRows: 25, AbovePrice: 5.5, AboveVolume: 100000}),
		},
		{
			name:   "reqScannerSub_defaults",
			golden: "000000343232003632002d310053544b0053544b2e5553004d4f53545f414354495645000000000000000000000000000030000000000000",
			got: EncodeReqScannerSubscription(goldenServerVersion, 62, scanner.Subscription{
				Instrument: "STK", LocationCode: "STK.US", ScanCode: "MOST_ACTIVE"}),
		},
		{
			name:   "cancelScannerSub",
			golden: "000000083233003100363100",
			got:    EncodeCancelScannerSubscription(61),
		},
		{
			name:   "reqScannerParams",
			golden: "000000053234003100",
			got:    EncodeReqScannerParameters(),
		},
		{
			name:   "reqPositionsMulti",
			golden: "000000143734003100323031004455313233005445434800",
			got:    EncodeReqPositionsMulti(201, "DU123", "TECH"),
		},
		{
			name:   "cancelPositionsMulti",
			golden: "00000009373500310032303200",
			got:    EncodeCancelPositionsMulti(202),
		},
		{
			name:   "reqAccountUpdatesMulti",
			golden: "0000001637360031003230330044553132330054454348003100",
			got:    EncodeReqAccountUpdatesMulti(203, "DU123", "TECH", true),
		},
		{
			name:   "cancelAccountUpdatesMulti",
			golden: "00000009373700310032303400",
			got:    EncodeCancelAccountUpdatesMulti(204),
		},
		{
			name:   "reqAutoOpenOrders",
			golden: "0000000731350031003100",
			got:    EncodeReqAutoOpenOrders(true),
		},
		{
			name:   "reqGlobalCancel",
			golden: "000000053538003100",
			got:    EncodeReqGlobalCancel(goldenServerVersion),
		},
		{
			name:   "exerciseOptions",
			golden: "0000003e32310032003230350030004141504c004f5054003230323530363230003139302e3500430000534d41525400555344000000310032004455313233003000",
			got: EncodeExerciseOptions(goldenServerVersion, 205,
				0, "AAPL", "OPT", "20250620", 190.5, "C", "", "SMART", "USD", "", "",
				1, 2, "DU123", 0),
		},
		{
			name:   "setServerLogLevel",
			golden: "0000000731340031003500",
			got:    EncodeSetServerLogLevel(5),
		},
		{
			name:   "reqUserInfo",
			golden: "000000083130340032303600",
			got:    EncodeReqUserInfo(206),
		},
		{
			name:   "reqNewsBulletins",
			golden: "0000000731320031003100",
			got:    EncodeReqNewsBulletins(true),
		},
		{
			name:   "cancelNewsBulletins",
			golden: "000000053133003100",
			got:    EncodeCancelNewsBulletins(),
		},
		{
			name:   "reqNewsProviders",
			golden: "00000003383500",
			got:    EncodeReqNewsProviders(),
		},
		{
			name:   "reqNewsArticle",
			golden: "0000001c38340033303100425246470042524647243061626331323334350000",
			got:    EncodeReqNewsArticle(goldenServerVersion, 301, "BRFG", "BRFG$0abc12345"),
		},
		{
			name: "reqHistoricalNews",
			golden: "000000483836003330320032363535393800425246472b444a4e4c00323032342d30312d30312030303a30303a30302e3000" +
				"323032342d30312d30322030303a30303a30302e300032350000",
			got: EncodeReqHistoricalNews(goldenServerVersion, 302, 265598, "BRFG+DJNL",
				"2024-01-01 00:00:00.0", "2024-01-02 00:00:00.0", 25),
		},
		{
			name:   "reqWshMetaData",
			golden: "000000083130300033303300",
			got:    EncodeReqWshMetaData(303),
		},
		{
			name:   "cancelWshMetaData",
			golden: "000000083130310033303300",
			got:    EncodeCancelWshMetaData(303),
		},
		{
			name: "reqWshEventData",
			golden: "000000413130320033303400323635353938007b2277617463686c697374223a5b2238333134225d7d00" +
				"3100300031003230323430313031003230323430323031003432" + "00",
			got: EncodeReqWshEventData(goldenServerVersion, 304, 265598,
				`{"watchlist":["8314"]}`, true, false, true,
				"20240101", "20240201", 42),
		},
		{
			name:   "reqWshEventData_defaults",
			golden: "00000021313032003330350038333134000030003000300000003231343734383336343700",
			got: EncodeReqWshEventData(goldenServerVersion, 305, 8314,
				"", false, false, false, "", "", 0),
		},
		{
			name:   "cancelWshEventData",
			golden: "000000083130330033303400",
			got:    EncodeCancelWshEventData(304),
		},
		{
			name:   "requestFA",
			golden: "0000000731380031003100",
			got:    EncodeReqFA(1),
		},
		{
			name:   "replaceFA",
			golden: "00000010313900310031003c782f3e0034303100",
			got:    EncodeReplaceFA(goldenServerVersion, 401, 1, "<x/>"),
		},
		{
			name:   "reqSoftDollarTiers",
			golden: "0000000737390034303200",
			got:    EncodeReqSoftDollarTiers(402),
		},
		{
			name:   "reqFamilyCodes",
			golden: "00000003383000",
			got:    EncodeReqFamilyCodes(),
		},
		{
			name:   "reqSmartComponents",
			golden: "0000000a38330034303300613600",
			got:    EncodeReqSmartComponents(403, "a6"),
		},
		{
			name:   "reqMarketRule",
			golden: "00000006393100323600",
			got:    EncodeReqMarketRule(26),
		},
		{
			name:   "queryDisplayGroups",
			golden: "00000009363700310035303100",
			got:    EncodeQueryDisplayGroups(501),
		},
		{
			name:   "subscribeToGroupEvents",
			golden: "0000000b3638003100353032003300",
			got:    EncodeSubscribeToGroupEvents(502, 3),
		},
		{
			name:   "updateDisplayGroup",
			golden: "000000143639003100353032003833313440534d41525400",
			got:    EncodeUpdateDisplayGroup(502, "8314@SMART"),
		},
		{
			name:   "unsubscribeFromGroupEvents",
			golden: "00000009373000310035303300",
			got:    EncodeUnsubscribeFromGroupEvents(503),
		},
		{
			name:   "verifyRequest",
			golden: "0000000e36350031006962676f00312e3000",
			got:    EncodeVerifyRequest("ibgo", "1.0"),
		},
		{
			name:   "verifyMessage",
			golden: "000000133636003100736f6d652d6170692d6461746100",
			got:    EncodeVerifyMessage("some-api-data"),
		},
		{
			name:   "verifyAndAuthRequest",
			golden: "0000001d37320031006962676f00312e30006f70617175652d6973762d6b657900",
			got:    EncodeVerifyAndAuthRequest("ibgo", "1.0", "opaque-isv-key"),
		},
		{
			name:   "verifyAndAuthMessage",
			golden: "000000203733003100736f6d652d6170692d646174610078797a2d726573706f6e736500",
			got:    EncodeVerifyAndAuthMessage("some-api-data", "xyz-response"),
		},

		// --- Phase 4a: captured at a negotiated serverVersion of 200 ---
		// (ibapi 10.45.1 FakeConn harness, c.serverVersion_ = 200,
		// connState = CONNECTED). These exercise the [177,200] gates:
		// cancelOrder/reqGlobalCancel drop the VERSION field and gain
		// extOperator/manualOrderIndicator (CME_TAGGING_FIELDS=192);
		// reqExecutions gains lastNDays/specificDates
		// (PARAMETRIZED_DAYS_OF_EXECUTIONS=200); placeOrder exercises the
		// full v200 tail (customerAccount/professionalCustomer/
		// includeOvernight/manualOrderIndicator/imbalanceOnly) and confirms
		// the RFQ_FIELDS..UNDO_RFQ_FIELDS window ([187,190)) is NOT sent at
		// 200 (200 >= UNDO_RFQ_FIELDS).
		{
			name:   "cancelOrder_200",
			golden: "000000113400310000003231343734383336343700",
			got:    EncodeCancelOrder(200, 1),
		},
		{
			name:   "reqGlobalCancel_200",
			golden: "0000000f353800003231343734383336343700",
			got:    EncodeReqGlobalCancel(200),
		},
		{
			name:   "reqExecutions_200_unset",
			golden: "0000001b370033003100300000000000000032313437343833363437003000",
			got:    EncodeReqExecutions(200, 1, 0, "", "", "", "", "", "", 0, nil),
		},
		{
			name:   "reqExecutions_200_dates",
			golden: "00000024370033003100300000000000000035003200323032353031303100323032353031303200",
			got:    EncodeReqExecutions(200, 1, 0, "", "", "", "", "", "", 5, []int{20250101, 20250102}),
		},
		{
			name: "exerciseOptions_200",
			golden: "000000623231003200323035003132333435004141504c004f5054003230323530333231003135302e3500430031303000534d41525400555344004141" +
				"504c2020323530333231433030313530353030004141504c0031003100445531323300300000003000",
			got: EncodeExerciseOptions(200, 205,
				12345, "AAPL", "OPT", "20250321", 150.5, "C", "100", "SMART", "USD",
				"AAPL  250321C00150500", "AAPL",
				1, 1, "DU123", 0),
		},
		{
			name:   "reqCurrentTimeInMillis_200",
			golden: "0000000431303500",
			got:    EncodeReqCurrentTimeInMillis(),
		},
		{
			name: "placeOrder_MKT_200",
			golden: "0000015c330031003000580053544b0000000000534d415254000055534400000000004255590031004d4b5400000044415900000000300000300030003000300030003000300030000030000000000000003000002d3100300000003000000030003000003000000000000030000000000030000000000000000000000030000000300030000000300000300030003000300000" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b33303800312e37393736393331333438363233313537652b33303800" +
				"312e37393736393331333438363233313537652b333038003000000000312e37393736393331333438363233313537652b333038" +
				"0000000000300030003000003231343734383336343700323134373438333634370030000000003000300032313437343833363437003000",
			got: EncodePlaceOrder(200, 1,
				contract.Contract{Symbol: "X", SecType: "STK", Exchange: "SMART", Currency: "USD"},
				order.Order{Action: "BUY", TotalQuantity: "1", OrderType: "MKT", Tif: "DAY", Transmit: false}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, err := hex.DecodeString(tc.golden)
			if err != nil {
				t.Fatalf("bad golden hex: %v", err)
			}
			if bytes.Equal(tc.got, want) {
				return
			}
			t.Errorf("wire bytes differ from official client:\n%s",
				fieldDiff(want, tc.got))
		})
	}
}

// fieldDiff renders two framed messages side by side, split into
// NUL-delimited fields, so a mismatch pinpoints the exact wire field.
func fieldDiff(want, got []byte) string {
	wantFields := splitFrame(want)
	gotFields := splitFrame(got)

	var b strings.Builder
	n := len(wantFields)
	if len(gotFields) > n {
		n = len(gotFields)
	}
	b.WriteString("  idx | official          | ibgo\n")
	for i := 0; i < n; i++ {
		w, g := "<missing>", "<missing>"
		if i < len(wantFields) {
			w = wantFields[i]
		}
		if i < len(gotFields) {
			g = gotFields[i]
		}
		marker := "  "
		if w != g {
			marker = "->"
		}
		b.WriteString(marker)
		b.WriteString("[")
		b.WriteString(strings.Repeat(" ", 3-len(itoa(i)))) //nolint:staticcheck // simple pad
		b.WriteString(itoa(i))
		b.WriteString("] ")
		b.WriteString(quote(w))
		b.WriteString(" | ")
		b.WriteString(quote(g))
		b.WriteString("\n")
	}
	return b.String()
}

func splitFrame(msg []byte) []string {
	if len(msg) < 4 {
		return []string{string(msg)}
	}
	payload := msg[4:]
	payload = bytes.TrimSuffix(payload, []byte{NUL})
	parts := bytes.Split(payload, []byte{NUL})
	fields := make([]string, len(parts))
	for i, p := range parts {
		fields[i] = string(p)
	}
	return fields
}

func quote(s string) string {
	return "\"" + s + "\""
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}
