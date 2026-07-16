package protocol

import (
	"encoding/hex"
	"testing"

	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/order"
)

// openOrderGoldenHex is a synthetic openOrder wire payload (msgId 5 +
// NUL-delimited fields, serverVersion 176) that was fed to the OFFICIAL
// ibapi 10.45.1 Python decoder (Decoder.processOpenOrder); the assertions
// below mirror the values the official decoder produced. Capture harness:
// scratchpad golden_openorder.py.
const openOrderGoldenHex = "35003500323635353938004141504c0053544b000030000031303000534d41525400555344004141504c004e4d530042555900313030004c4d54003132332e3435000047544300677270004455313233004f003000726566310037003939390031003000302e35000000000000006d6300000000003000002d3100300000000000003130003000300031000033003000300000320030000030000000300030000000000000300030003000000000003000000030003000416461707469766500310061646170746976655072696f72697479004e6f726d616c00300030005375626d697474656400310032003300340035003600370038003900000000555344007761726e003000310031003100610031003135302e350032363535393800534d41525400320031003000003000300030003000300030003000746965724e0074696572560074696572440035303030003100300030003100000030000000000000"

func TestDecodeOpenOrder_MatchesOfficialDecoder(t *testing.T) {
	payload, err := hex.DecodeString(openOrderGoldenHex)
	if err != nil {
		t.Fatalf("bad golden hex: %v", err)
	}

	dec := NewDecoder(payload)
	if msgType := dec.Int(); msgType != InOpenOrder {
		t.Fatalf("msgType = %d, want %d", msgType, InOpenOrder)
	}

	con, ord, st := DecodeOpenOrder(dec, 176)

	// Everything must be consumed except the trailing empty field
	// produced by the final NUL split — field-count parity with the
	// official decoder.
	if r := dec.Remaining(); r > 1 || (r == 1 && dec.Peek() != "") {
		t.Fatalf("decoder left %d unread fields (next=%q); official consumed all", r, dec.Peek())
	}

	// --- Contract (ground truth from official decoder output) ---
	assertEq(t, "contract.ConID", con.ConID, 265598)
	assertEq(t, "contract.Symbol", con.Symbol, "AAPL")
	assertEq(t, "contract.SecType", con.SecType, "STK")
	assertEq(t, "contract.Strike", con.Strike, 0.0)
	assertEq(t, "contract.Multiplier", con.Multiplier, "100")
	assertEq(t, "contract.Exchange", con.Exchange, "SMART")
	assertEq(t, "contract.Currency", con.Currency, "USD")
	assertEq(t, "contract.LocalSymbol", con.LocalSymbol, "AAPL")
	assertEq(t, "contract.TradingClass", con.TradingClass, "NMS")
	assertEq(t, "contract.ComboLegsDescrip", con.ComboLegsDescrip, "")
	if con.DeltaNeutralContract != nil {
		t.Error("DeltaNeutralContract should be nil")
	}
	if len(con.ComboLegs) != 0 {
		t.Errorf("ComboLegs = %d, want 0", len(con.ComboLegs))
	}

	// --- Order ---
	assertEq(t, "order.OrderID", ord.OrderID, 5)
	assertEq(t, "order.ClientID", ord.ClientID, 7)
	assertEq(t, "order.PermID", ord.PermID, 999)
	assertEq(t, "order.Action", ord.Action, "BUY")
	assertEq(t, "order.TotalQuantity", ord.TotalQuantity, decimal.Decimal("100"))
	assertEq(t, "order.OrderType", ord.OrderType, "LMT")
	assertEq(t, "order.LmtPrice", ord.LmtPrice, 123.45)
	assertEq(t, "order.AuxPrice", ord.AuxPrice, order.UnsetFloat)
	assertEq(t, "order.Tif", ord.Tif, "GTC")
	assertEq(t, "order.OCAGroup", ord.OCAGroup, "grp")
	assertEq(t, "order.OCAType", ord.OCAType, 3)
	assertEq(t, "order.Account", ord.Account, "DU123")
	assertEq(t, "order.OpenClose", ord.OpenClose, "O")
	assertEq(t, "order.Origin", ord.Origin, 0)
	assertEq(t, "order.OrderRef", ord.OrderRef, "ref1")
	assertEq(t, "order.OutsideRTH", ord.OutsideRTH, true)
	assertEq(t, "order.Hidden", ord.Hidden, false)
	assertEq(t, "order.DiscretionaryAmt", ord.DiscretionaryAmt, 0.5)
	assertEq(t, "order.ModelCode", ord.ModelCode, "mc")
	assertEq(t, "order.PercentOffset", ord.PercentOffset, order.UnsetFloat)
	assertEq(t, "order.ShortSaleSlot", ord.ShortSaleSlot, 0)
	assertEq(t, "order.ExemptCode", ord.ExemptCode, -1)
	assertEq(t, "order.StartingPrice", ord.StartingPrice, order.UnsetFloat)
	assertEq(t, "order.DisplaySize", ord.DisplaySize, 10)
	assertEq(t, "order.AllOrNone", ord.AllOrNone, true)
	assertEq(t, "order.MinQty", ord.MinQty, order.UnsetInt)
	assertEq(t, "order.ParentID", ord.ParentID, 2)
	assertEq(t, "order.Volatility", ord.Volatility, order.UnsetFloat)
	assertEq(t, "order.DeltaNeutralOrderType", ord.DeltaNeutralOrderType, "")
	assertEq(t, "order.TrailingPercent", ord.TrailingPercent, order.UnsetFloat)
	assertEq(t, "order.BasisPointsType", ord.BasisPointsType, order.UnsetInt)
	assertEq(t, "order.ScaleInitLevelSize", ord.ScaleInitLevelSize, order.UnsetInt)
	assertEq(t, "order.ScalePriceIncrement", ord.ScalePriceIncrement, order.UnsetFloat)
	assertEq(t, "order.HedgeType", ord.HedgeType, "")
	assertEq(t, "order.AlgoStrategy", ord.AlgoStrategy, "Adaptive")
	if len(ord.AlgoParams) != 1 || ord.AlgoParams[0].Tag != "adaptivePriority" || ord.AlgoParams[0].Value != "Normal" {
		t.Errorf("AlgoParams = %+v, want [{adaptivePriority Normal}]", ord.AlgoParams)
	}
	assertEq(t, "order.WhatIf", ord.WhatIf, false)
	assertEq(t, "order.RandomizeSize", ord.RandomizeSize, false)
	assertEq(t, "order.RandomizePrice", ord.RandomizePrice, true)
	// decodeAdjustedOrderParams overwrites the earlier unset value, same
	// as the official decoder (trailStopPrice ends 0.0 in ground truth).
	assertEq(t, "order.TrailStopPrice", ord.TrailStopPrice, 0.0)
	assertEq(t, "order.LmtPriceOffset", ord.LmtPriceOffset, 0.0)
	assertEq(t, "order.SoftDollarTier", ord.SoftDollarTier, order.SoftDollarTier{
		Name: "tierN", Value: "tierV", DisplayName: "tierD",
	})
	assertEq(t, "order.CashQty", ord.CashQty, 5000.0)
	assertEq(t, "order.DontUseAutoPriceForHedge", ord.DontUseAutoPriceForHedge, true)
	assertEq(t, "order.IsOmsContainer", ord.IsOmsContainer, false)
	assertEq(t, "order.UsePriceMgmtAlgo", ord.UsePriceMgmtAlgo, true)
	assertEq(t, "order.Duration", ord.Duration, order.UnsetInt)
	assertEq(t, "order.PostToAts", ord.PostToAts, order.UnsetInt)
	assertEq(t, "order.MinTradeQty", ord.MinTradeQty, order.UnsetInt)
	assertEq(t, "order.CompeteAgainstBestOffset", ord.CompeteAgainstBestOffset, order.UnsetFloat)
	assertEq(t, "order.MidOffsetAtHalf", ord.MidOffsetAtHalf, order.UnsetFloat)

	// Conditions: one price condition, AND-joined.
	assertEq(t, "order.ConditionsIgnoreRth", ord.ConditionsIgnoreRth, true)
	assertEq(t, "order.ConditionsCancelOrder", ord.ConditionsCancelOrder, false)
	if len(ord.Conditions) != 1 {
		t.Fatalf("Conditions = %d, want 1", len(ord.Conditions))
	}
	pc, ok := ord.Conditions[0].(order.PriceCondition)
	if !ok {
		t.Fatalf("condition type = %T, want PriceCondition", ord.Conditions[0])
	}
	assertEq(t, "cond.Conj", pc.Conj, order.ConjunctionAnd)
	assertEq(t, "cond.IsMore", pc.IsMore, true)
	assertEq(t, "cond.Price", pc.Price, 150.5)
	assertEq(t, "cond.ConID", pc.ConID, 265598)
	assertEq(t, "cond.Exchange", pc.Exchange, "SMART")
	assertEq(t, "cond.TriggerMethod", pc.TriggerMethod, 2)

	// --- OrderState ---
	assertEq(t, "state.Status", st.Status, "Submitted")
	assertEq(t, "state.InitMarginBefore", st.InitMarginBefore, "1")
	assertEq(t, "state.MaintMarginBefore", st.MaintMarginBefore, "2")
	assertEq(t, "state.EquityWithLoanBefore", st.EquityWithLoanBefore, "3")
	assertEq(t, "state.InitMarginChange", st.InitMarginChange, "4")
	assertEq(t, "state.MaintMarginChange", st.MaintMarginChange, "5")
	assertEq(t, "state.EquityWithLoanChange", st.EquityWithLoanChange, "6")
	assertEq(t, "state.InitMarginAfter", st.InitMarginAfter, "7")
	assertEq(t, "state.MaintMarginAfter", st.MaintMarginAfter, "8")
	assertEq(t, "state.EquityWithLoanAfter", st.EquityWithLoanAfter, "9")
	assertEq(t, "state.CommissionAndFees", st.CommissionAndFees, order.UnsetFloat)
	assertEq(t, "state.CommissionAndFeesCurrency", st.CommissionAndFeesCurrency, "USD")
	assertEq(t, "state.WarningText", st.WarningText, "warn")
}

func assertEq[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}
