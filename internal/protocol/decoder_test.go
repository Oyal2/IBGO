package protocol

import (
	"math"
	"testing"
)

func TestDecoder_Int(t *testing.T) {
	d := NewDecoder([]byte("42\x00"))
	if got := d.Int(); got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestDecoder_IntNegative(t *testing.T) {
	d := NewDecoder([]byte("-1\x00"))
	if got := d.Int(); got != -1 {
		t.Errorf("got %d, want -1", got)
	}
}

func TestDecoder_IntEmpty(t *testing.T) {
	d := NewDecoder([]byte("\x00"))
	if got := d.Int(); got != 0 {
		t.Errorf("empty field: got %d, want 0", got)
	}
}

func TestDecoder_IntInvalid(t *testing.T) {
	d := NewDecoder([]byte("abc\x00"))
	if got := d.Int(); got != 0 {
		t.Errorf("invalid field: got %d, want 0", got)
	}
}

func TestDecoder_Int64(t *testing.T) {
	d := NewDecoder([]byte("1705329600\x00"))
	if got := d.Int64(); got != 1705329600 {
		t.Errorf("got %d, want 1705329600", got)
	}
}

func TestDecoder_Float(t *testing.T) {
	d := NewDecoder([]byte("185.5\x00"))
	if got := d.Float(); got != 185.5 {
		t.Errorf("got %f, want 185.5", got)
	}
}

func TestDecoder_FloatEmpty(t *testing.T) {
	d := NewDecoder([]byte("\x00"))
	got := d.Float()
	if got != math.MaxFloat64 {
		t.Errorf("empty field: got %f, want MaxFloat64", got)
	}
}

func TestDecoder_FloatInvalid(t *testing.T) {
	d := NewDecoder([]byte("notanumber\x00"))
	got := d.Float()
	if got != math.MaxFloat64 {
		t.Errorf("invalid field: got %f, want MaxFloat64", got)
	}
}

func TestDecoder_String(t *testing.T) {
	d := NewDecoder([]byte("AAPL\x00"))
	if got := d.String(); got != "AAPL" {
		t.Errorf("got %q, want %q", got, "AAPL")
	}
}

func TestDecoder_StringEmpty(t *testing.T) {
	d := NewDecoder([]byte("\x00"))
	if got := d.String(); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestDecoder_Bool(t *testing.T) {
	d := NewDecoder([]byte("1\x000\x00"))

	if got := d.Bool(); !got {
		t.Error("first field: got false, want true")
	}
	if got := d.Bool(); got {
		t.Error("second field: got true, want false")
	}
}

func TestDecoder_MultipleFields(t *testing.T) {
	// Simulate a TickPrice message: msgType=1, version=6, reqID=100, tickType=4, price=185.5, size=300
	data := []byte("1\x006\x00100\x004\x00185.5\x00300\x00")
	d := NewDecoder(data)

	msgType := d.Int()
	version := d.Int()
	reqID := d.Int()
	tickType := d.Int()
	price := d.Float()
	size := d.Float()

	if msgType != 1 {
		t.Errorf("msgType = %d, want 1", msgType)
	}
	if version != 6 {
		t.Errorf("version = %d, want 6", version)
	}
	if reqID != 100 {
		t.Errorf("reqID = %d, want 100", reqID)
	}
	if tickType != 4 {
		t.Errorf("tickType = %d, want 4", tickType)
	}
	if price != 185.5 {
		t.Errorf("price = %f, want 185.5", price)
	}
	if size != 300 {
		t.Errorf("size = %f, want 300", size)
	}
}

func TestDecoder_Skip(t *testing.T) {
	d := NewDecoder([]byte("aaa\x00bbb\x00ccc\x00ddd\x00"))
	d.Skip(2)
	if got := d.String(); got != "ccc" {
		t.Errorf("after Skip(2): got %q, want %q", got, "ccc")
	}
}

func TestDecoder_Remaining(t *testing.T) {
	d := NewDecoder([]byte("a\x00b\x00c\x00"))

	// "a\x00b\x00c\x00" splits into ["a", "b", "c", ""] = 4 fields.
	initial := d.Remaining()
	_ = d.String()
	after := d.Remaining()

	if initial != 4 {
		t.Errorf("initial remaining = %d, want 4", initial)
	}
	if after != 3 {
		t.Errorf("after one read remaining = %d, want 3", after)
	}
}

func TestDecoder_Peek(t *testing.T) {
	d := NewDecoder([]byte("hello\x00world\x00"))

	if got := d.Peek(); got != "hello" {
		t.Errorf("peek = %q, want %q", got, "hello")
	}
	// Peek should not advance.
	if got := d.Peek(); got != "hello" {
		t.Errorf("second peek = %q, want %q", got, "hello")
	}

	_ = d.String()
	// Read should advance.
	if got := d.Peek(); got != "world" {
		t.Errorf("peek after read = %q, want %q", got, "world")
	}
}

func TestDecoder_Pos(t *testing.T) {
	d := NewDecoder([]byte("a\x00b\x00c\x00"))

	if got := d.Pos(); got != 0 {
		t.Errorf("initial pos = %d, want 0", got)
	}
	_ = d.String()
	if got := d.Pos(); got != 1 {
		t.Errorf("after one read pos = %d, want 1", got)
	}
}

func TestDecoder_ReadPastEnd(t *testing.T) {
	d := NewDecoder([]byte("only\x00"))

	_ = d.String()
	_ = d.String()

	// Should return zero values, not panic.
	if got := d.String(); got != "" {
		t.Errorf("past end string = %q, want empty", got)
	}
	if got := d.Int(); got != 0 {
		t.Errorf("past end int = %d, want 0", got)
	}
	if got := d.Float(); got != math.MaxFloat64 {
		t.Errorf("past end float = %f, want MaxFloat64", got)
	}
}

func TestDecoder_EmptyPayload(t *testing.T) {
	d := NewDecoder([]byte{})

	if got := d.String(); got != "" {
		t.Errorf("empty payload string = %q, want empty", got)
	}
	if got := d.Int(); got != 0 {
		t.Errorf("empty payload int = %d, want 0", got)
	}
}

func TestEncoderDecoder_RoundTrip(t *testing.T) {
	// Encode a message.
	e := NewEncoder()
	e.Int(1)         // msgType
	e.Int(6)         // version
	e.Int(100)       // reqID
	e.String("AAPL") // symbol
	e.Float(185.50)  // price
	e.Bool(true)     // flag

	// Decode the same bytes.
	d := NewDecoder(e.Bytes())

	if got := d.Int(); got != 1 {
		t.Errorf("msgType = %d, want 1", got)
	}
	if got := d.Int(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
	if got := d.Int(); got != 100 {
		t.Errorf("reqID = %d, want 100", got)
	}
	if got := d.String(); got != "AAPL" {
		t.Errorf("symbol = %q, want %q", got, "AAPL")
	}
	if got := d.Float(); got != 185.5 {
		t.Errorf("price = %f, want 185.5", got)
	}
	if got := d.Bool(); !got {
		t.Error("flag = false, want true")
	}
}
