package order

import "github.com/Oyal2/IBGO/decimal"

// Bracket creates a bracket order consisting of three linked orders:
// a parent entry order, a take-profit limit order, and a stop-loss
// stop order. If the parent fills, both child orders become active.
// If either child fills, the other is cancelled (OCA behavior).
//
// The parent order is submitted with Transmit=false so the children
// can be attached before any are sent to the exchange. Only the
// last child has Transmit=true, which transmits the entire bracket.
//
// parentOrderID must be pre-allocated via client.NextOrderID().
// The take-profit and stop-loss automatically use parentOrderID+1
// and parentOrderID+2.
//
// Example:
//
//	parent, tp, sl := order.Bracket(
//	    nextID, "BUY", 100,
//	    "LMT", 150.00,   // entry: buy 100 at limit $150
//	    160.00,           // take profit at $160
//	    140.00,           // stop loss at $140
//	)
//
// Place all three:
//
//	client.PlaceOrder(ctx, parent.OrderID, con, ...)
//	client.PlaceOrder(ctx, tp.OrderID, con, ...)
//	client.PlaceOrder(ctx, sl.OrderID, con, ...)
func Bracket(parentOrderID int, action string, quantity float64,
	orderType string, lmtPrice float64,
	takeProfitPrice, stopLossPrice float64) (parent, takeProfit, stopLoss Order) {

	reverseAction := "SELL"
	if action == "SELL" {
		reverseAction = "BUY"
	}

	parent = Order{
		OrderID:       parentOrderID,
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     orderType,
		LmtPrice:      lmtPrice,
		Tif:           "GTC",
		Transmit:      false, // Hold until children are attached.
	}

	takeProfit = Order{
		OrderID:       parentOrderID + 1,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LMT",
		LmtPrice:      takeProfitPrice,
		Tif:           "GTC",
		Transmit:      false, // Hold until stop-loss is attached.
	}

	stopLoss = Order{
		OrderID:       parentOrderID + 2,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP",
		AuxPrice:      stopLossPrice,
		Tif:           "GTC",
		Transmit:      true, // Transmit the whole bracket.
	}

	return parent, takeProfit, stopLoss
}

// BracketLimit creates a bracket order with a limit entry.
// This is a convenience wrapper around Bracket.
//
//	parent, tp, sl := order.BracketLimit(nextID, "BUY", 100, 150, 160, 140)
func BracketLimit(parentOrderID int, action string, quantity float64,
	entryPrice, takeProfitPrice, stopLossPrice float64) (parent, takeProfit, stopLoss Order) {
	return Bracket(parentOrderID, action, quantity,
		"LMT", entryPrice, takeProfitPrice, stopLossPrice)
}

// BracketMarket creates a bracket order with a market entry.
// The entry order executes immediately at market price.
//
//	parent, tp, sl := order.BracketMarket(nextID, "BUY", 100, 160, 140)
func BracketMarket(parentOrderID int, action string, quantity float64,
	takeProfitPrice, stopLossPrice float64) (parent, takeProfit, stopLoss Order) {

	reverseAction := "SELL"
	if action == "SELL" {
		reverseAction = "BUY"
	}

	parent = Order{
		OrderID:       parentOrderID,
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "MKT",
		Tif:           "GTC",
		Transmit:      false,
	}

	takeProfit = Order{
		OrderID:       parentOrderID + 1,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LMT",
		LmtPrice:      takeProfitPrice,
		Tif:           "GTC",
		Transmit:      false,
	}

	stopLoss = Order{
		OrderID:       parentOrderID + 2,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP",
		AuxPrice:      stopLossPrice,
		Tif:           "GTC",
		Transmit:      true,
	}

	return parent, takeProfit, stopLoss
}

// BracketStopLimit creates a bracket with a stop-limit entry,
// useful for breakout strategies.
//
//	parent, tp, sl := order.BracketStopLimit(
//	    nextID, "BUY", 100,
//	    155.00, 154.50,  // stop trigger, limit price
//	    165.00, 145.00,  // take profit, stop loss
//	)
func BracketStopLimit(parentOrderID int, action string, quantity float64,
	stopPrice, lmtPrice, takeProfitPrice, stopLossPrice float64) (parent, takeProfit, stopLoss Order) {

	reverseAction := "SELL"
	if action == "SELL" {
		reverseAction = "BUY"
	}

	parent = Order{
		OrderID:       parentOrderID,
		Action:        action,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP LMT",
		AuxPrice:      stopPrice,
		LmtPrice:      lmtPrice,
		Tif:           "GTC",
		Transmit:      false,
	}

	takeProfit = Order{
		OrderID:       parentOrderID + 1,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "LMT",
		LmtPrice:      takeProfitPrice,
		Tif:           "GTC",
		Transmit:      false,
	}

	stopLoss = Order{
		OrderID:       parentOrderID + 2,
		ParentID:      parentOrderID,
		Action:        reverseAction,
		TotalQuantity: decimal.New(quantity),
		OrderType:     "STP",
		AuxPrice:      stopLossPrice,
		Tif:           "GTC",
		Transmit:      true,
	}

	return parent, takeProfit, stopLoss
}
