package gtfs

import (
	"testing"
	"time"
)

func TestStaticClockSyntax(t *testing.T) {
	for _, raw := range []string{"08", "08:30", "08::30", ":30:00", "0 8:30:00", "999999999999999999999:00:00", "2562048:00:00"} {
		if got, ok := parseGtfsTimeToDuration(raw); ok {
			t.Errorf("accepted malformed or overflowing %q as %s", raw, got)
		}
	}
	for raw, want := range map[string]time.Duration{" 25:15:00 ": 25*time.Hour + 15*time.Minute, "8:30:00": 8*time.Hour + 30*time.Minute, "00:00:00": 0} {
		if got, ok := parseGtfsTimeToDuration(raw); !ok || got != want {
			t.Errorf("parse %q: got %s, %t; want %s", raw, got, ok, want)
		}
	}
}
