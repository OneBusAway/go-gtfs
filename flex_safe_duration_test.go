package gtfs

import (
	"math"
	"testing"
	"time"
)

func TestFlexSafeTravelDuration(t *testing.T) {
	factor, offset := 1.5, 120.0
	trip := ScheduledTrip{SafeDurationFactor: &factor, SafeDurationOffset: &offset}
	if got, ok := trip.SafeTravelDuration(10 * time.Minute); !ok || got != 17*time.Minute {
		t.Fatalf("got %s, %t", got, ok)
	}
	for _, d := range []time.Duration{-time.Second, time.Duration(math.MaxInt64)} {
		if got, ok := trip.SafeTravelDuration(d); ok {
			t.Errorf("accepted %s: %s", d, got)
		}
	}
	incomplete := ScheduledTrip{SafeDurationFactor: &factor}
	if _, ok := incomplete.SafeTravelDuration(time.Minute); ok {
		t.Error("accepted missing offset")
	}
}
