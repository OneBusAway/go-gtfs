package gtfs

import (
	"iter"
	"slices"
	"testing"
	"time"
)

func TestExactFrequencyDepartures(t *testing.T) {
	start := 23*time.Hour + 55*time.Minute
	end := 24*time.Hour + 11*time.Minute
	for _, c := range []struct {
		mode    ExactTimes
		headway time.Duration
		want    []time.Duration
	}{
		{ScheduleBased, 5 * time.Minute, []time.Duration{start, 24 * time.Hour, 24*time.Hour + 5*time.Minute, 24*time.Hour + 10*time.Minute}},
		{FrequencyBased, 5 * time.Minute, nil},
		{ScheduleBased, 0, nil},
	} {
		frequency := Frequency{StartTime: start, EndTime: end, Headway: c.headway, ExactTimes: c.mode}
		departures, ok := any(frequency).(interface {
			ExactDepartures() iter.Seq[time.Duration]
		})
		if !ok {
			t.Fatal("Frequency has no exact departure iterator")
		}
		if got := slices.Collect(departures.ExactDepartures()); !slices.Equal(got, c.want) {
			t.Errorf("got %v, want %v", got, c.want)
		}
	}
}
