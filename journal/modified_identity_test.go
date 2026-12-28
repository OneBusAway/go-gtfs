package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
)

func TestJournalKeepsSeparateModifiedTripPredictions(t *testing.T) {
	firstDate := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	nextDate := firstDate.AddDate(0, 0, 1)
	start := firstDate.Add(25 * time.Hour)
	makeTrip := func(id, stop string, date time.Time, offset time.Duration) gtfs.Trip {
		return gtfs.Trip{
			ID: gtfs.TripID{
				ModifiedTrip: gtfs.ModifiedTripSelector{ModificationsID: "construction", AffectedTripID: id},
				StartDate:    date, HasStartDate: true, StartTime: offset, HasStartTime: true,
			},
			Vehicle:         &gtfs.Vehicle{},
			StopTimeUpdates: []gtfs.StopTimeUpdate{{StopID: ptr(stop), StopSequence: ptr(uint32(1))}},
		}
	}
	feed := &gtfs.Realtime{CreatedAt: start, Trips: []gtfs.Trip{
		makeTrip("west", "west stop", firstDate, 25*time.Hour),
		makeTrip("east", "east stop", firstDate, 25*time.Hour),
		makeTrip("east", "next day stop", nextDate, time.Hour),
	}}
	source := &testGtfsrtSource{feeds: []*gtfs.Realtime{feed, {CreatedAt: start.Add(time.Minute), Trips: feed.Trips}}}
	got := BuildJournal(source, start.Add(-time.Hour), start.Add(time.Hour))
	if len(got.Trips) != 3 {
		t.Fatalf("journal combined predictions into %d trips, want 3", len(got.Trips))
	}
	wantByStop := map[string]string{"west stop": "west", "east stop": "east", "next day stop": "east"}
	for _, trip := range got.Trips {
		if len(trip.StopTimes) != 1 || !trip.StartTime.Equal(start) || trip.NumUpdates != 2 {
			t.Fatalf("unexpected journal trip %+v", trip)
		}
		if id := wantByStop[trip.StopTimes[0].StopID]; id != trip.TripID {
			t.Errorf("stop %q saved under trip %q, want %q", trip.StopTimes[0].StopID, trip.TripID, id)
		}
		delete(wantByStop, trip.StopTimes[0].StopID)
	}
}
