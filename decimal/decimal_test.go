package decimal

import (
	"math"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		in   float64
		want Decimal
	}{
		{100, "100"},
		{0, "0"},
		{0.5, "0.5"},
		{123.45, "123.45"},
		{math.MaxFloat64, Unset},
		{math.NaN(), Unset},
		{math.Inf(1), Unset},
	}
	for _, tt := range tests {
		if got := New(tt.in); got != tt.want {
			t.Errorf("New(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFloat64(t *testing.T) {
	if got := Decimal("123.45").Float64(); got != 123.45 {
		t.Errorf("Float64() = %v, want 123.45", got)
	}
	if got := Unset.Float64(); got != 0 {
		t.Errorf("Unset.Float64() = %v, want 0", got)
	}
	if got := Decimal("garbage").Float64(); got != 0 {
		t.Errorf("garbage Float64() = %v, want 0", got)
	}
}

func TestLosslessBeyondFloat64(t *testing.T) {
	// A quantity float64 cannot represent exactly stays exact as Decimal.
	const wire = "0.123456789012345678901234567890"
	d := Decimal(wire)
	if d.String() != wire {
		t.Errorf("String() = %q, want %q", d.String(), wire)
	}
	r := d.Rat()
	if r == nil {
		t.Fatal("Rat() = nil")
	}
	if s := r.FloatString(30); s != "0.123456789012345678901234567890" {
		t.Errorf("Rat().FloatString(30) = %q", s)
	}
}

func TestCmp(t *testing.T) {
	tests := []struct {
		a, b Decimal
		want int
	}{
		{"1", "2", -1},
		{"2", "1", 1},
		{"1.50", "1.5", 0},
		{"0.1", "0.10000000000000000001", -1}, // beyond float64 precision
		{Unset, "0", -1},
		{"0", Unset, 1},
		{Unset, Unset, 0},
	}
	for _, tt := range tests {
		if got := tt.a.Cmp(tt.b); got != tt.want {
			t.Errorf("Cmp(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestIsZeroAndUnset(t *testing.T) {
	if !Decimal("0").IsZero() || !Decimal("0.00").IsZero() {
		t.Error("zero values not detected")
	}
	if Decimal("0.0001").IsZero() {
		t.Error("nonzero detected as zero")
	}
	if Unset.IsZero() {
		t.Error("Unset must not be zero")
	}
	if !Unset.IsUnset() || Decimal("0").IsUnset() {
		t.Error("IsUnset misbehaves")
	}
}

func TestParse(t *testing.T) {
	if d, err := Parse("100.5"); err != nil || d != "100.5" {
		t.Errorf("Parse(100.5) = %q, %v", d, err)
	}
	if d, err := Parse(""); err != nil || d != Unset {
		t.Errorf("Parse(\"\") = %q, %v", d, err)
	}
	if _, err := Parse("abc"); err == nil {
		t.Error("Parse(abc) should fail")
	}
}
