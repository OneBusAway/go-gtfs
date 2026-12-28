package gtfs_test

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeDetoursForRunSelectsDateDepartureAndShape(t *testing.T) {
	create := func(id, date, start, shape string) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: ptr(id), TripModifications: &gtfsrt.TripModifications{
			SelectedTrips: []*gtfsrt.TripModifications_SelectedTrips{{TripIds: []string{"loop"}, ShapeId: ptr(shape)}},
			ServiceDates:  []string{date},
			StartTimes:    []string{start},
			Modifications: []*gtfsrt.TripModifications_Modification{{
				StartStopSelector: &gtfsrt.StopSelector{StopId: ptr("first")},
			}},
		}}
	}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		create("today", "20261227", "25:30:00", "blue"),
		create("later", "20261227", "25:45:00", "red"),
		create("tomorrow", "20261228", "25:30:00", "green"),
		create("withdrawn", "20261227", "25:30:00", "orange"),
		{Id: ptr("withdrawn"), IsDeleted: ptr(true)},
	}, nil)

	run := gtfs.TripID{ID: "loop", StartDate: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC),
		HasStartDate: true, StartTime: 25*time.Hour + 30*time.Minute, HasStartTime: true}
	detours := feed.DetoursForRun(run)
	if len(detours) != 1 || detours[0].Entity.EntityID != "today" || detours[0].ShapeID != "blue" {
		t.Fatalf("detours = %+v, want the active blue detour only", detours)
	}
	run.ID = ""
	run.ModifiedTrip = gtfs.ModifiedTripSelector{ModificationsID: "later", AffectedTripID: "loop"}
	detours = feed.DetoursForRun(run)
	if len(detours) != 0 {
		t.Errorf("selector on the wrong departure returned %+v", detours)
	}
	run.StartTime = 25*time.Hour + 45*time.Minute
	detours = feed.DetoursForRun(run)
	if len(detours) != 1 || detours[0].ShapeID != "red" {
		t.Errorf("modified descriptor matched %+v, want the red detour", detours)
	}
}
