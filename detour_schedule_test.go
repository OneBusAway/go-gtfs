package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestDetourStopTimesUsesPublishedTravelTimeAndDelay(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,Closed,40.1,-70.1", "C,Middle,40.2,-70.2", "D,End,40.3,-70.3").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"trip_id,08:00:00,08:01:00,A,1", "trip_id,08:10:00,08:11:00,B,2", "trip_id,08:20:00,08:21:00,C,3", "trip_id,08:30:00,08:30:00,D,4").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	b := &gtfsrt.StopSelector{StopId: ptr("B")}
	replace := &gtfsrt.TripModifications_Modification{
		StartStopSelector: b, EndStopSelector: b, PropagatedModificationDelay: ptr(int32(120)),
		ReplacementStops: []*gtfsrt.ReplacementStop{
			{StopId: ptr("X"), TravelTimeToStop: ptr(int32(420))},
			{StopId: ptr("Y")},
		},
	}
	shapeOnly := &gtfsrt.TripModifications_Modification{
		StartStopSelector: &gtfsrt.StopSelector{StopId: ptr("C")}, PropagatedModificationDelay: ptr(int32(-60)),
	}
	got, err := feed.Trips[0].DetourStopTimes(shapeOnly, replace)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		stop               string
		arrival, departure *time.Duration
	}{
		{"A", ptr(8 * time.Hour), ptr(8*time.Hour + time.Minute)},
		{"X", ptr(8*time.Hour + 7*time.Minute), nil},
		{"Y", nil, nil},
		{"C", ptr(8*time.Hour + 22*time.Minute), ptr(8*time.Hour + 23*time.Minute)},
		{"D", ptr(8*time.Hour + 31*time.Minute), ptr(8*time.Hour + 31*time.Minute)},
	}
	if len(got) != len(want) {
		t.Fatalf("detour = %+v, want %d visits", got, len(want))
	}
	sameOffset := func(a, b *time.Duration) bool {
		return a == nil && b == nil || a != nil && b != nil && *a == *b
	}
	for i, actual := range got {
		expected := want[i]
		if actual.StopID != expected.stop || !sameOffset(actual.Arrival, expected.arrival) || !sameOffset(actual.Departure, expected.departure) {
			t.Errorf("visit %d = %+v, want %+v", i, actual, expected)
		}
	}
}
