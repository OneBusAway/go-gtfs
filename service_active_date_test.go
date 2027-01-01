package gtfs

import (
	"fmt"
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

func TestServiceActiveOnLocalDates(t *testing.T) {
	// Different instants on the same local Monday, on opposite sides of UTC.
	east := time.Date(2026, 1, 5, 0, 15, 0, 0, time.FixedZone("east", 14*3600))
	west := time.Date(2026, 1, 5, 23, 45, 0, 0, time.FixedZone("west", -10*3600))
	s := Service{Monday: true, StartDate: east, EndDate: east}
	if !s.ActiveOn(west) || s.ActiveOn(east.UTC()) {
		t.Fatal("expected only the local Monday to match the calendar")
	}
	s = Service{AddedDates: []time.Time{east}}
	if !s.ActiveOn(west) || s.ActiveOn(east.UTC()) {
		t.Fatal("expected only the local Monday to match the added date")
	}
	s.RemovedDates = []time.Time{east}
	if s.ActiveOn(west) {
		t.Fatal("a removal on the same local date must take precedence")
	}
}

func BenchmarkServiceActiveOn(b *testing.B) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := Service{Monday: true, StartDate: start, EndDate: start.AddDate(1, 0, 0)}
	query := start.AddDate(0, 0, 4)
	for _, n := range []int{0, 12} {
		s.RemovedDates = make([]time.Time, n)
		for i := range s.RemovedDates {
			s.RemovedDates[i] = start.AddDate(0, i+1, 0)
		}
		b.Run(fmt.Sprintf("removals=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if !s.ActiveOn(query) {
					b.Fatal("expected Monday service")
				}
			}
		})
	}
}
