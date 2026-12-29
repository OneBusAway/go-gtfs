package gtfs_test

import (
	"math"
	"testing"
	"time"

	gtfs "github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestProjectStopUpdatesPropagatesUntilAnExplicitBoundary(t *testing.T) {
	date := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	start := 8 * time.Hour
	template := &gtfs.ScheduledTrip{ID: "loop"}
	for i, id := range []string{"A", "B", "A", "C", "D", "E", "F", "G", "H", "I", "J"} {
		offset := start + time.Duration(i*10)*time.Minute
		template.StopTimes = append(template.StopTimes, gtfs.ScheduledStopTime{
			Stop: &gtfs.Stop{Id: id}, StopSequence: (i + 1) * 10, ArrivalTime: offset, DepartureTime: offset,
		})
	}
	raw := &gtfsrt.TripUpdate{
		Trip: &gtfsrt.TripDescriptor{TripId: ptr(template.ID)}, Delay: ptr(int32(60)),
		StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
			{StopId: ptr("B"), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Time: ptr(date.Add(start + 12*time.Minute).Unix()), Delay: ptr(int32(0))}},
			{StopId: ptr("A"), StopSequence: ptr(uint32(30)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED.Enum()},
			{StopSequence: ptr(uint32(40)), Departure: &gtfsrt.TripUpdate_StopTimeEvent{Delay: ptr(int32(180))}},
			{StopSequence: ptr(uint32(50)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA.Enum()},
			{StopSequence: ptr(uint32(70)), Departure: &gtfsrt.TripUpdate_StopTimeEvent{Delay: ptr(int32(0))}},
			{StopSequence: ptr(uint32(90)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_SCHEDULED.Enum()},
			// The vehicle catches up, leaving before its carried arrival estimate.
			{StopSequence: ptr(uint32(100)), Departure: &gtfsrt.TripUpdate_StopTimeEvent{Delay: ptr(int32(-120))}},
		},
	}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("loop"), TripUpdate: raw}}, nil)
	if len(feed.Trips) != 1 {
		t.Fatalf("fixture trips = %v", feed.Trips)
	}
	update := feed.Trips[0]
	got, err := template.ProjectStopUpdates(date, update.StopTimeUpdates, update.Delay)
	if err != nil {
		t.Fatal(err)
	}
	const noPrediction = math.MinInt
	minutes := func(prediction *time.Time) int {
		if prediction == nil {
			return noPrediction
		}
		return int(prediction.Sub(date.Add(start)) / time.Minute)
	}
	wantArrivals := []int{1, 12, noPrediction, 32, noPrediction, noPrediction, noPrediction, 70, 80, 88, 98}
	wantDepartures := []int{1, 12, noPrediction, 33, noPrediction, noPrediction, 60, 70, 80, 88, 98}
	if len(got) != len(wantArrivals) {
		t.Fatalf("got %d visits, want %d", len(got), len(wantArrivals))
	}
	for i, visit := range got {
		if minutes(visit.Arrival) != wantArrivals[i] || minutes(visit.Departure) != wantDepartures[i] {
			t.Errorf("visit %d got arrival %d departure %d, want %d and %d",
				i, minutes(visit.Arrival), minutes(visit.Departure), wantArrivals[i], wantDepartures[i])
		}
		if visit.StopTime != &template.StopTimes[i] || visit.Skipped != (i == 2) {
			t.Errorf("visit %d lost its source visit or skipped state: %+v", i, visit)
		}
	}

	for _, update := range []gtfs.StopTimeUpdate{{StopID: ptr("A")}, {StopSequence: ptr(uint32(120))}} {
		if visits, err := template.ProjectStopUpdates(date, []gtfs.StopTimeUpdate{update}, nil); err == nil || visits != nil {
			t.Errorf("ambiguous or unknown update returned %v, %v", visits, err)
		}
	}
}

func TestProjectStopUpdatesUntimedStopsDoNotUseMidnight(t *testing.T) {
	date := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	template := &gtfs.ScheduledTrip{
		ID: "untimed",
		StopTimes: []gtfs.ScheduledStopTime{
			{Stop: &gtfs.Stop{Id: "A"}, StopSequence: 1, TimesMissing: true},
			{Stop: &gtfs.Stop{Id: "B"}, StopSequence: 2, ArrivalTime: 8*time.Hour + 10*time.Minute, DepartureTime: 8*time.Hour + 10*time.Minute},
			{Stop: &gtfs.Stop{Id: "C"}, StopSequence: 3, TimesMissing: true},
			{Stop: &gtfs.Stop{Id: "D"}, StopSequence: 4, ArrivalTime: 8*time.Hour + 20*time.Minute, DepartureTime: 8*time.Hour + 20*time.Minute},
			{Stop: &gtfs.Stop{Id: "E"}, StopSequence: 5, TimesMissing: true},
			{Stop: &gtfs.Stop{Id: "F"}, StopSequence: 6, ArrivalTime: 8*time.Hour + 30*time.Minute, DepartureTime: 8*time.Hour + 30*time.Minute},
		},
	}
	explicitArrival := date.Add(8*time.Hour + 15*time.Minute)
	updates := []gtfs.StopTimeUpdate{
		{
			StopSequence:         ptr(uint32(3)),
			ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_SCHEDULED,
			Arrival:              &gtfs.StopTimeEvent{Time: &explicitArrival},
		},
		{
			StopSequence:         ptr(uint32(5)),
			ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_SCHEDULED,
			Departure:            &gtfs.StopTimeEvent{Delay: ptr(3 * time.Minute)},
		},
	}
	got, err := template.ProjectStopUpdates(date, updates, ptr(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	assertNil := func(idx int, v *time.Time, label string) {
		t.Helper()
		if v != nil {
			t.Errorf("visit %d %s = %v, want nil", idx, label, *v)
		}
	}
	assertTime := func(idx int, v *time.Time, want time.Time, label string) {
		t.Helper()
		if v == nil || !v.Equal(want) {
			t.Errorf("visit %d %s = %v, want %v", idx, label, v, want)
		}
	}
	assertNil(0, got[0].Arrival, "arrival")
	assertNil(0, got[0].Departure, "departure")
	assertTime(1, got[1].Arrival, date.Add(8*time.Hour+11*time.Minute), "arrival")
	assertTime(1, got[1].Departure, date.Add(8*time.Hour+11*time.Minute), "departure")
	assertTime(2, got[2].Arrival, explicitArrival, "arrival")
	assertNil(2, got[2].Departure, "departure")
	assertTime(3, got[3].Arrival, date.Add(8*time.Hour+21*time.Minute), "arrival")
	assertTime(3, got[3].Departure, date.Add(8*time.Hour+21*time.Minute), "departure")
	assertNil(4, got[4].Arrival, "arrival")
	assertNil(4, got[4].Departure, "departure")
	assertTime(5, got[5].Arrival, date.Add(8*time.Hour+33*time.Minute), "arrival")
	assertTime(5, got[5].Departure, date.Add(8*time.Hour+33*time.Minute), "departure")
}
