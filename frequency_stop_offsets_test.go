package gtfs

import (
	"math"
	"testing"
	"time"
)

func TestFrequencyDeparturesProjectOntoScheduledStops(t *testing.T) {
	const h = time.Hour
	const m = time.Minute
	trip := ScheduledTrip{StopTimes: []ScheduledStopTime{{ArrivalTime: 8*h - 2*m, DepartureTime: 8 * h}, {ArrivalTime: 8*h + 8*m, DepartureTime: 8*h + 9*m}}}
	arrival, departure, ok := trip.TimesAtDeparture(1, 25*h)
	if !ok || arrival != 25*h+8*m || departure != 25*h+9*m {
		t.Fatalf("downstream times %v %v %t", arrival, departure, ok)
	}
	arrival, departure, ok = trip.TimesAtDeparture(0, 25*h)
	if !ok || arrival != 25*h-2*m || departure != 25*h {
		t.Fatal("lost first-stop dwell")
	}
	for _, v := range []struct {
		i     int
		start time.Duration
	}{{-1, h}, {2, h}, {1, math.MaxInt64}, {0, m}} {
		if _, _, ok := trip.TimesAtDeparture(v.i, v.start); ok {
			t.Fatal("accepted invalid projection", v)
		}
	}
}
