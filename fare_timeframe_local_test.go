package gtfs

import (
	"testing"
	"time"
)

func TestFareTimeframeDuringRepeatedHour(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, loc)
	tf := Timeframe{Service: &Service{AddedDates: []time.Time{day}}, StartTime: time.Hour, EndTime: 2 * time.Hour}
	for _, tc := range []struct {
		hours int
		want  bool
	}{{4, false}, {5, true}, {6, true}, {7, false}, {29, false}} {
		at := time.Date(2026, 11, 1, tc.hours, 0, 0, 0, time.UTC).In(loc)
		if got := tf.Contains(at); got != tc.want {
			t.Errorf("Contains(%s)=%v, want %v", at, got, tc.want)
		}
	}
}
