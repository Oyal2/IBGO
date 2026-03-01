package protocol

import (
	"bytes"
	"math"
	"strconv"
)

// FieldDecoder reads typed fields from an incoming TWS message.
// Messages are NUL-delimited byte sequences.
//
// Usage:
//
//	d := NewDecoder(data)
//	msgType := d.Int()
//	version := d.Int()
//	reqID := d.Int()
//	price := d.Float()
type FieldDecoder struct {
	fields []string
	pos    int
}

// NewDecoder creates a FieldDecoder from a raw message payload.
// The payload is split on NUL bytes into individual fields.
func NewDecoder(data []byte) *FieldDecoder {
	raw := bytes.Split(data, []byte{NUL})
	fields := make([]string, 0, len(raw))
	for _, f := range raw {
		fields = append(fields, string(f))
	}
	return &FieldDecoder{fields: fields}
}

// String reads and returns the next field as a string.
// Returns empty string if no more fields are available.
func (d *FieldDecoder) String() string {
	if d.pos >= len(d.fields) {
		return ""
	}
	v := d.fields[d.pos]
	d.pos++
	return v
}

// Int reads and returns the next field as an int.
// Returns 0 if the field is empty or not a valid integer.
func (d *FieldDecoder) Int() int {
	s := d.String()
	if s == "" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

// Int64 reads and returns the next field as an int64.
func (d *FieldDecoder) Int64() int64 {
	s := d.String()
	if s == "" {
		return 0
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// Float reads and returns the next field as a float64.
// Returns math.MaxFloat64 if the field is empty (IB's "no value" sentinel).
func (d *FieldDecoder) Float() float64 {
	s := d.String()
	if s == "" {
		return math.MaxFloat64
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.MaxFloat64
	}
	return v
}

// Bool reads and returns the next field as a boolean.
// Returns true for any non-zero integer value.
func (d *FieldDecoder) Bool() bool {
	return d.Int() != 0
}

// Skip advances the position by n fields without reading them.
func (d *FieldDecoder) Skip(n int) {
	d.pos += n
}

// Remaining returns how many fields remain unread.
func (d *FieldDecoder) Remaining() int {
	r := len(d.fields) - d.pos
	if r < 0 {
		return 0
	}
	return r
}

// Peek returns the next field without advancing the position.
func (d *FieldDecoder) Peek() string {
	if d.pos >= len(d.fields) {
		return ""
	}
	return d.fields[d.pos]
}

// Pos returns the current read position.
func (d *FieldDecoder) Pos() int {
	return d.pos
}
