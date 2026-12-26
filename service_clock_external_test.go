package gtfs_test

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestPublicServiceClock(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		date  string
		hours int
		utc   string
	}{{"2026-03-08", 2, "2026-03-08T06:00:00Z"}, {"2026-11-01", 2, "2026-11-01T07:00:00Z"}, {"2026-11-01", 25, "2026-11-02T06:00:00Z"}} {
		date, err := time.ParseInLocation("2006-01-02", row.date, zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := gtfs.ServiceTime(date, time.Duration(row.hours)*time.Hour).UTC().Format(time.RFC3339); got != row.utc {
			t.Errorf("service time %s + %dh = %s, want %s", row.date, row.hours, got, row.utc)
		}
	}
}
