package order

// ConditionType identifies the kind of condition for a conditional order.
type ConditionType int

const (
	// ConditionTypePrice triggers on a price threshold.
	ConditionTypePrice ConditionType = 1

	// ConditionTypeTime triggers at a specific time.
	ConditionTypeTime ConditionType = 3

	// ConditionTypeMargin triggers based on cushion percentage.
	ConditionTypeMargin ConditionType = 4

	// ConditionTypeExecution triggers after an execution event.
	ConditionTypeExecution ConditionType = 5

	// ConditionTypeVolume triggers on a volume threshold.
	ConditionTypeVolume ConditionType = 6

	// ConditionTypePercentChange triggers on a percentage price change.
	ConditionTypePercentChange ConditionType = 7
)

// String returns a human-readable name for the condition type.
func (ct ConditionType) String() string {
	switch ct {
	case ConditionTypePrice:
		return "Price"
	case ConditionTypeTime:
		return "Time"
	case ConditionTypeMargin:
		return "Margin"
	case ConditionTypeExecution:
		return "Execution"
	case ConditionTypeVolume:
		return "Volume"
	case ConditionTypePercentChange:
		return "PercentChange"
	default:
		return "Unknown"
	}
}

// Conjunction specifies how multiple conditions are combined.
type Conjunction string

const (
	// ConjunctionAnd requires all conditions to be true.
	ConjunctionAnd Conjunction = "a"

	// ConjunctionOr requires any condition to be true.
	ConjunctionOr Conjunction = "o"
)

// OrderConditioner is the interface implemented by all condition types.
// Each condition specifies a trigger that must be satisfied before
// the order is submitted to the exchange.
type OrderConditioner interface {
	// Type returns the condition type identifier.
	Type() ConditionType

	// Conjunction returns how this condition combines with others.
	Conjunction() Conjunction
}

// ---------------------------------------------------------------------------
// Price condition
// ---------------------------------------------------------------------------

// PriceCondition triggers when an instrument's price crosses a threshold.
//
//	cond := order.PriceCondition{
//	    ConID:       265598,     // AAPL
//	    Exchange:    "SMART",
//	    IsMore:      true,       // trigger when price > threshold
//	    Price:       200.00,
//	    TriggerMethod: 1,        // default
//	    Conj:        order.ConjunctionAnd,
//	}
type PriceCondition struct {
	// ConID is the contract ID of the instrument to monitor.
	ConID int

	// Exchange is the exchange for price monitoring.
	Exchange string

	// IsMore when true triggers when price > Price; when false, price < Price.
	IsMore bool

	// Price is the trigger threshold.
	Price float64

	// TriggerMethod: 1=default, 2=double bid/ask, 3=last, 4=double last,
	// 7=last or bid/ask, 8=mid-point.
	TriggerMethod int

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c PriceCondition) Type() ConditionType      { return ConditionTypePrice }
func (c PriceCondition) Conjunction() Conjunction { return c.Conj }

// ---------------------------------------------------------------------------
// Time condition
// ---------------------------------------------------------------------------

// TimeCondition triggers at or after a specified time.
//
//	cond := order.TimeCondition{
//	    Time:   "20250120 09:30:00 US/Eastern",
//	    IsMore: true,  // trigger after this time
//	    Conj:   order.ConjunctionAnd,
//	}
type TimeCondition struct {
	// Time is the trigger time in "YYYYMMDD HH:MM:SS TMZ" format.
	Time string

	// IsMore when true triggers after the time; false triggers before.
	IsMore bool

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c TimeCondition) Type() ConditionType      { return ConditionTypeTime }
func (c TimeCondition) Conjunction() Conjunction { return c.Conj }

// ---------------------------------------------------------------------------
// Margin condition
// ---------------------------------------------------------------------------

// MarginCondition triggers based on the account's margin cushion percentage.
//
//	cond := order.MarginCondition{
//	    Percent: 10,     // trigger when cushion < 10%
//	    IsMore:  false,
//	    Conj:    order.ConjunctionAnd,
//	}
type MarginCondition struct {
	// Percent is the cushion percentage threshold.
	Percent float64

	// IsMore when true triggers when cushion > Percent; false when < Percent.
	IsMore bool

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c MarginCondition) Type() ConditionType      { return ConditionTypeMargin }
func (c MarginCondition) Conjunction() Conjunction { return c.Conj }

// ---------------------------------------------------------------------------
// Execution condition
// ---------------------------------------------------------------------------

// ExecutionCondition triggers when a trade occurs on a specified instrument.
//
//	cond := order.ExecutionCondition{
//	    Symbol:   "AAPL",
//	    SecType:  "STK",
//	    Exchange: "SMART",
//	    Conj:     order.ConjunctionAnd,
//	}
type ExecutionCondition struct {
	// Symbol of the instrument whose execution triggers this condition.
	Symbol string

	// SecType is the security type to match.
	SecType string

	// Exchange is the exchange to match.
	Exchange string

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c ExecutionCondition) Type() ConditionType      { return ConditionTypeExecution }
func (c ExecutionCondition) Conjunction() Conjunction { return c.Conj }

// ---------------------------------------------------------------------------
// Volume condition
// ---------------------------------------------------------------------------

// VolumeCondition triggers when an instrument's volume crosses a threshold.
//
//	cond := order.VolumeCondition{
//	    ConID:    265598,
//	    Exchange: "SMART",
//	    IsMore:   true,
//	    Volume:   1000000,
//	    Conj:     order.ConjunctionAnd,
//	}
type VolumeCondition struct {
	// ConID is the contract ID of the instrument to monitor.
	ConID int

	// Exchange is the exchange for volume monitoring.
	Exchange string

	// IsMore when true triggers when volume > Volume; false when < Volume.
	IsMore bool

	// Volume is the trigger threshold.
	Volume int

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c VolumeCondition) Type() ConditionType      { return ConditionTypeVolume }
func (c VolumeCondition) Conjunction() Conjunction { return c.Conj }

// ---------------------------------------------------------------------------
// Percent change condition
// ---------------------------------------------------------------------------

// PercentChangeCondition triggers when an instrument's price changes
// by a specified percentage from the previous close.
//
//	cond := order.PercentChangeCondition{
//	    ConID:      265598,
//	    Exchange:   "SMART",
//	    IsMore:     true,
//	    ChangePercent: 5.0,  // trigger on 5%+ move
//	    Conj:       order.ConjunctionAnd,
//	}
type PercentChangeCondition struct {
	// ConID is the contract ID of the instrument to monitor.
	ConID int

	// Exchange is the exchange for price monitoring.
	Exchange string

	// IsMore when true triggers when change > ChangePercent; false when < ChangePercent.
	IsMore bool

	// ChangePercent is the percentage threshold.
	ChangePercent float64

	// Conj specifies how this condition combines with others.
	Conj Conjunction
}

func (c PercentChangeCondition) Type() ConditionType      { return ConditionTypePercentChange }
func (c PercentChangeCondition) Conjunction() Conjunction { return c.Conj }
