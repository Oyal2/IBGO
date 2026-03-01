package protocol

type Decoder interface {
	// String reads and returns the next field as a string.
	// Returns empty string if no more fields are available.
	String() string

	// Int reads and returns the next field as an int.
	// Returns 0 if the field is empty or not a valid integer.
	Int() int

	// Int64 reads and returns the next field as an int64.
	Int64() int64

	// Float reads and returns the next field as a float64.
	// Returns math.MaxFloat64 if the field is empty (IB's "no value" sentinel).
	Float() float64

	// Bool reads and returns the next field as a boolean.
	// Returns true for any non-zero integer value.
	Bool() bool

	// Skip advances the position by n fields without reading them.
	Skip(n int)

	// Remaining returns how many fields remain unread.
	Remaining() int

	// Peek returns the next field without advancing the position.
	Peek() string

	// Pos returns the current read position.
	Pos() int
}
