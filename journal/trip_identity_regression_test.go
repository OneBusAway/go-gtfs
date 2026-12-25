package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestAuditJournalKeepsDistinctTripIDsWithTheSameSuffix(t *testing.T) {
	day := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	trip := func(id, route, stop string) gtfs.Trip {
		update := testTripWithStopIDs(stop)
		update.ID.ID, update.ID.RouteID = id, route
		update.ID.HasStartDate, update.ID.StartDate = true, day
		update.ID.HasStartTime, update.ID.StartTime = true, 8*time.Hour
		update.Vehicle.ID.ID = "vehicle-" + route
		return update
	}
	for _, tt := range []struct{ name, secondID string }{
		{name: "control with distinct suffixes", secondID: "routeB_43"},
		{name: "different routes with the same trip ID suffix", secondID: "routeB_42"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first := trip("routeA_42", "A", "stop-a")
			second := trip(tt.secondID, "B", "stop-b")
			source := &testGtfsrtSource{feeds: []*gtfs.Realtime{
				{CreatedAt: day.Add(7 * time.Hour), Trips: []gtfs.Trip{first, second}},
			}}
			got := BuildJournal(source, day, day.Add(24*time.Hour))
			for _, history := range got.Trips {
				t.Logf("trip=%q uid=%q vehicle=%q stop records=%d", history.TripID, history.TripUID, history.VehicleID, len(history.StopTimes))
			}
			if len(got.Trips) != 2 {
				t.Errorf("got %d trip histories, want 2", len(got.Trips))
			}
		})
	}
}
