package protocol

import (
	"bytes"
	"encoding/binary"
	"math"
	"strconv"
)

// FieldEncoder builds an outgoing TWS message as NUL-delimited fields.
//
// Usage:
//
//	e := NewEncoder()
//	e.Int(MsgReqMktData)
//	e.Int(11)  // version
//	e.Int(reqID)
//	e.String(symbol)
//	msg := e.Frame()  // [4-byte len][payload]
type FieldEncoder struct {
	buf bytes.Buffer
}

// NewEncoder creates a new FieldEncoder.
func NewEncoder() *FieldEncoder {
	return &FieldEncoder{}
}

// Int appends an integer field.
func (e *FieldEncoder) Int(v int) {
	e.buf.WriteString(strconv.Itoa(v))
	e.buf.WriteByte(NUL)
}

// Int64 appends a 64-bit integer field.
func (e *FieldEncoder) Int64(v int64) {
	e.buf.WriteString(strconv.FormatInt(v, 10))
	e.buf.WriteByte(NUL)
}

// Float appends a float64 field. NaN and Inf are encoded as empty.
func (e *FieldEncoder) Float(v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		e.buf.WriteByte(NUL)
		return
	}
	e.buf.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	e.buf.WriteByte(NUL)
}

// OptFloat appends a float64 field, encoding MaxFloat64 as empty.
// IB uses MaxFloat64 as a sentinel for "no value."
func (e *FieldEncoder) OptFloat(v float64) {
	if v == math.MaxFloat64 {
		e.buf.WriteByte(NUL)
		return
	}
	e.Float(v)
}

// OptFloatZero appends an optional float64 field, encoding both 0 and
// MaxFloat64 as empty. IBGO's public API uses 0 to mean "not set" for
// optional prices and strikes; the official wire format encodes unset
// numerics as empty fields (UNSET_DOUBLE).
func (e *FieldEncoder) OptFloatZero(v float64) {
	if v == 0 || v == math.MaxFloat64 {
		e.buf.WriteByte(NUL)
		return
	}
	e.Float(v)
}

// String appends a string field.
func (e *FieldEncoder) String(v string) {
	e.buf.WriteString(v)
	e.buf.WriteByte(NUL)
}

// Bool appends a boolean field (1 or 0).
func (e *FieldEncoder) Bool(v bool) {
	if v {
		e.Int(1)
	} else {
		e.Int(0)
	}
}

// Bytes returns the raw message payload (without length prefix).
func (e *FieldEncoder) Bytes() []byte {
	return e.buf.Bytes()
}

// Frame returns the complete wire message: [4-byte big-endian length][payload].
// This is the format expected by IB Gateway/TWS for all messages after
// the initial handshake.
func (e *FieldEncoder) Frame() []byte {
	payload := e.buf.Bytes()
	msg := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(msg[:4], uint32(len(payload)))
	copy(msg[4:], payload)
	return msg
}

// Len returns the current payload length in bytes.
func (e *FieldEncoder) Len() int {
	return e.buf.Len()
}

// Reset clears the FieldEncoder for reuse.
func (e *FieldEncoder) Reset() {
	e.buf.Reset()
}
