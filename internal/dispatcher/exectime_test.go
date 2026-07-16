package dispatcher

import (
	"testing"
	"time"
)

// The layout that shipped originally ("20060102-15:04:05") does not match what
// TWS 223 actually sends over the protobuf tier, and the parse error was
// discarded — so every execution carried the zero time (year 1). Anything
// comparing fills against a date window then silently matched nothing.
func TestParseExecTimeRealTWSFormat(t *testing.T) {
	got, err := parseExecTime("20260720 00:42:48 US/Eastern")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.IsZero() {
		t.Fatal("parsed to the zero time — the original bug")
	}

	eastern, lerr := time.LoadLocation("US/Eastern")
	if lerr != nil {
		t.Fatalf("tzdata not embedded: %v", lerr)
	}
	want := time.Date(2026, 7, 20, 0, 42, 48, 0, eastern)
	if !got.Equal(want) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestParseExecTimeLayouts(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		want time.Time
	}{
		{"space separator with zone", "20260720 00:42:48 US/Eastern", time.Date(2026, 7, 20, 4, 42, 48, 0, time.UTC)},
		{"space separator no zone", "20260720 00:42:48", time.Date(2026, 7, 20, 0, 42, 48, 0, time.UTC)},
		{"legacy hyphen separator", "20260720-00:42:48", time.Date(2026, 7, 20, 0, 42, 48, 0, time.UTC)},
		{"UTC zone", "20260720 12:00:00 UTC", time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseExecTime(tc.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.Equal(tc.want) {
				t.Errorf("got %s (%s), want %s", got, got.UTC(), tc.want)
			}
		})
	}
}

// An unknown zone must still yield a usable timestamp. Returning the zero time
// is strictly worse than being off by a UTC offset: year 1 falls outside every
// date window a caller might test.
func TestParseExecTimeUnknownZoneStillReturnsTime(t *testing.T) {
	got, err := parseExecTime("20260720 00:42:48 Mars/Olympus")
	if err == nil {
		t.Error("expected an error describing the unknown zone")
	}
	if got.IsZero() {
		t.Fatal("must still return a usable timestamp when only the zone is bad")
	}
	if want := time.Date(2026, 7, 20, 0, 42, 48, 0, time.UTC); !got.Equal(want) {
		t.Errorf("got %s, want %s (parsed as UTC)", got, want)
	}
}

func TestParseExecTimeRejectsGarbage(t *testing.T) {
	for _, in := range []string{"", "   ", "not a timestamp"} {
		if _, err := parseExecTime(in); err == nil {
			t.Errorf("parseExecTime(%q) should have errored", in)
		}
	}
}
