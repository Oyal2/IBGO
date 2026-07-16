// Package decimal provides a lossless representation for IB's Decimal
// wire values (sizes, quantities, volumes).
//
// IB transmits Decimal fields as plain decimal strings; the official
// clients parse them into arbitrary-precision types (Python
// decimal.Decimal, Java BigDecimal, C# decimal) because float64 cannot
// represent values like fractional-share quantities exactly. This
// package keeps the exact wire string and converts on demand, staying
// dependency-free.
//
// The zero value ("") is Unset, matching the empty wire field IB uses
// for UNSET_DECIMAL.
package decimal

import (
	"math"
	"math/big"
	"strconv"
)

// Decimal is an exact decimal value carried as its wire string.
// It is comparable with == against other Decimals produced from the
// same canonical wire form; use Cmp for numeric comparison.
type Decimal string

// Unset is the "no value" sentinel (empty wire field, UNSET_DECIMAL).
const Unset Decimal = ""

// New converts a float64 to a Decimal using the shortest exact
// representation. math.MaxFloat64 (the library's float unset sentinel)
// converts to Unset.
func New(f float64) Decimal {
	if f == math.MaxFloat64 || math.IsNaN(f) || math.IsInf(f, 0) {
		return Unset
	}
	return Decimal(strconv.FormatFloat(f, 'f', -1, 64))
}

// Parse validates s as a decimal number and returns it as a Decimal.
// An empty string parses to Unset.
func Parse(s string) (Decimal, error) {
	if s == "" {
		return Unset, nil
	}
	if _, err := strconv.ParseFloat(s, 64); err != nil {
		return Unset, err
	}
	return Decimal(s), nil
}

// IsUnset reports whether d carries no value.
func (d Decimal) IsUnset() bool {
	return d == Unset
}

// Float64 converts to float64 for arithmetic. Unset and unparseable
// values convert to 0 — check IsUnset when the distinction matters.
// The conversion may round values that exceed float64 precision.
func (d Decimal) Float64() float64 {
	if d == Unset {
		return 0
	}
	f, err := strconv.ParseFloat(string(d), 64)
	if err != nil {
		return 0
	}
	return f
}

// Rat converts to an exact big.Rat. Returns nil for Unset or
// unparseable values.
func (d Decimal) Rat() *big.Rat {
	if d == Unset {
		return nil
	}
	r, ok := new(big.Rat).SetString(string(d))
	if !ok {
		return nil
	}
	return r
}

// Cmp compares d and other numerically: -1 if d < other, 0 if equal,
// +1 if d > other. Unset compares below every set value and equal to
// another Unset.
func (d Decimal) Cmp(other Decimal) int {
	switch {
	case d == Unset && other == Unset:
		return 0
	case d == Unset:
		return -1
	case other == Unset:
		return 1
	}

	dr, or := d.Rat(), other.Rat()
	if dr == nil || or == nil {
		// Fall back to float comparison for unparseable input.
		df, of := d.Float64(), other.Float64()
		switch {
		case df < of:
			return -1
		case df > of:
			return 1
		default:
			return 0
		}
	}
	return dr.Cmp(or)
}

// IsZero reports whether d is a set value equal to zero.
func (d Decimal) IsZero() bool {
	if d == Unset {
		return false
	}
	r := d.Rat()
	return r != nil && r.Sign() == 0
}

// String returns the wire representation; Unset renders as "".
func (d Decimal) String() string {
	return string(d)
}
