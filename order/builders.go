package order

import "github.com/Oyal2/IBGO/decimal"

// Builder functions construct Order values with sensible defaults
// for each order type. Every builder returns a fully usable Order
// that can be passed to client.PlaceOrder along with a Contract.
//
// For order types that don't fit a builder, construct an Order literal:
//
//	o := order.Order{
//	    Action:        "BUY",
//	    TotalQuantity: 100,
//	    OrderType:     "REL",
//	    AuxPrice:      0.05,
//	    Transmit:      true,
//	}

// Market returns a market order.
//
//	buy  := order.Market("BUY", 100)
//	sell := order.Market("SELL", 50)
func Market(action string, quantity float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MKT",
		Tif:           "DAY",
		Transmit:      true,
	}
}

// Limit returns a limit order.
//
//	buy := order.Limit("BUY", 100, 150.00)
//	sell := order.Limit("SELL", 50, 160.00)
func Limit(action string, quantity float64, lmtPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LMT",
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// Stop returns a stop (stop-loss) order. The order becomes a market
// order when the stop price is reached.
//
//	sl := order.Stop("SELL", 100, 140.00)
func Stop(action string, quantity float64, stopPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP",
		AuxPrice:      stopPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// StopLimit returns a stop-limit order. The order becomes a limit
// order when the stop price is reached.
//
//	sl := order.StopLimit("SELL", 100, 140.00, 139.50)
func StopLimit(action string, quantity float64, stopPrice, lmtPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP LMT",
		AuxPrice:      stopPrice,
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// TrailingStop returns a trailing stop order with an absolute trail amount.
// The stop price trails the market by the specified amount.
//
//	ts := order.TrailingStop("SELL", 100, 5.00)
func TrailingStop(action string, quantity float64, trailAmount float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "TRAIL",
		AuxPrice:      trailAmount,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// TrailingStopPercent returns a trailing stop order with a percentage
// trail. The stop price trails the market by the specified percentage.
//
//	ts := order.TrailingStopPercent("SELL", 100, 2.0) // 2% trail
func TrailingStopPercent(action string, quantity float64, trailPercent float64) Order {
	return Order{
		Action:          action,
		TotalQuantity:   decimal.New(quantity),
		OrderType:       "TRAIL",
		TrailingPercent: trailPercent,
		Tif:             "DAY",
		Transmit:        true,
	}
}

// TrailingStopLimit returns a trailing stop-limit order. When the
// trail stop is triggered, a limit order is placed at the specified
// limit offset from the stop price.
//
//	tsl := order.TrailingStopLimit("SELL", 100, 5.00, 0.50, 145.00)
func TrailingStopLimit(action string, quantity float64,
	trailAmount, lmtOffset, trailStopPrice float64) Order {
	return Order{
		Action:         action,
		TotalQuantity:  decimal.New(quantity),
		OrderType:      "TRAIL LIMIT",
		AuxPrice:       trailAmount,
		LmtPrice:       lmtOffset,
		TrailStopPrice: trailStopPrice,
		Tif:            "DAY",
		Transmit:       true,
	}
}

// MarketOnClose returns a market-on-close order, executed at the
// closing price of the trading day.
//
//	moc := order.MarketOnClose("BUY", 100)
func MarketOnClose(action string, quantity float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MOC",
		Tif:           "DAY",
		Transmit:      true,
	}
}

// LimitOnClose returns a limit-on-close order, executed at the
// closing price but only if at or better than the limit price.
//
//	loc := order.LimitOnClose("BUY", 100, 150.00)
func LimitOnClose(action string, quantity float64, lmtPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LOC",
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// MarketIfTouched returns a market-if-touched order. A market order
// is triggered when the specified price is reached.
//
//	mit := order.MarketIfTouched("BUY", 100, 145.00)
func MarketIfTouched(action string, quantity float64, triggerPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MIT",
		AuxPrice:      triggerPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// LimitIfTouched returns a limit-if-touched order. A limit order
// is activated when the specified trigger price is reached.
//
//	lit := order.LimitIfTouched("BUY", 100, 145.00, 144.50)
func LimitIfTouched(action string, quantity float64,
	triggerPrice, lmtPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LIT",
		AuxPrice:      triggerPrice,
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// MidPrice returns a midprice order that pegs to the midpoint
// of the NBBO. The limit price acts as a price cap.
//
//	mp := order.MidPrice("BUY", 100, 150.00)
func MidPrice(action string, quantity float64, lmtPrice float64) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MIDPRICE",
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
	}
}

// Adaptive returns an adaptive market order that uses IB's adaptive
// algo to minimize market impact.
//
//	ao := order.Adaptive("BUY", 100, "Patient")
//
// Priority values: "Urgent", "Normal", "Patient".
func Adaptive(action string, quantity float64, priority string) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MKT",
		Tif:           "DAY",
		Transmit:      true,
		AlgoStrategy:  "Adaptive",
		AlgoParams: []TagValue{
			{Tag: "adaptivePriority", Value: priority},
		},
	}
}

// AdaptiveLimit returns an adaptive limit order.
//
//	al := order.AdaptiveLimit("BUY", 100, 150.00, "Normal")
func AdaptiveLimit(action string, quantity float64,
	lmtPrice float64, priority string) Order {
	return Order{
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LMT",
		LmtPrice:      lmtPrice,
		Tif:           "DAY",
		Transmit:      true,
		AlgoStrategy:  "Adaptive",
		AlgoParams: []TagValue{
			{Tag: "adaptivePriority", Value: priority},
		},
	}
}

// ---------------------------------------------------------------------------
// Modifier methods — value receivers, return copies.
// ---------------------------------------------------------------------------

// WithTif returns a copy with the time in force changed.
//
//	o := order.Limit("BUY", 100, 150).WithTif("GTC")
func (o Order) WithTif(tif string) Order {
	o.Tif = tif
	return o
}

// WithOutsideRTH returns a copy that allows execution outside
// regular trading hours.
//
//	o := order.Limit("BUY", 100, 150).WithOutsideRTH()
func (o Order) WithOutsideRTH() Order {
	o.OutsideRTH = true
	return o
}

// WithGoodAfterTime returns a copy that activates at the specified time.
//
//	o := order.Limit("BUY", 100, 150).WithGoodAfterTime("20250120 09:30:00 US/Eastern")
func (o Order) WithGoodAfterTime(gat string) Order {
	o.GoodAfterTime = gat
	return o
}

// WithGoodTillDate returns a copy that expires at the specified time.
// Also sets Tif to "GTD".
//
//	o := order.Limit("BUY", 100, 150).WithGoodTillDate("20250131 16:00:00 US/Eastern")
func (o Order) WithGoodTillDate(gtd string) Order {
	o.Tif = "GTD"
	o.GoodTillDate = gtd
	return o
}

// WithAccount returns a copy targeting a specific account.
//
//	o := order.Market("BUY", 100).WithAccount("DU12345")
func (o Order) WithAccount(acct string) Order {
	o.Account = acct
	return o
}

// WithOrderRef returns a copy with the reference string set.
//
//	o := order.Market("BUY", 100).WithOrderRef("my-strategy-v2")
func (o Order) WithOrderRef(ref string) Order {
	o.OrderRef = ref
	return o
}

// WithHidden returns a copy that is hidden from the order book.
func (o Order) WithHidden() Order {
	o.Hidden = true
	return o
}

// WithDisplaySize returns a copy configured as an iceberg order.
//
//	o := order.Limit("BUY", 1000, 150).WithDisplaySize(100)
func (o Order) WithDisplaySize(size int) Order {
	o.DisplaySize = size
	return o
}

// WithTransmit returns a copy with the transmit flag changed.
// When false, the order is held at TWS/Gateway without sending
// to the exchange.
func (o Order) WithTransmit(transmit bool) Order {
	o.Transmit = transmit
	return o
}

// WithWhatIf returns a copy in what-if mode, which returns margin
// and commission data without placing the order.
func (o Order) WithWhatIf() Order {
	o.WhatIf = true
	return o
}

// WithMinQty returns a copy with a minimum fill quantity.
func (o Order) WithMinQty(qty int) Order {
	o.MinQty = qty
	return o
}

// WithOCA returns a copy assigned to a One-Cancels-All group.
// ocaType: 1 = cancel remaining, 2 = reduce remaining,
// 3 = reduce remaining with block.
func (o Order) WithOCA(group string, ocaType int) Order {
	o.OCAGroup = group
	o.OCAType = ocaType
	return o
}

// WithConditions returns a copy with the specified order conditions.
func (o Order) WithConditions(conditions []OrderConditioner, ignoreRth, cancelOrder bool) Order {
	o.Conditions = conditions
	o.ConditionsIgnoreRth = ignoreRth
	o.ConditionsCancelOrder = cancelOrder
	return o
}
