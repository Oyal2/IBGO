package order

import "testing"

// ---------------------------------------------------------------------------
// Order struct — zero value and field access
// ---------------------------------------------------------------------------

func TestOrder_ZeroValue(t *testing.T) {
	var o Order

	if o.Action != "" {
		t.Errorf("zero Action = %q, want empty", o.Action)
	}
	if o.TotalQuantity != "" {
		t.Errorf("zero TotalQuantity = %s, want empty", o.TotalQuantity)
	}
	if o.OrderType != "" {
		t.Errorf("zero OrderType = %q, want empty", o.OrderType)
	}
	if o.Transmit {
		t.Error("zero Transmit = true, want false")
	}
	if o.OutsideRTH {
		t.Error("zero OutsideRTH = true, want false")
	}
	if o.ParentID != 0 {
		t.Errorf("zero ParentID = %d, want 0", o.ParentID)
	}
	if o.Conditions != nil {
		t.Error("zero Conditions should be nil")
	}
}

func TestOrder_LiteralConstruction(t *testing.T) {
	o := Order{
		Action:        "BUY",
		TotalQuantity: "100",
		OrderType:     "REL",
		AuxPrice:      0.05,
		Transmit:      true,
		OutsideRTH:    true,
	}

	assertEqual(t, "Action", o.Action, "BUY")
	assertFloat(t, "TotalQuantity", o.TotalQuantity.Float64(), 100)
	assertEqual(t, "OrderType", o.OrderType, "REL")
	assertFloat(t, "AuxPrice", o.AuxPrice, 0.05)
	if !o.Transmit {
		t.Error("Transmit = false, want true")
	}
	if !o.OutsideRTH {
		t.Error("OutsideRTH = false, want true")
	}
}

// ---------------------------------------------------------------------------
// TagValue
// ---------------------------------------------------------------------------

func TestTagValue(t *testing.T) {
	tv := TagValue{Tag: "adaptivePriority", Value: "Normal"}

	assertEqual(t, "Tag", tv.Tag, "adaptivePriority")
	assertEqual(t, "Value", tv.Value, "Normal")
}

// ---------------------------------------------------------------------------
// State — ParseState
// ---------------------------------------------------------------------------

func TestParseState(t *testing.T) {
	tests := []struct {
		input string
		want  State
	}{
		{"PendingSubmit", StatePendingSubmit},
		{"PendingCancel", StatePendingCancel},
		{"PreSubmitted", StatePreSubmitted},
		{"Submitted", StateSubmitted},
		{"Filled", StateFilled},
		{"Cancelled", StateCancelled},
		{"Inactive", StateInactive},
		{"ApiPending", StateApiPending},
		{"ApiCancelled", StateApiCancelled},
		{"", StateUnknown},
		{"garbage", StateUnknown},
		{"filled", StateUnknown}, // Case-sensitive.
	}

	for _, tt := range tests {
		got := ParseState(tt.input)
		if got != tt.want {
			t.Errorf("ParseState(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// State — String()
// ---------------------------------------------------------------------------

func TestState_String(t *testing.T) {
	tests := []struct {
		state State
		want  string
	}{
		{StatePendingSubmit, "PendingSubmit"},
		{StatePendingCancel, "PendingCancel"},
		{StatePreSubmitted, "PreSubmitted"},
		{StateSubmitted, "Submitted"},
		{StateFilled, "Filled"},
		{StateCancelled, "Cancelled"},
		{StateInactive, "Inactive"},
		{StateApiPending, "ApiPending"},
		{StateApiCancelled, "ApiCancelled"},
		{StateUnknown, "Unknown"},
		{State(99), "Unknown"},
	}

	for _, tt := range tests {
		got := tt.state.String()
		if got != tt.want {
			t.Errorf("State(%d).String() = %q, want %q", tt.state, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// State — roundtrip ParseState → String
// ---------------------------------------------------------------------------

func TestState_Roundtrip(t *testing.T) {
	statuses := []string{
		"PendingSubmit", "PendingCancel", "PreSubmitted", "Submitted",
		"Filled", "Cancelled", "Inactive", "ApiPending", "ApiCancelled",
	}

	for _, s := range statuses {
		state := ParseState(s)
		got := state.String()
		if got != s {
			t.Errorf("roundtrip %q: ParseState → String = %q", s, got)
		}
	}
}

// ---------------------------------------------------------------------------
// State — IsActive
// ---------------------------------------------------------------------------

func TestState_IsActive(t *testing.T) {
	active := []State{
		StatePendingSubmit, StatePendingCancel,
		StatePreSubmitted, StateSubmitted, StateApiPending,
	}
	for _, s := range active {
		if !s.IsActive() {
			t.Errorf("%v.IsActive() = false, want true", s)
		}
	}

	notActive := []State{
		StateFilled, StateCancelled, StateInactive,
		StateApiCancelled, StateUnknown,
	}
	for _, s := range notActive {
		if s.IsActive() {
			t.Errorf("%v.IsActive() = true, want false", s)
		}
	}
}

// ---------------------------------------------------------------------------
// State — IsTerminal
// ---------------------------------------------------------------------------

func TestState_IsTerminal(t *testing.T) {
	terminal := []State{
		StateFilled, StateCancelled, StateInactive, StateApiCancelled,
	}
	for _, s := range terminal {
		if !s.IsTerminal() {
			t.Errorf("%v.IsTerminal() = false, want true", s)
		}
	}

	notTerminal := []State{
		StatePendingSubmit, StatePendingCancel, StatePreSubmitted,
		StateSubmitted, StateApiPending, StateUnknown,
	}
	for _, s := range notTerminal {
		if s.IsTerminal() {
			t.Errorf("%v.IsTerminal() = true, want false", s)
		}
	}
}

// ---------------------------------------------------------------------------
// State — IsFilled / IsCancelled
// ---------------------------------------------------------------------------

func TestState_IsFilled(t *testing.T) {
	if !StateFilled.IsFilled() {
		t.Error("StateFilled.IsFilled() = false")
	}
	if StateSubmitted.IsFilled() {
		t.Error("StateSubmitted.IsFilled() = true")
	}
}

func TestState_IsCancelled(t *testing.T) {
	if !StateCancelled.IsCancelled() {
		t.Error("StateCancelled.IsCancelled() = false")
	}
	if !StateApiCancelled.IsCancelled() {
		t.Error("StateApiCancelled.IsCancelled() = false")
	}
	if StateFilled.IsCancelled() {
		t.Error("StateFilled.IsCancelled() = true")
	}
}

// ---------------------------------------------------------------------------
// State — IsActive and IsTerminal are mutually exclusive
// ---------------------------------------------------------------------------

func TestState_ActiveTerminalExclusive(t *testing.T) {
	all := []State{
		StatePendingSubmit, StatePendingCancel, StatePreSubmitted,
		StateSubmitted, StateFilled, StateCancelled, StateInactive,
		StateApiPending, StateApiCancelled,
	}

	for _, s := range all {
		if s.IsActive() && s.IsTerminal() {
			t.Errorf("%v is both active and terminal", s)
		}
	}
}

// ---------------------------------------------------------------------------
// Condition types — interface compliance and basics
// ---------------------------------------------------------------------------

func TestConditionType_String(t *testing.T) {
	tests := []struct {
		ct   ConditionType
		want string
	}{
		{ConditionTypePrice, "Price"},
		{ConditionTypeTime, "Time"},
		{ConditionTypeMargin, "Margin"},
		{ConditionTypeExecution, "Execution"},
		{ConditionTypeVolume, "Volume"},
		{ConditionTypePercentChange, "PercentChange"},
		{ConditionType(99), "Unknown"},
	}

	for _, tt := range tests {
		got := tt.ct.String()
		if got != tt.want {
			t.Errorf("ConditionType(%d).String() = %q, want %q", tt.ct, got, tt.want)
		}
	}
}

func TestPriceCondition_Interface(t *testing.T) {
	var c OrderConditioner = PriceCondition{
		ConID: 265598, Exchange: "SMART",
		IsMore: true, Price: 200.00, Conj: ConjunctionAnd,
	}

	if c.Type() != ConditionTypePrice {
		t.Errorf("Type() = %v, want Price", c.Type())
	}
	if c.Conjunction() != ConjunctionAnd {
		t.Errorf("Conjunction() = %v, want And", c.Conjunction())
	}
}

func TestTimeCondition_Interface(t *testing.T) {
	var c OrderConditioner = TimeCondition{
		Time:   "20250120 09:30:00 US/Eastern",
		IsMore: true, Conj: ConjunctionOr,
	}

	if c.Type() != ConditionTypeTime {
		t.Errorf("Type() = %v, want Time", c.Type())
	}
	if c.Conjunction() != ConjunctionOr {
		t.Errorf("Conjunction() = %v, want Or", c.Conjunction())
	}
}

func TestVolumeCondition_Interface(t *testing.T) {
	var c OrderConditioner = VolumeCondition{
		ConID: 265598, Exchange: "SMART",
		IsMore: true, Volume: 1000000, Conj: ConjunctionAnd,
	}

	if c.Type() != ConditionTypeVolume {
		t.Errorf("Type() = %v, want Volume", c.Type())
	}
}

func TestPercentChangeCondition_Interface(t *testing.T) {
	var c OrderConditioner = PercentChangeCondition{
		ConID: 265598, Exchange: "SMART",
		IsMore: true, ChangePercent: 5.0, Conj: ConjunctionAnd,
	}

	if c.Type() != ConditionTypePercentChange {
		t.Errorf("Type() = %v, want PercentChange", c.Type())
	}
}

func TestMarginCondition_Interface(t *testing.T) {
	var c OrderConditioner = MarginCondition{
		Percent: 10, IsMore: false, Conj: ConjunctionAnd,
	}

	if c.Type() != ConditionTypeMargin {
		t.Errorf("Type() = %v, want Margin", c.Type())
	}
}

func TestExecutionCondition_Interface(t *testing.T) {
	var c OrderConditioner = ExecutionCondition{
		Symbol: "AAPL", SecType: "STK", Exchange: "SMART",
		Conj: ConjunctionAnd,
	}

	if c.Type() != ConditionTypeExecution {
		t.Errorf("Type() = %v, want Execution", c.Type())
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

func assertFloat(t *testing.T, field string, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %f, want %f", field, got, want)
	}
}

func assertInt(t *testing.T, field string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", field, got, want)
	}
}

func assertBool(t *testing.T, field string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}
