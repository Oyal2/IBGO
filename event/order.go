package event

import "time"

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
	Filled        float64
	Remaining     float64
	AvgFillPrice  float64
	LastFillPrice float64
	WhyHeld       string
	Timestamp     time.Time
	Done          bool // True on openOrderEnd message (end of ReqOpenOrders batch).
}
