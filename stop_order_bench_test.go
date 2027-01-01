package gtfs

import (
	"slices"
	"testing"
)

func BenchmarkStopTimeOrder(b *testing.B) {
	for _, test := range []struct {
		name string
		mode StopTimesMode
	}{{"Full", StopTimesFull}, {"StopsOnly", StopTimesStopsOnly}} {
		b.Run(test.name, func(b *testing.B) {
			feed := syntheticFeed(2000, 20)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := ParseStatic(feed, ParseStaticOptions{StopTimes: test.mode}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for _, reverse := range []bool{false, true} {
		name := "Ordered"
		if reverse {
			name = "Reverse"
		}
		b.Run(name, func(b *testing.B) {
			times := make([]ScheduledStopTime, 32)
			for i := range times {
				times[i].StopSequence = i
			}
			b.ReportAllocs()
			for b.Loop() {
				if reverse {
					slices.Reverse(times)
				}
				finishTripStopTimes(times, false)
			}
		})
	}
}
