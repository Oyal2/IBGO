package protocol

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestEncoder_Int(t *testing.T) {
	e := NewEncoder()
	e.Int(42)

	got := string(e.Bytes())
	want := "42\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_IntNegative(t *testing.T) {
	e := NewEncoder()
	e.Int(-1)

	got := string(e.Bytes())
	want := "-1\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_Int64(t *testing.T) {
	e := NewEncoder()
	e.Int64(1705329600)

	got := string(e.Bytes())
	want := "1705329600\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_Float(t *testing.T) {
	e := NewEncoder()
	e.Float(185.50)

	got := string(e.Bytes())
	want := "185.5\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_FloatNaN(t *testing.T) {
	e := NewEncoder()
	e.Float(math.NaN())

	got := string(e.Bytes())
	want := "\x00" // Empty field for NaN.
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_FloatInf(t *testing.T) {
	e := NewEncoder()
	e.Float(math.Inf(1))

	got := string(e.Bytes())
	want := "\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_OptFloat(t *testing.T) {
	e := NewEncoder()
	e.OptFloat(100.25)

	got := string(e.Bytes())
	want := "100.25\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_OptFloatMaxSentinel(t *testing.T) {
	e := NewEncoder()
	e.OptFloat(math.MaxFloat64)

	got := string(e.Bytes())
	want := "\x00" // Empty field for sentinel.
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_String(t *testing.T) {
	e := NewEncoder()
	e.String("AAPL")

	got := string(e.Bytes())
	want := "AAPL\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_StringEmpty(t *testing.T) {
	e := NewEncoder()
	e.String("")

	got := string(e.Bytes())
	want := "\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_Bool(t *testing.T) {
	e := NewEncoder()
	e.Bool(true)
	e.Bool(false)

	got := string(e.Bytes())
	want := "1\x000\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_MultipleFields(t *testing.T) {
	e := NewEncoder()
	e.Int(1)
	e.Int(11)
	e.Int(100)
	e.String("AAPL")
	e.String("STK")

	got := string(e.Bytes())
	want := "1\x0011\x00100\x00AAPL\x00STK\x00"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoder_Frame(t *testing.T) {
	e := NewEncoder()
	e.Int(49)
	e.Int(1)

	frame := e.Frame()

	// First 4 bytes = big-endian payload length.
	payloadLen := binary.BigEndian.Uint32(frame[:4])
	payload := frame[4:]

	if int(payloadLen) != len(payload) {
		t.Errorf("length header = %d, actual payload = %d", payloadLen, len(payload))
	}

	if string(payload) != "49\x001\x00" {
		t.Errorf("payload = %q, want %q", payload, "49\x001\x00")
	}
}

func TestEncoder_Len(t *testing.T) {
	e := NewEncoder()
	if e.Len() != 0 {
		t.Errorf("empty encoder len = %d, want 0", e.Len())
	}

	e.String("test")
	if e.Len() != 5 { // "test" + NUL
		t.Errorf("after String(\"test\") len = %d, want 5", e.Len())
	}
}

func TestEncoder_Reset(t *testing.T) {
	e := NewEncoder()
	e.Int(42)
	e.Reset()

	if e.Len() != 0 {
		t.Errorf("after Reset() len = %d, want 0", e.Len())
	}

	// Should be reusable.
	e.Int(99)
	got := string(e.Bytes())
	want := "99\x00"
	if got != want {
		t.Errorf("after Reset+reuse: got %q, want %q", got, want)
	}
}
