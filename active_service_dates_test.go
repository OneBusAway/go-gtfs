package gtfs_test

import (
	"slices"
	"testing"
	"time"

	gtfs "github.com/OneBusAway/go-gtfs"
)

func TestServiceActiveDates(t *testing.T) {
	location, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	day := func(value int) time.Time {
		return time.Date(2026, time.September, value, 12, 0, 0, 0, location)
	}
	service := gtfs.Service{
		Saturday:     true,
		Sunday:       true,
		StartDate:    day(5),
		EndDate:      day(12),
		AddedDates:   []time.Time{day(14), day(12), day(9), day(9)},
		RemovedDates: []time.Time{day(12), day(9)},
	}
	got := slices.Collect(service.ActiveDates(day(5), day(14)))
	var dates []int
	for _, date := range got {
		if date.Location() != location {
			t.Errorf("returned date in %v, want %v", date.Location(), location)
		}
		dates = append(dates, date.Day())
	}
	if want := []int{5, 6, 14}; !slices.Equal(dates, want) {
		t.Fatalf("active dates = %v, want %v", dates, want)
	}
	if got[1].Hour() != 1 {
		t.Errorf("day skipping local midnight starts at %v, want 01:00", got[1])
	}
	if len(slices.Collect(service.ActiveDates(day(14), day(5)))) != 0 {
		t.Error("reversed range yielded dates")
	}
	var count int
	for range service.ActiveDates(day(5), day(14)) {
		count++
		break
	}
	if count != 1 {
		t.Errorf("early stop yielded %d dates, want one", count)
	}
}

func TestServiceActiveDatesWithExceptionsOnly(t *testing.T) {
	added := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	service := gtfs.Service{AddedDates: []time.Time{added}}
	got := slices.Collect(service.ActiveDates(added.AddDate(0, 0, -1), added))
	if !slices.Equal(got, []time.Time{added}) {
		t.Errorf("exception-only service dates = %v, want %v", got, added)
	}
}
