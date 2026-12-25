package gtfs

import (
	"testing"
	"time"
)

func TestServiceActiveOn(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, time.January, d, 12, 0, 0, 0, time.UTC) }
	s := Service{Monday: true, Wednesday: true, StartDate: day(5), EndDate: day(12), AddedDates: []time.Time{day(16)}, RemovedDates: []time.Time{day(7)}}
	for _, c := range []struct {
		day  int
		want bool
	}{{4, false}, {5, true}, {6, false}, {7, false}, {12, true}, {14, false}, {16, true}} {
		if got := s.ActiveOn(day(c.day)); got != c.want {
			t.Errorf("January %d: got %t, want %t", c.day, got, c.want)
		}
	}
}
