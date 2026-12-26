package gtfs_test

import (
	"slices"
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestDetourStopPattern(t *testing.T) {
	trip := &gtfs.ScheduledTrip{ID: "loop"}
	for i, id := range []string{"A", "B", "A", "C", "D"} {
		trip.StopTimes = append(trip.StopTimes, gtfs.ScheduledStopTime{Stop: &gtfs.Stop{Id: id}, StopSequence: (i + 1) * 10})
	}
	seq := func(v uint32) *gtfsrt.StopSelector { return &gtfsrt.StopSelector{StopSequence: ptr(v)} }
	stop := func(id string) *gtfsrt.StopSelector { return &gtfsrt.StopSelector{StopId: ptr(id)} }
	lightRail := &gtfsrt.TripModifications_Modification{
		StartStopSelector: &gtfsrt.StopSelector{StopId: ptr("A"), StopSequence: ptr(uint32(30))},
		EndStopSelector:   stop("C"),
		ReplacementStops:  []*gtfsrt.ReplacementStop{{StopId: ptr("temporary-1"), TravelTimeToStop: ptr(int32(45))}, {StopId: ptr("temporary-2")}},
	}
	added := &gtfsrt.TripModifications_Modification{StartStopSelector: seq(20), ReplacementStops: []*gtfsrt.ReplacementStop{{StopId: ptr("insertion")}}}
	removed := &gtfsrt.TripModifications_Modification{StartStopSelector: seq(50), EndStopSelector: seq(50)}
	shapeOnly := &gtfsrt.TripModifications_Modification{StartStopSelector: seq(10)}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("detour"), TripModifications: &gtfsrt.TripModifications{
		SelectedTrips: []*gtfsrt.TripModifications_SelectedTrips{{TripIds: []string{trip.ID}, ShapeId: ptr("shape")}},
		ServiceDates:  []string{"20261226"},
		Modifications: []*gtfsrt.TripModifications_Modification{removed, lightRail, shapeOnly, added},
	}}}, nil)
	if len(feed.TripModifications) != 1 {
		t.Fatalf("parsed detours = %v", feed.TripModifications)
	}
	got, err := trip.DetourStopPattern(feed.TripModifications[0].Modification.Modifications...)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, visit := range got {
		ids = append(ids, visit.StopID)
	}
	if want := []string{"A", "insertion", "B", "temporary-1", "temporary-2"}; !slices.Equal(ids, want) {
		t.Fatalf("detour visits = %v, want %v", ids, want)
	}
	if got[0].Scheduled != &trip.StopTimes[0] || got[3].Scheduled != nil || got[3].Replacement.GetTravelTimeToStop() != 45 {
		t.Fatalf("lost source metadata: %+v", got)
	}
	if trip.StopTimes[2].Stop.Id != "A" || trip.StopTimes[3].Stop.Id != "C" {
		t.Fatal("the scheduled pattern was changed")
	}

	for _, tt := range []struct {
		name string
		mods []*gtfsrt.TripModifications_Modification
	}{
		{"ambiguous stop", []*gtfsrt.TripModifications_Modification{{StartStopSelector: stop("A")}}},
		{"reversed span", []*gtfsrt.TripModifications_Modification{{StartStopSelector: seq(40), EndStopSelector: seq(20)}}},
		{"overlapping spans", []*gtfsrt.TripModifications_Modification{lightRail, {StartStopSelector: seq(40), EndStopSelector: seq(50)}}},
		{"inconsistent selectors", []*gtfsrt.TripModifications_Modification{{StartStopSelector: &gtfsrt.StopSelector{StopId: ptr("A"), StopSequence: ptr(uint32(20))}}}},
		{"missing replacement ID", []*gtfsrt.TripModifications_Modification{{StartStopSelector: seq(20), ReplacementStops: []*gtfsrt.ReplacementStop{{}}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := trip.DetourStopPattern(tt.mods...); err == nil || got != nil {
				t.Fatalf("got %+v, %v for invalid detour, want error without a result", got, err)
			}
		})
	}
}
