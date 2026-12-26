package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestJournalAlternateTripDescriptors(t *testing.T) {
	var trips []gtfs.Trip
	for _, route := range []string{"A", "B"} {
		trip := testTripWithStopIDs(route)
		trip.ID.ID = ""
		trip.ID.RouteID = route
		trip.ID.HasStartDate = true
		trip.ID.HasStartTime = true
		trips = append(trips, trip)
	}
	j := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{{CreatedAt: mt(1), Trips: trips}}}, time.Unix(0, 0), time.Unix(10000, 0))
	if len(j.Trips) != 2 || j.Trips[0].RouteID == j.Trips[1].RouteID {
		t.Fatalf("expected two route-specific histories, got %+v", j.Trips)
	}
}
