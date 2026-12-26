package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestJournalMarksCancelledTripPast(t *testing.T) {
	day := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	start := day.Add(8 * time.Hour)
	end := start.Add(15 * time.Minute)
	for _, relationship := range []gtfsrt.TripDescriptor_ScheduleRelationship{
		gtfsrt.TripDescriptor_CANCELED, gtfsrt.TripDescriptor_DELETED,
	} {
		t.Run(relationship.String(), func(t *testing.T) {
			active := gtfs.Trip{
				ID:                gtfs.TripID{ID: "service", StartDate: day, StartTime: 8 * time.Hour},
				Vehicle:           &gtfs.Vehicle{ID: &gtfs.VehicleID{ID: "bus"}},
				StopTimeUpdates:   []gtfs.StopTimeUpdate{{StopID: ptr("stop")}},
				IsEntityInMessage: true,
			}
			cancelled := gtfs.Trip{ID: active.ID, IsEntityInMessage: true}
			cancelled.ID.ScheduleRelationship = relationship
			journal := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{
				{CreatedAt: start, Trips: []gtfs.Trip{active}},
				{CreatedAt: end, Trips: []gtfs.Trip{cancelled}},
			}}, day, day.Add(24*time.Hour))
			if len(journal.Trips) != 1 {
				t.Fatalf("got %d trips, want 1 tracked trip", len(journal.Trips))
			}
			trip := journal.Trips[0]
			if trip.MarkedPast == nil || !trip.MarkedPast.Equal(end) {
				t.Errorf("trip marked past at %v, want %s", trip.MarkedPast, end)
			}
			if len(trip.StopTimes) != 1 || trip.StopTimes[0].MarkedPast == nil || !trip.StopTimes[0].MarkedPast.Equal(end) {
				t.Errorf("stop times = %+v, want the recorded stop marked past", trip.StopTimes)
			}
		})
	}
}
