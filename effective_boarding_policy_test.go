package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestBoardingPoliciesUseExplicitRealtimeOverrides(t *testing.T) {
	data := newZipBuilderWithDefaults().add("stop_times.txt",
		"trip_id,stop_id,stop_sequence,arrival_time,departure_time,pickup_type,drop_off_type",
		"trip_id,stop_id,1,08:00:00,08:00:00,2,3",
	).build()
	static, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{Id: ptr("run"), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{TripId: ptr("trip_id")},
			StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
				{StopSequence: ptr(uint32(1)), ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA.Enum(),
					StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{
						PickupType: gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_REGULAR.Enum(),
					}},
			},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	realtime, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	visit := static.Trips[0].StopTimes[0]
	update := realtime.Trips[0].StopTimeUpdates[0]
	if pickup, dropOff := visit.BoardingPolicies(&update); pickup != PickupDropOffPolicy_Yes || dropOff != PickupDropOffPolicy_CoordinateWithDriver {
		t.Errorf("policies = %v, %v; want regular pickup and static drop-off", pickup, dropOff)
	}
	update.ScheduleRelationship = gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED
	if pickup, dropOff := visit.BoardingPolicies(&update); pickup != PickupDropOffPolicy_No || dropOff != PickupDropOffPolicy_No {
		t.Errorf("skipped stop policies = %v, %v; want both prohibited", pickup, dropOff)
	}
	if pickup, dropOff := visit.BoardingPolicies(nil); pickup != PickupDropOffPolicy_PhoneAgency || dropOff != PickupDropOffPolicy_CoordinateWithDriver {
		t.Errorf("static policies = %v, %v; want original restrictions", pickup, dropOff)
	}
}
