package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeVehicleDescriptorIdentity(t *testing.T) {
	trip := &gtfsrt.TripDescriptor{TripId: ptr("trip")}
	tu := &gtfsrt.FeedEntity{Id: ptr("trip"), TripUpdate: &gtfsrt.TripUpdate{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("bus-7"), LicensePlate: ptr("ABC123")},
	}}
	vp := &gtfsrt.FeedEntity{Id: ptr("position"), Vehicle: &gtfsrt.VehiclePosition{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("bus-7"), Label: ptr("Bus 7")},
		Position: &gtfsrt.Position{Latitude: ptr(float32(40)), Longitude: ptr(float32(-74))},
	}}
	for _, entities := range [][]*gtfsrt.FeedEntity{{tu, vp}, {vp, tu}} {
		got := testutil.MustParse(t, nil, entities, nil)
		if len(got.Vehicles) != 1 || len(got.Trips) != 1 {
			t.Fatalf("got %d vehicle records and %d trips, want one of each", len(got.Vehicles), len(got.Trips))
		}
		vehicle := got.Vehicles[0]
		if vehicle.ID == nil || *vehicle.ID != (gtfs.VehicleID{ID: "bus-7", Label: "Bus 7", LicensePlate: "ABC123"}) ||
			vehicle.Position == nil || vehicle.Trip == nil || vehicle.Trip.ID.ID != "trip" ||
			got.Trips[0].Vehicle == nil || got.Trips[0].Vehicle.ID == nil || *got.Trips[0].Vehicle.ID != *vehicle.ID {
			t.Fatalf("merged vehicle or trip link is incomplete: %+v, %+v", vehicle, got.Trips[0])
		}
	}
}
