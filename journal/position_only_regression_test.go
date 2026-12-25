package journal

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
)

func TestJournalPositionOnlyPreservesPredictions(t *testing.T) {
	first := testTripWithStopIDs("scheduled")
	first.IsEntityInMessage = true
	later := first
	later.IsEntityInMessage = false
	later.StopTimeUpdates = nil
	later.Vehicle = &gtfs.Vehicle{ID: first.Vehicle.ID, IsEntityInMessage: true}
	journal := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{
		{CreatedAt: mt(101), Trips: []gtfs.Trip{first}},
		{CreatedAt: mt(102), Trips: []gtfs.Trip{later}},
	}}, mt(0), mt(200))
	if len(journal.Trips) != 1 || len(journal.Trips[0].StopTimes) != 1 {
		t.Fatalf("unexpected trip history: %+v", journal.Trips)
	}
	stop := journal.Trips[0].StopTimes[0]
	if stop.MarkedPast != nil || !stop.LastObserved.Equal(mt(101)) {
		t.Fatalf("position-only update changed the stop prediction: %+v", stop)
	}
}
