package contract

import (
	"testing"
)

func TestStock(t *testing.T) {
	c := Stock("AAPL", "USD")

	assertEqual(t, "Symbol", c.Symbol, "AAPL")
	assertEqual(t, "SecType", c.SecType, "STK")
	assertEqual(t, "Exchange", c.Exchange, "SMART")
	assertEqual(t, "Currency", c.Currency, "USD")
}

func TestStock_European(t *testing.T) {
	c := Stock("BMW", "EUR").WithExchange("IBIS")

	assertEqual(t, "Symbol", c.Symbol, "BMW")
	assertEqual(t, "Currency", c.Currency, "EUR")
	assertEqual(t, "Exchange", c.Exchange, "IBIS")
}

func TestOption_Call(t *testing.T) {
	c := Option("AAPL", "20250321", 185.0, "C", "USD")

	assertEqual(t, "Symbol", c.Symbol, "AAPL")
	assertEqual(t, "SecType", c.SecType, "OPT")
	assertEqual(t, "LastTradeDate", c.LastTradeDateOrContractMonth, "20250321")
	assertEqualFloat(t, "Strike", c.Strike, 185.0)
	assertEqual(t, "Right", c.Right, "C")
	assertEqual(t, "Multiplier", c.Multiplier, "100")
	assertEqual(t, "Exchange", c.Exchange, "SMART")
	assertEqual(t, "Currency", c.Currency, "USD")
}

func TestOption_Put(t *testing.T) {
	c := Option("AAPL", "20250321", 180.0, "P", "USD")

	assertEqual(t, "Right", c.Right, "P")
	assertEqualFloat(t, "Strike", c.Strike, 180.0)
}

func TestFuture(t *testing.T) {
	c := Future("ES", "202503", "GLOBEX", "USD")

	assertEqual(t, "Symbol", c.Symbol, "ES")
	assertEqual(t, "SecType", c.SecType, "FUT")
	assertEqual(t, "LastTradeDate", c.LastTradeDateOrContractMonth, "202503")
	assertEqual(t, "Exchange", c.Exchange, "GLOBEX")
	assertEqual(t, "Currency", c.Currency, "USD")
}

func TestFutureOption(t *testing.T) {
	c := FutureOption("ES", "20250321", 5000, "C", "GLOBEX", "USD")

	assertEqual(t, "SecType", c.SecType, "FOP")
	assertEqualFloat(t, "Strike", c.Strike, 5000.0)
	assertEqual(t, "Right", c.Right, "C")
	assertEqual(t, "Exchange", c.Exchange, "GLOBEX")
}

func TestForex(t *testing.T) {
	c := Forex("EUR", "USD")

	assertEqual(t, "Symbol", c.Symbol, "EUR")
	assertEqual(t, "SecType", c.SecType, "CASH")
	assertEqual(t, "Exchange", c.Exchange, "IDEALPRO")
	assertEqual(t, "Currency", c.Currency, "USD")
}

func TestIndex(t *testing.T) {
	c := Index("SPX", "CBOE", "USD")

	assertEqual(t, "Symbol", c.Symbol, "SPX")
	assertEqual(t, "SecType", c.SecType, "IND")
	assertEqual(t, "Exchange", c.Exchange, "CBOE")
}

func TestCFD(t *testing.T) {
	c := CFD("AAPL", "USD")

	assertEqual(t, "Symbol", c.Symbol, "AAPL")
	assertEqual(t, "SecType", c.SecType, "CFD")
	assertEqual(t, "Exchange", c.Exchange, "SMART")
}

func TestBond(t *testing.T) {
	c := Bond("912828YK0")

	assertEqual(t, "SecType", c.SecType, "BOND")
	assertEqual(t, "SecIDType", c.SecIDType, "CUSIP")
	assertEqual(t, "SecID", c.SecID, "912828YK0")
	assertEqual(t, "Exchange", c.Exchange, "SMART")
	assertEqual(t, "Currency", c.Currency, "USD")
}

func TestByConID(t *testing.T) {
	c := ByConID(265598)

	assertEqualInt(t, "ConID", c.ConID, 265598)
	assertEqual(t, "Exchange", c.Exchange, "SMART")
	assertEqual(t, "Symbol", c.Symbol, "")
	assertEqual(t, "SecType", c.SecType, "")
}

func TestByLocalSymbol(t *testing.T) {
	c := ByLocalSymbol("ESH5", "FUT", "GLOBEX", "USD")

	assertEqual(t, "LocalSymbol", c.LocalSymbol, "ESH5")
	assertEqual(t, "SecType", c.SecType, "FUT")
	assertEqual(t, "Exchange", c.Exchange, "GLOBEX")
	assertEqual(t, "Currency", c.Currency, "USD")
}

// ---------------------------------------------------------------------------
// Modifier methods
// ---------------------------------------------------------------------------

func TestWithExchange(t *testing.T) {
	original := Stock("AAPL", "USD")
	modified := original.WithExchange("NYSE")

	assertEqual(t, "original.Exchange", original.Exchange, "SMART")
	assertEqual(t, "modified.Exchange", modified.Exchange, "NYSE")
}

func TestWithPrimaryExchange(t *testing.T) {
	c := Stock("AAPL", "USD").WithPrimaryExchange("NASDAQ")
	assertEqual(t, "PrimaryExchange", c.PrimaryExchange, "NASDAQ")
}

func TestWithTradingClass(t *testing.T) {
	c := Option("SPX", "20250321", 5000, "C", "USD").WithTradingClass("SPXW")
	assertEqual(t, "TradingClass", c.TradingClass, "SPXW")
}

func TestWithMultiplier(t *testing.T) {
	c := Future("ES", "202503", "GLOBEX", "USD").WithMultiplier("50")
	assertEqual(t, "Multiplier", c.Multiplier, "50")
}

func TestWithIncludeExpired(t *testing.T) {
	c := Stock("AAPL", "USD").WithIncludeExpired()
	if !c.IncludeExpired {
		t.Error("IncludeExpired = false, want true")
	}
}

func TestModifiers_Chainable(t *testing.T) {
	c := Stock("AAPL", "USD").
		WithExchange("NYSE").
		WithPrimaryExchange("NASDAQ").
		WithTradingClass("NMS")

	assertEqual(t, "Exchange", c.Exchange, "NYSE")
	assertEqual(t, "PrimaryExchange", c.PrimaryExchange, "NASDAQ")
	assertEqual(t, "TradingClass", c.TradingClass, "NMS")
}

func TestModifiers_DoNotMutateOriginal(t *testing.T) {
	original := Stock("AAPL", "USD")
	_ = original.WithExchange("NYSE")
	_ = original.WithPrimaryExchange("NASDAQ")

	assertEqual(t, "original.Exchange", original.Exchange, "SMART")
	assertEqual(t, "original.PrimaryExchange", original.PrimaryExchange, "")
}

// ---------------------------------------------------------------------------
// Combo builder
// ---------------------------------------------------------------------------

func TestCombo_BasicSpread(t *testing.T) {
	c := Combo("AAPL", "USD").
		Buy(100, 1).
		Sell(200, 1).
		Build()

	assertEqual(t, "SecType", c.SecType, "BAG")
	assertEqual(t, "Exchange", c.Exchange, "SMART")
	assertEqual(t, "Currency", c.Currency, "USD")

	if len(c.ComboLegs) != 2 {
		t.Fatalf("combo legs = %d, want 2", len(c.ComboLegs))
	}

	buy := c.ComboLegs[0]
	assertEqualInt(t, "buy.ConID", buy.ConID, 100)
	assertEqualInt(t, "buy.Ratio", buy.Ratio, 1)
	assertEqual(t, "buy.Action", buy.Action, "BUY")
	assertEqual(t, "buy.Exchange", buy.Exchange, "SMART")
	assertEqualInt(t, "buy.ExemptCode", buy.ExemptCode, -1)

	sell := c.ComboLegs[1]
	assertEqualInt(t, "sell.ConID", sell.ConID, 200)
	assertEqual(t, "sell.Action", sell.Action, "SELL")
}

func TestCombo_CustomExchange(t *testing.T) {
	c := Combo("ES", "USD").
		OnExchange("GLOBEX").
		Buy(100, 1).
		Sell(200, 1).
		Build()

	assertEqual(t, "Exchange", c.Exchange, "GLOBEX")
	assertEqual(t, "leg[0].Exchange", c.ComboLegs[0].Exchange, "GLOBEX")
	assertEqual(t, "leg[1].Exchange", c.ComboLegs[1].Exchange, "GLOBEX")
}

func TestCombo_UnequalRatio(t *testing.T) {
	c := Combo("SPX", "USD").
		Buy(100, 1).
		Sell(200, 2).
		Build()

	assertEqualInt(t, "leg[0].Ratio", c.ComboLegs[0].Ratio, 1)
	assertEqualInt(t, "leg[1].Ratio", c.ComboLegs[1].Ratio, 2)
}

func TestCombo_CustomLeg(t *testing.T) {
	c := Combo("AAPL", "USD").
		Add(ComboLeg{
			ConID:     300,
			Ratio:     1,
			Action:    "BUY",
			Exchange:  "NYSE",
			OpenClose: 1,
		}).
		Build()

	if len(c.ComboLegs) != 1 {
		t.Fatalf("combo legs = %d, want 1", len(c.ComboLegs))
	}
	assertEqual(t, "Exchange", c.ComboLegs[0].Exchange, "NYSE")
	assertEqualInt(t, "OpenClose", c.ComboLegs[0].OpenClose, 1)
}

func TestCombo_Empty(t *testing.T) {
	c := Combo("AAPL", "USD").Build()

	assertEqual(t, "SecType", c.SecType, "BAG")
	if len(c.ComboLegs) != 0 {
		t.Errorf("combo legs = %d, want 0", len(c.ComboLegs))
	}
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func assertEqual(t *testing.T, field, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", field, got, want)
	}
}

func assertEqualInt(t *testing.T, field string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", field, got, want)
	}
}

func assertEqualFloat(t *testing.T, field string, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %f, want %f", field, got, want)
	}
}
