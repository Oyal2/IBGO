package event

import (
	"time"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/decimal"
	"github.com/Oyal2/IBGO/order"
)

// OrderType classifies order lifecycle events.
type OrderType int

const (
	// OrderTypeUnknown is the zero value. It should not appear in practice.
	OrderTypeUnknown OrderType = iota

	// OrderTypeSubmitted indicates the order was accepted by IB.
	OrderTypeSubmitted

	// OrderTypeFilled indicates the order was completely filled.
	OrderTypeFilled

	// OrderTypePartiallyFilled indicates a partial fill occurred.
	OrderTypePartiallyFilled

	// OrderTypeCancelled indicates the order was cancelled.
	OrderTypeCancelled

	// OrderTypeError indicates an error occurred with the order.
	OrderTypeError

	// OrderTypeOpened indicates the order was received via the openOrder callback.
	OrderTypeOpened

	// OrderTypeCompleted indicates the order was received via the
	// completedOrder callback (ReqCompletedOrders).
	OrderTypeCompleted
)

// String returns a human-readable representation of the OrderType.
func (t OrderType) String() string {
	switch t {
	case OrderTypeSubmitted:
		return "submitted"
	case OrderTypeFilled:
		return "filled"
	case OrderTypePartiallyFilled:
		return "partially_filled"
	case OrderTypeCancelled:
		return "cancelled"
	case OrderTypeError:
		return "error"
	case OrderTypeOpened:
		return "opened"
	case OrderTypeCompleted:
		return "completed"
	default:
		return "unknown"
	}
}

// Order represents an order status update or open order notification.
type Order struct {
	Type          OrderType
	OrderID       int
	ClientID      int
	PermID        int
	Status        string
	Filled        decimal.Decimal
	Remaining     decimal.Decimal
	AvgFillPrice  float64
	LastFillPrice float64
	WhyHeld       string
	Timestamp     time.Time
	Done          bool // True on openOrderEnd message (end of ReqOpenOrders batch).

	// Contract, Order, and State carry the full order details on
	// OrderTypeOpened events (the openOrder callback). They are nil on
	// plain status updates, which only populate the flat fields above.
	Contract *contract.Contract
	Order    *order.Order
	State    *order.OrderState
}
