package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeKeepsSourceIdentifiersForAcceptedReports(t *testing.T) {
	descriptor := &gtfsrt.TripDescriptor{TripId: ptr("run")}
	vehicle := &gtfsrt.VehicleDescriptor{Id: ptr("coach")}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Incrementality:      gtfsrt.FeedHeader_DIFFERENTIAL.Enum(),
	}
	feed := testutil.MustParse(t, header, []*gtfsrt.FeedEntity{
		{Id: ptr("updates/latest"), TripUpdate: &gtfsrt.TripUpdate{Trip: descriptor, Vehicle: vehicle, Timestamp: ptr(uint64(200))}},
		{Id: ptr("positions/latest"), Vehicle: &gtfsrt.VehiclePosition{Trip: descriptor, Vehicle: vehicle, Timestamp: ptr(uint64(200))}},
		{Id: ptr("updates/older"), TripUpdate: &gtfsrt.TripUpdate{Trip: descriptor, Vehicle: vehicle, Timestamp: ptr(uint64(100))}},
		{Id: ptr("positions/older"), Vehicle: &gtfsrt.VehiclePosition{Trip: descriptor, Vehicle: vehicle, Timestamp: ptr(uint64(100))}},
		{Id: ptr("updates/withdrawn"), IsDeleted: ptr(true), TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{TripId: ptr("withdrawn")}}},
		{Id: ptr("positions/withdrawn"), IsDeleted: ptr(true), Vehicle: &gtfsrt.VehiclePosition{Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("retired")}}},
		{Id: ptr("updates/inferred-coach"), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{TripId: ptr("sister")}, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("inferred")}}},
		{Id: ptr("positions/inferred-trip"), Vehicle: &gtfsrt.VehiclePosition{
			Trip: &gtfsrt.TripDescriptor{TripId: ptr("position-only")}, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("position-only")}}},
	}, &gtfs.ParseRealtimeOptions{PreserveSourceEntityMetadata: true})
	type reportSource struct {
		id      string
		deleted bool
	}
	trips := make(map[string]reportSource)
	for _, trip := range feed.Trips {
		trips[trip.ID.ID] = reportSource{trip.EntityID, trip.IsDeleted}
	}
	if run, withdrawn := trips["run"], trips["withdrawn"]; run.id != "updates/latest" || run.deleted ||
		withdrawn.id != "updates/withdrawn" || !withdrawn.deleted || trips["position-only"].id != "" {
		t.Errorf("trip sources = %+v, want accepted updates without borrowing position metadata", trips)
	}
	vehicles := make(map[string]reportSource)
	for _, coach := range feed.Vehicles {
		vehicles[coach.GetID().ID] = reportSource{coach.EntityID, coach.IsDeleted}
	}
	if coach, retired := vehicles["coach"], vehicles["retired"]; coach.id != "positions/latest" || coach.deleted ||
		retired.id != "positions/withdrawn" || !retired.deleted || vehicles["inferred"].id != "" {
		t.Errorf("vehicle sources = %+v, want accepted positions without borrowing update metadata", vehicles)
	}
}
