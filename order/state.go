package order

// State represents the lifecycle state of an order as reported by IB.
// This type provides a typed alternative to comparing raw status strings.
type State int

const (
	// StateUnknown is the zero value for unrecognized status strings.
	StateUnknown State = iota

	// StatePendingSubmit indicates the order has been sent to IB but
	// not yet acknowledged.
	StatePendingSubmit

	// StatePendingCancel indicates a cancellation has been requested
	// but not yet confirmed.
	StatePendingCancel

	// StatePreSubmitted indicates the order has been accepted by IB
	// but not yet sent to the exchange (e.g., waiting for parent fill).
	StatePreSubmitted

	// StateSubmitted indicates the order is live on the exchange.
	StateSubmitted

	// StateFilled indicates the order has been completely filled.
	StateFilled

	// StateCancelled indicates the order has been cancelled.
	StateCancelled

	// StateInactive indicates the order has been rejected by IB or
	// the exchange, or a conditional order whose conditions are not met.
	StateInactive

	// StateApiPending indicates the order is pending API acknowledgement.
	StateApiPending

	// StateApiCancelled indicates the order was cancelled via the API.
	StateApiCancelled
)

// String returns a human-readable representation of the order state.
func (s State) String() string {
	switch s {
	case StatePendingSubmit:
		return "PendingSubmit"
	case StatePendingCancel:
		return "PendingCancel"
	case StatePreSubmitted:
		return "PreSubmitted"
	case StateSubmitted:
		return "Submitted"
	case StateFilled:
		return "Filled"
	case StateCancelled:
		return "Cancelled"
	case StateInactive:
		return "Inactive"
	case StateApiPending:
		return "ApiPending"
	case StateApiCancelled:
		return "ApiCancelled"
	default:
		return "Unknown"
	}
}

// ParseState converts an IB status string to a typed State.
// Returns StateUnknown for unrecognized strings.
func ParseState(status string) State {
	switch status {
	case "PendingSubmit":
		return StatePendingSubmit
	case "PendingCancel":
		return StatePendingCancel
	case "PreSubmitted":
		return StatePreSubmitted
	case "Submitted":
		return StateSubmitted
	case "Filled":
		return StateFilled
	case "Cancelled":
		return StateCancelled
	case "Inactive":
		return StateInactive
	case "ApiPending":
		return StateApiPending
	case "ApiCancelled":
		return StateApiCancelled
	default:
		return StateUnknown
	}
}

// IsActive returns true if the order is in a state where it could
// still be filled or is pending action.
func (s State) IsActive() bool {
	switch s {
	case StatePendingSubmit, StatePendingCancel, StatePreSubmitted,
		StateSubmitted, StateApiPending:
		return true
	default:
		return false
	}
}

// IsTerminal returns true if the order is in a final state and
// will not receive further updates.
func (s State) IsTerminal() bool {
	switch s {
	case StateFilled, StateCancelled, StateInactive, StateApiCancelled:
		return true
	default:
		return false
	}
}

// IsFilled returns true if the order has been completely filled.
func (s State) IsFilled() bool {
	return s == StateFilled
}

// IsCancelled returns true if the order has been cancelled by
// any means.
func (s State) IsCancelled() bool {
	return s == StateCancelled || s == StateApiCancelled
}
