package contract

// Builder functions construct Contract values with sensible defaults for
// each security type. Every builder returns a fully usable Contract that
// can be passed directly to client methods.
//
// For instruments that don't fit a builder, construct a Contract literal:
//
//	c := contract.Contract{
//	    ConID: 265598, // AAPL
//	}

// Stock returns a Contract for a US equity routed through SMART.
//
//	c := contract.Stock("AAPL", "USD")
//	c := contract.Stock("BMW", "EUR").WithExchange("IBIS")
func Stock(symbol, currency string) Contract {
	return Contract{
		Symbol:   symbol,
		SecType:  "STK",
		Exchange: "SMART",
		Currency: currency,
	}
}

// Option returns a Contract for an equity option.
//
//	call := contract.Option("AAPL", "20250321", 185.0, "C", "USD")
//	put  := contract.Option("AAPL", "20250321", 185.0, "P", "USD")
func Option(symbol, expiry string, strike float64, right, currency string) Contract {
	return Contract{
		Symbol:                       symbol,
		SecType:                      "OPT",
		LastTradeDateOrContractMonth: expiry,
		Strike:                       strike,
		Right:                        right,
		Multiplier:                   "100",
		Exchange:                     "SMART",
		Currency:                     currency,
	}
}

// Future returns a Contract for a futures contract.
//
//	es := contract.Future("ES", "202503", "GLOBEX", "USD")
//	cl := contract.Future("CL", "202503", "NYMEX", "USD")
func Future(symbol, expiry, exchange, currency string) Contract {
	return Contract{
		Symbol:                       symbol,
		SecType:                      "FUT",
		LastTradeDateOrContractMonth: expiry,
		Exchange:                     exchange,
		Currency:                     currency,
	}
}

// FutureOption returns a Contract for a futures option (FOP).
//
//	c := contract.FutureOption("ES", "20250321", 5000, "C", "GLOBEX", "USD")
func FutureOption(symbol, expiry string, strike float64, right, exchange, currency string) Contract {
	return Contract{
		Symbol:                       symbol,
		SecType:                      "FOP",
		LastTradeDateOrContractMonth: expiry,
		Strike:                       strike,
		Right:                        right,
		Exchange:                     exchange,
		Currency:                     currency,
	}
}

// Forex returns a Contract for a currency pair on IDEALPRO.
//
//	c := contract.Forex("EUR", "USD")  // EUR.USD pair
//	c := contract.Forex("GBP", "JPY")
func Forex(symbol, currency string) Contract {
	return Contract{
		Symbol:   symbol,
		SecType:  "CASH",
		Exchange: "IDEALPRO",
		Currency: currency,
	}
}

// Index returns a Contract for a market index.
//
//	spx := contract.Index("SPX", "CBOE", "USD")
//	vix := contract.Index("VIX", "CBOE", "USD")
func Index(symbol, exchange, currency string) Contract {
	return Contract{
		Symbol:   symbol,
		SecType:  "IND",
		Exchange: exchange,
		Currency: currency,
	}
}

// CFD returns a Contract for a contract for difference.
//
//	c := contract.CFD("AAPL", "USD")
func CFD(symbol, currency string) Contract {
	return Contract{
		Symbol:   symbol,
		SecType:  "CFD",
		Exchange: "SMART",
		Currency: currency,
	}
}

// Bond returns a Contract for a bond identified by CUSIP.
//
//	c := contract.Bond("912828YK0") // US Treasury
func Bond(cusip string) Contract {
	return Contract{
		SecType:   "BOND",
		SecIDType: "CUSIP",
		SecID:     cusip,
		Exchange:  "SMART",
		Currency:  "USD",
	}
}

// ByConID returns a Contract identified solely by its IB contract ID.
// This is the most precise way to specify an instrument when the ConID
// is known from a prior contract details lookup.
//
//	c := contract.ByConID(265598) // AAPL
func ByConID(conID int) Contract {
	return Contract{
		ConID:    conID,
		Exchange: "SMART",
	}
}

// ByLocalSymbol returns a Contract identified by its exchange-native symbol.
// Useful for futures where the local symbol encodes the expiry.
//
//	c := contract.ByLocalSymbol("ESH5", "FUT", "GLOBEX", "USD")
func ByLocalSymbol(localSymbol, secType, exchange, currency string) Contract {
	return Contract{
		LocalSymbol: localSymbol,
		SecType:     secType,
		Exchange:    exchange,
		Currency:    currency,
	}
}

// ---------------------------------------------------------------------------
// Modifier methods
// ---------------------------------------------------------------------------

// WithExchange returns a copy of c with the exchange changed.
//
//	c := contract.Stock("BMW", "EUR").WithExchange("IBIS")
func (c Contract) WithExchange(exchange string) Contract {
	c.Exchange = exchange
	return c
}

// WithPrimaryExchange returns a copy of c with the primary exchange set.
// This disambiguates symbols listed on multiple exchanges.
//
//	c := contract.Stock("AAPL", "USD").WithPrimaryExchange("NASDAQ")
func (c Contract) WithPrimaryExchange(exchange string) Contract {
	c.PrimaryExchange = exchange
	return c
}

// WithTradingClass returns a copy of c with the trading class set.
//
//	c := contract.Option("SPX", "20250321", 5000, "C", "USD").WithTradingClass("SPXW")
func (c Contract) WithTradingClass(class string) Contract {
	c.TradingClass = class
	return c
}

// WithMultiplier returns a copy of c with the multiplier set.
//
//	c := contract.Future("ES", "202503", "GLOBEX", "USD").WithMultiplier("50")
func (c Contract) WithMultiplier(mult string) Contract {
	c.Multiplier = mult
	return c
}

// WithIncludeExpired returns a copy of c that allows expired contracts
// in historical data queries.
func (c Contract) WithIncludeExpired() Contract {
	c.IncludeExpired = true
	return c
}
