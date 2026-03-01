package contract

// Combo returns a Contract for a combination/spread order.
// Use the Add method on the returned ComboBuilder to append legs,
// then call Build to get the final Contract.
//
//	spread := contract.Combo("AAPL", "USD").
//	    Buy(leg1ConID, 1).
//	    Sell(leg2ConID, 1).
//	    Build()
func Combo(symbol, currency string) ComboBuilder {
	return ComboBuilder{
		contract: Contract{
			Symbol:   symbol,
			SecType:  "BAG",
			Exchange: "SMART",
			Currency: currency,
		},
	}
}

// ComboBuilder constructs a multi-leg combination contract using a
// fluent API. It is returned by [Combo] and should not be stored
// or reused after calling Build.
type ComboBuilder struct {
	contract Contract
}

// Buy adds a buy leg with the given contract ID and ratio.
//
//	b := contract.Combo("AAPL", "USD").Buy(265598, 1)
func (b ComboBuilder) Buy(conID, ratio int) ComboBuilder {
	b.contract.ComboLegs = append(b.contract.ComboLegs, ComboLeg{
		ConID:      conID,
		Ratio:      ratio,
		Action:     "BUY",
		Exchange:   b.contract.Exchange,
		ExemptCode: -1,
	})
	return b
}

// Sell adds a sell leg with the given contract ID and ratio.
//
//	b := contract.Combo("AAPL", "USD").Sell(265598, 1)
func (b ComboBuilder) Sell(conID, ratio int) ComboBuilder {
	b.contract.ComboLegs = append(b.contract.ComboLegs, ComboLeg{
		ConID:      conID,
		Ratio:      ratio,
		Action:     "SELL",
		Exchange:   b.contract.Exchange,
		ExemptCode: -1,
	})
	return b
}

// Add adds a custom leg with full control over all fields.
func (b ComboBuilder) Add(leg ComboLeg) ComboBuilder {
	b.contract.ComboLegs = append(b.contract.ComboLegs, leg)
	return b
}

// OnExchange sets the exchange for the combo and all subsequent legs.
func (b ComboBuilder) OnExchange(exchange string) ComboBuilder {
	b.contract.Exchange = exchange
	return b
}

// Build returns the completed Contract with all legs attached.
// The ComboBuilder should not be used after calling Build.
func (b ComboBuilder) Build() Contract {
	return b.contract
}
