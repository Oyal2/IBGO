package protocol

type Encoder interface {
	// Int appends an integer field.
	Int(v int)

	// Int64 appends a 64-bit integer field.
	Int64(v int64)

	// Float appends a float64 field. NaN and Inf are encoded as empty.
	Float(v float64)

	// OptFloat appends a float64 field, encoding MaxFloat64 as empty.
	// IB uses MaxFloat64 as a sentinel for "no value."
	OptFloat(v float64)

	// String appends a string field.
	String(v string)

	// Bool appends a boolean field (1 or 0).
	Bool(v bool)

	// Bytes returns the raw message payload (without length prefix).
	Bytes() []byte

	// Frame returns the complete wire message: [4-byte big-endian length][payload].
	// This is the format expected by IB Gateway/TWS for all messages after
	// the initial handshake.
	Frame() []byte

	// Len returns the current payload length in bytes.
	Len() int

	// Reset clears the encoder for reuse.
	Reset()
}
