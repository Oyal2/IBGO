package dispatcher

import (
	"fmt"
	"strings"
	"time"

	// Embed the IANA timezone database. IB reports execution times with a
	// zone name ("US/Eastern"), and Windows ships no system zoneinfo, so
	// without this LoadLocation fails there and every fill would be off by
	// the UTC offset. ~450KB of binary for correct trade timestamps.
	_ "time/tzdata"
)

// execTimeLayouts are the date-time layouts IB has used for execution times,
// most common first. The protobuf tier (server >= 201) sends a space
// separator; older text-tier builds used a hyphen, and some versions pad with
// two spaces.
var execTimeLayouts = []string{
	"20060102 15:04:05",
	"20060102-15:04:05",
	"2006-01-02 15:04:05",
}

// parseExecTime parses an IB execution timestamp such as
// "20260720 00:42:48 US/Eastern".
//
// It returns the best timestamp it can produce along with an error describing
// anything that went wrong, and callers should prefer the returned time over
// discarding it: a timestamp off by a UTC offset is a minor problem, whereas
// the zero time is year 1 and silently breaks any date comparison downstream
// (a 30-day wash-sale window, for instance, excludes it rather than matching).
func parseExecTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty execution time")
	}

	// Split a trailing zone name off the datetime. IB appends it separated by
	// whitespace: "20260720 00:42:48 US/Eastern".
	fields := strings.Fields(s)
	var zoneName string
	if n := len(fields); n > 1 {
		last := fields[n-1]
		// A zone token contains a letter; a time or date component does not.
		if strings.ContainsAny(last, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") {
			zoneName = last
			fields = fields[:n-1]
		}
	}
	datetime := strings.Join(fields, " ")

	loc := time.UTC
	var zoneErr error
	if zoneName != "" {
		if l, err := time.LoadLocation(zoneName); err == nil {
			loc = l
		} else {
			zoneErr = fmt.Errorf("unknown timezone %q: %w", zoneName, err)
		}
	}

	for _, layout := range execTimeLayouts {
		if t, err := time.ParseInLocation(layout, datetime, loc); err == nil {
			return t, zoneErr
		}
	}

	// Last resort: IB has also sent plain epoch-second strings on some paths.
	if t, err := time.Parse(time.RFC3339, datetime); err == nil {
		return t, zoneErr
	}

	return time.Time{}, fmt.Errorf("unrecognized execution time %q", s)
}
