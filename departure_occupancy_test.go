package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeDepartureOccupancy(t *testing.T) {
	trip := &gtfsrt.TripUpdate{
		Trip: &gtfsrt.TripDescriptor{TripId: ptr("trip")},
		StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
			{StopSequence: ptr(uint32(1)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA.Enum(),
				DepartureOccupancyStatus: gtfsrt.VehiclePosition_FULL.Enum()},
			{StopSequence: ptr(uint32(2)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA.Enum(),
				DepartureOccupancyStatus: gtfsrt.VehiclePosition_EMPTY.Enum()},
			{StopSequence: ptr(uint32(3)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA.Enum()},
		},
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("trip"), TripUpdate: trip}}, nil)
	stops := got.Trips[0].StopTimeUpdates
	if stops[0].DepartureOccupancyStatus == nil || *stops[0].DepartureOccupancyStatus != gtfsrt.VehiclePosition_FULL ||
		stops[1].DepartureOccupancyStatus == nil || *stops[1].DepartureOccupancyStatus != gtfsrt.VehiclePosition_EMPTY ||
		stops[2].DepartureOccupancyStatus != nil {
		t.Fatalf("unexpected occupancy states: %v", stops)
	}
	if stops[0].Departure != nil || stops[0].ScheduleRelationship != gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA {
		t.Error("occupancy-only update changed the time prediction or relationship")
	}
}
