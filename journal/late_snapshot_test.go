package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestDelayedSnapshotCannotRetireCurrentTrip(t *testing.T) {
	trip := testTripWithStopIDs("platform")
	feeds := []*gtfs.Realtime{{CreatedAt: mt(10), Trips: []gtfs.Trip{trip}}, {CreatedAt: mt(5)}}
	build := func(feeds []*gtfs.Realtime) *Trip {
		t.Helper()
		j := BuildJournal(&testGtfsrtSource{feeds: feeds}, time.Unix(0, 0), time.Unix(10000, 0))
		if len(j.Trips) != 1 {
			t.Fatalf("got %d trips", len(j.Trips))
		}
		return &j.Trips[0]
	}
	if got := build(feeds); got.MarkedPast != nil || !got.LastObserved.Equal(mt(10)) {
		t.Fatalf("late snapshot retired current trip: %+v", got)
	}
	if got := build(append(feeds, &gtfs.Realtime{CreatedAt: mt(12)})); got.MarkedPast == nil || !got.MarkedPast.Equal(mt(12)) {
		t.Fatalf("expected retirement at newer observation: %+v", got)
	}
}
