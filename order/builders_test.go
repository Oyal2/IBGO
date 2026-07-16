package order

import "testing"

// ---------------------------------------------------------------------------
// Simple order builders
// ---------------------------------------------------------------------------

func TestMarket(t *testing.T) {
	o := Market("BUY", 100)

	assertEqual(t, "Action", o.Action, "BUY")
	assertFloat(t, "TotalQuantity", o.TotalQuantity.Float64(), 100)
	assertEqual(t, "OrderType", o.OrderType, "MKT")
	assertEqual(t, "Tif", o.Tif, "DAY")
	assertBool(t, "Transmit", o.Transmit, true)
	assertFloat(t, "LmtPrice", o.LmtPrice, 0)
	assertFloat(t, "AuxPrice", o.AuxPrice, 0)
}

func TestMarket_Sell(t *testing.T) {
	o := Market("SELL", 50)
	assertEqual(t, "Action", o.Action, "SELL")
	assertFloat(t, "TotalQuantity", o.TotalQuantity.Float64(), 50)
}

func TestLimit(t *testing.T) {
	o := Limit("BUY", 100, 150.50)

	assertEqual(t, "Action", o.Action, "BUY")
	assertFloat(t, "TotalQuantity", o.TotalQuantity.Float64(), 100)
	assertEqual(t, "OrderType", o.OrderType, "LMT")
	assertFloat(t, "LmtPrice", o.LmtPrice, 150.50)
	assertEqual(t, "Tif", o.Tif, "DAY")
	assertBool(t, "Transmit", o.Transmit, true)
}

func TestStop(t *testing.T) {
	o := Stop("SELL", 100, 140.00)

	assertEqual(t, "Action", o.Action, "SELL")
	assertFloat(t, "TotalQuantity", o.TotalQuantity.Float64(), 100)
	assertEqual(t, "OrderType", o.OrderType, "STP")
	assertFloat(t, "AuxPrice", o.AuxPrice, 140.00)
	assertFloat(t, "LmtPrice", o.LmtPrice, 0)
}

func TestStopLimit(t *testing.T) {
	o := StopLimit("SELL", 100, 140.00, 139.50)

	assertEqual(t, "OrderType", o.OrderType, "STP LMT")
	assertFloat(t, "AuxPrice", o.AuxPrice, 140.00)
	assertFloat(t, "LmtPrice", o.LmtPrice, 139.50)
}

func TestTrailingStop(t *testing.T) {
	o := TrailingStop("SELL", 100, 5.00)

	assertEqual(t, "OrderType", o.OrderType, "TRAIL")
	assertFloat(t, "AuxPrice", o.AuxPrice, 5.00)
	assertFloat(t, "TrailingPercent", o.TrailingPercent, 0)
}

func TestTrailingStopPercent(t *testing.T) {
	o := TrailingStopPercent("SELL", 100, 2.0)

	assertEqual(t, "OrderType", o.OrderType, "TRAIL")
	assertFloat(t, "TrailingPercent", o.TrailingPercent, 2.0)
	assertFloat(t, "AuxPrice", o.AuxPrice, 0) // Not used for percent trail.
}

func TestTrailingStopLimit(t *testing.T) {
	o := TrailingStopLimit("SELL", 100, 5.00, 0.50, 145.00)

	assertEqual(t, "OrderType", o.OrderType, "TRAIL LIMIT")
	assertFloat(t, "AuxPrice", o.AuxPrice, 5.00)
	assertFloat(t, "LmtPrice", o.LmtPrice, 0.50)
	assertFloat(t, "TrailStopPrice", o.TrailStopPrice, 145.00)
}

func TestMarketOnClose(t *testing.T) {
	o := MarketOnClose("BUY", 100)

	assertEqual(t, "OrderType", o.OrderType, "MOC")
	assertEqual(t, "Tif", o.Tif, "DAY")
}

func TestLimitOnClose(t *testing.T) {
	o := LimitOnClose("BUY", 100, 150.00)

	assertEqual(t, "OrderType", o.OrderType, "LOC")
	assertFloat(t, "LmtPrice", o.LmtPrice, 150.00)
}

func TestMarketIfTouched(t *testing.T) {
	o := MarketIfTouched("BUY", 100, 145.00)

	assertEqual(t, "OrderType", o.OrderType, "MIT")
	assertFloat(t, "AuxPrice", o.AuxPrice, 145.00)
}

func TestLimitIfTouched(t *testing.T) {
	o := LimitIfTouched("BUY", 100, 145.00, 144.50)

	assertEqual(t, "OrderType", o.OrderType, "LIT")
	assertFloat(t, "AuxPrice", o.AuxPrice, 145.00)
	assertFloat(t, "LmtPrice", o.LmtPrice, 144.50)
}

func TestMidPrice(t *testing.T) {
	o := MidPrice("BUY", 100, 150.00)

	assertEqual(t, "OrderType", o.OrderType, "MIDPRICE")
	assertFloat(t, "LmtPrice", o.LmtPrice, 150.00)
}

func TestAdaptive(t *testing.T) {
	o := Adaptive("BUY", 100, "Patient")

	assertEqual(t, "OrderType", o.OrderType, "MKT")
	assertEqual(t, "AlgoStrategy", o.AlgoStrategy, "Adaptive")
	if len(o.AlgoParams) != 1 {
		t.Fatalf("AlgoParams len = %d, want 1", len(o.AlgoParams))
	}
	assertEqual(t, "AlgoParams[0].Tag", o.AlgoParams[0].Tag, "adaptivePriority")
	assertEqual(t, "AlgoParams[0].Value", o.AlgoParams[0].Value, "Patient")
}

func TestAdaptiveLimit(t *testing.T) {
	o := AdaptiveLimit("BUY", 100, 150.00, "Normal")

	assertEqual(t, "OrderType", o.OrderType, "LMT")
	assertFloat(t, "LmtPrice", o.LmtPrice, 150.00)
	assertEqual(t, "AlgoStrategy", o.AlgoStrategy, "Adaptive")
	if len(o.AlgoParams) != 1 {
		t.Fatalf("AlgoParams len = %d, want 1", len(o.AlgoParams))
	}
	assertEqual(t, "AlgoParams[0].Value", o.AlgoParams[0].Value, "Normal")
}

// ---------------------------------------------------------------------------
// Modifier methods
// ---------------------------------------------------------------------------

func TestWithTif(t *testing.T) {
	o := Limit("BUY", 100, 150).WithTif("GTC")
	assertEqual(t, "Tif", o.Tif, "GTC")
}

func TestWithOutsideRTH(t *testing.T) {
	o := Limit("BUY", 100, 150).WithOutsideRTH()
	assertBool(t, "OutsideRTH", o.OutsideRTH, true)
}

func TestWithGoodAfterTime(t *testing.T) {
	o := Limit("BUY", 100, 150).WithGoodAfterTime("20250120 09:30:00 US/Eastern")
	assertEqual(t, "GoodAfterTime", o.GoodAfterTime, "20250120 09:30:00 US/Eastern")
}

func TestWithGoodTillDate(t *testing.T) {
	o := Limit("BUY", 100, 150).WithGoodTillDate("20250131 16:00:00 US/Eastern")
	assertEqual(t, "Tif", o.Tif, "GTD")
	assertEqual(t, "GoodTillDate", o.GoodTillDate, "20250131 16:00:00 US/Eastern")
}

func TestWithAccount(t *testing.T) {
	o := Market("BUY", 100).WithAccount("DU12345")
	assertEqual(t, "Account", o.Account, "DU12345")
}

func TestWithOrderRef(t *testing.T) {
	o := Market("BUY", 100).WithOrderRef("my-strategy-v2")
	assertEqual(t, "OrderRef", o.OrderRef, "my-strategy-v2")
}

func TestWithHidden(t *testing.T) {
	o := Limit("BUY", 1000, 150).WithHidden()
	assertBool(t, "Hidden", o.Hidden, true)
}

func TestWithDisplaySize(t *testing.T) {
	o := Limit("BUY", 1000, 150).WithDisplaySize(100)
	assertInt(t, "DisplaySize", o.DisplaySize, 100)
}

func TestWithTransmit(t *testing.T) {
	o := Market("BUY", 100).WithTransmit(false)
	assertBool(t, "Transmit", o.Transmit, false)
}

func TestWithWhatIf(t *testing.T) {
	o := Market("BUY", 100).WithWhatIf()
	assertBool(t, "WhatIf", o.WhatIf, true)
}

func TestWithMinQty(t *testing.T) {
	o := Limit("BUY", 100, 150).WithMinQty(50)
	assertInt(t, "MinQty", o.MinQty, 50)
}

func TestWithOCA(t *testing.T) {
	o := Limit("BUY", 100, 150).WithOCA("my-group", 1)
	assertEqual(t, "OCAGroup", o.OCAGroup, "my-group")
	assertInt(t, "OCAType", o.OCAType, 1)
}

func TestWithConditions(t *testing.T) {
	conds := []OrderConditioner{
		PriceCondition{ConID: 265598, Exchange: "SMART", IsMore: true, Price: 200, Conj: ConjunctionAnd},
	}

	o := Limit("BUY", 100, 150).WithConditions(conds, true, false)

	if len(o.Conditions) != 1 {
		t.Fatalf("Conditions len = %d, want 1", len(o.Conditions))
	}
	assertBool(t, "ConditionsIgnoreRth", o.ConditionsIgnoreRth, true)
	assertBool(t, "ConditionsCancelOrder", o.ConditionsCancelOrder, false)
}

// ---------------------------------------------------------------------------
// Modifiers do not mutate original
// ---------------------------------------------------------------------------

func TestModifiers_DoNotMutateOriginal(t *testing.T) {
	original := Limit("BUY", 100, 150)

	_ = original.WithTif("GTC")
	_ = original.WithOutsideRTH()
	_ = original.WithAccount("DU12345")

	assertEqual(t, "original.Tif", original.Tif, "DAY")
	assertBool(t, "original.OutsideRTH", original.OutsideRTH, false)
	assertEqual(t, "original.Account", original.Account, "")
}

// ---------------------------------------------------------------------------
// Modifier chaining
// ---------------------------------------------------------------------------

func TestModifiers_Chainable(t *testing.T) {
	o := Limit("BUY", 100, 150.00).
		WithTif("GTC").
		WithOutsideRTH().
		WithAccount("DU12345").
		WithOrderRef("alpha-v3").
		WithHidden().
		WithDisplaySize(25)

	assertEqual(t, "Tif", o.Tif, "GTC")
	assertBool(t, "OutsideRTH", o.OutsideRTH, true)
	assertEqual(t, "Account", o.Account, "DU12345")
	assertEqual(t, "OrderRef", o.OrderRef, "alpha-v3")
	assertBool(t, "Hidden", o.Hidden, true)
	assertInt(t, "DisplaySize", o.DisplaySize, 25)
}

// ---------------------------------------------------------------------------
// Bracket orders
// ---------------------------------------------------------------------------

func TestBracket_Buy(t *testing.T) {
	parent, tp, sl := Bracket(100, "BUY", 100, "LMT", 150, 160, 140)

	// Parent.
	assertInt(t, "parent.OrderID", parent.OrderID, 100)
	assertEqual(t, "parent.Action", parent.Action, "BUY")
	assertFloat(t, "parent.TotalQuantity", parent.TotalQuantity.Float64(), 100)
	assertEqual(t, "parent.OrderType", parent.OrderType, "LMT")
	assertFloat(t, "parent.LmtPrice", parent.LmtPrice, 150)
	assertBool(t, "parent.Transmit", parent.Transmit, false)
	assertEqual(t, "parent.Tif", parent.Tif, "GTC")

	// Take profit.
	assertInt(t, "tp.OrderID", tp.OrderID, 101)
	assertInt(t, "tp.ParentID", tp.ParentID, 100)
	assertEqual(t, "tp.Action", tp.Action, "SELL")
	assertFloat(t, "tp.TotalQuantity", tp.TotalQuantity.Float64(), 100)
	assertEqual(t, "tp.OrderType", tp.OrderType, "LMT")
	assertFloat(t, "tp.LmtPrice", tp.LmtPrice, 160)
	assertBool(t, "tp.Transmit", tp.Transmit, false)

	// Stop loss.
	assertInt(t, "sl.OrderID", sl.OrderID, 102)
	assertInt(t, "sl.ParentID", sl.ParentID, 100)
	assertEqual(t, "sl.Action", sl.Action, "SELL")
	assertFloat(t, "sl.TotalQuantity", sl.TotalQuantity.Float64(), 100)
	assertEqual(t, "sl.OrderType", sl.OrderType, "STP")
	assertFloat(t, "sl.AuxPrice", sl.AuxPrice, 140)
	assertBool(t, "sl.Transmit", sl.Transmit, true) // Last order transmits.
}

func TestBracket_Sell(t *testing.T) {
	parent, tp, sl := Bracket(200, "SELL", 50, "LMT", 150, 140, 160)

	// Reversed: selling, so children buy back.
	assertEqual(t, "parent.Action", parent.Action, "SELL")
	assertEqual(t, "tp.Action", tp.Action, "BUY")
	assertEqual(t, "sl.Action", sl.Action, "BUY")
}

func TestBracketLimit(t *testing.T) {
	parent, tp, sl := BracketLimit(100, "BUY", 100, 150, 160, 140)

	assertEqual(t, "parent.OrderType", parent.OrderType, "LMT")
	assertFloat(t, "parent.LmtPrice", parent.LmtPrice, 150)
	assertFloat(t, "tp.LmtPrice", tp.LmtPrice, 160)
	assertFloat(t, "sl.AuxPrice", sl.AuxPrice, 140)
}

func TestBracketMarket(t *testing.T) {
	parent, tp, sl := BracketMarket(100, "BUY", 100, 160, 140)

	assertEqual(t, "parent.OrderType", parent.OrderType, "MKT")
	assertFloat(t, "parent.LmtPrice", parent.LmtPrice, 0)
	assertInt(t, "parent.OrderID", parent.OrderID, 100)
	assertInt(t, "tp.OrderID", tp.OrderID, 101)
	assertInt(t, "sl.OrderID", sl.OrderID, 102)
	assertBool(t, "parent.Transmit", parent.Transmit, false)
	assertBool(t, "tp.Transmit", tp.Transmit, false)
	assertBool(t, "sl.Transmit", sl.Transmit, true)
}

func TestBracketMarket_Sell(t *testing.T) {
	parent, tp, sl := BracketMarket(300, "SELL", 200, 140, 160)

	assertEqual(t, "parent.Action", parent.Action, "SELL")
	assertEqual(t, "tp.Action", tp.Action, "BUY")
	assertEqual(t, "sl.Action", sl.Action, "BUY")
	assertFloat(t, "tp.LmtPrice", tp.LmtPrice, 140)
	assertFloat(t, "sl.AuxPrice", sl.AuxPrice, 160)
}

func TestBracketStopLimit(t *testing.T) {
	parent, tp, sl := BracketStopLimit(100, "BUY", 100,
		155.00, 154.50, 165.00, 145.00)

	assertEqual(t, "parent.OrderType", parent.OrderType, "STP LMT")
	assertFloat(t, "parent.AuxPrice", parent.AuxPrice, 155.00)
	assertFloat(t, "parent.LmtPrice", parent.LmtPrice, 154.50)
	assertFloat(t, "tp.LmtPrice", tp.LmtPrice, 165.00)
	assertFloat(t, "sl.AuxPrice", sl.AuxPrice, 145.00)
	assertBool(t, "parent.Transmit", parent.Transmit, false)
	assertBool(t, "sl.Transmit", sl.Transmit, true)
}

// ---------------------------------------------------------------------------
// Bracket — order ID allocation
// ---------------------------------------------------------------------------

func TestBracket_OrderIDAllocation(t *testing.T) {
	ids := []int{1, 100, 999}

	for _, base := range ids {
		parent, tp, sl := BracketLimit(base, "BUY", 100, 150, 160, 140)

		assertInt(t, "parent.OrderID", parent.OrderID, base)
		assertInt(t, "tp.OrderID", tp.OrderID, base+1)
		assertInt(t, "sl.OrderID", sl.OrderID, base+2)
		assertInt(t, "tp.ParentID", tp.ParentID, base)
		assertInt(t, "sl.ParentID", sl.ParentID, base)
	}
}

// ---------------------------------------------------------------------------
// Bracket — transmit pattern
// ---------------------------------------------------------------------------

func TestBracket_TransmitPattern(t *testing.T) {
	// Only the last order should transmit.
	parent, tp, sl := BracketLimit(1, "BUY", 100, 150, 160, 140)

	assertBool(t, "parent.Transmit", parent.Transmit, false)
	assertBool(t, "tp.Transmit", tp.Transmit, false)
	assertBool(t, "sl.Transmit", sl.Transmit, true)
}

// ---------------------------------------------------------------------------
// Bracket — children use GTC
// ---------------------------------------------------------------------------

func TestBracket_ChildrenUseGTC(t *testing.T) {
	_, tp, sl := BracketLimit(1, "BUY", 100, 150, 160, 140)

	assertEqual(t, "tp.Tif", tp.Tif, "GTC")
	assertEqual(t, "sl.Tif", sl.Tif, "GTC")
}
