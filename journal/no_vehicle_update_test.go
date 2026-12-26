package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestAssignedTripAcceptsUpdateWithoutVehicle(t *testing.T) {
	first := testTripWithStopIDs("platform")
	first.StopTimeUpdates[0].Arrival = &gtfs.StopTimeEvent{Time: mtp(10)}
	next := testTripWithStopIDs("platform")
	next.Vehicle = nil
	next.IsEntityInMessage = true
	next.StopTimeUpdates[0].Arrival = &gtfs.StopTimeEvent{Time: mtp(12)}
	j := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{{CreatedAt: mt(1), Trips: []gtfs.Trip{first}}, {CreatedAt: mt(2), Trips: []gtfs.Trip{next}}}}, time.Unix(0, 0), time.Unix(10000, 0))
	if len(j.Trips) != 1 {
		t.Fatal(j.Trips)
	}
	got := j.Trips[0]
	if got.VehicleID != trainID1 || !got.LastObserved.Equal(mt(2)) || !got.StopTimes[0].ArrivalTime.Equal(mt(12)) {
		t.Fatalf("stale trip: %+v", got)
	}
}
