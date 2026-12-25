package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeVehicleAccessibility(t *testing.T) {
	trip := &gtfsrt.TripDescriptor{TripId: ptr("trip")}
	update := &gtfsrt.FeedEntity{Id: ptr("trip-update"), TripUpdate: &gtfsrt.TripUpdate{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{
			Id: ptr("vehicle"), WheelchairAccessible: gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE.Enum(),
		},
	}}
	position := &gtfsrt.FeedEntity{Id: ptr("position"), Vehicle: &gtfsrt.VehiclePosition{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("vehicle")},
		Position: &gtfsrt.Position{Latitude: ptr(float32(40)), Longitude: ptr(float32(-74))},
	}}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{update, position}, nil)
	if value := got.Vehicles[0].WheelchairAccessible; value == nil || *value != gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE {
		t.Fatalf("position with no override lost trip update value: %v", value)
	}
	position.Vehicle.Vehicle.WheelchairAccessible = gtfsrt.VehicleDescriptor_NO_VALUE.Enum()
	for _, entities := range [][]*gtfsrt.FeedEntity{{position, update}, {update, position}} {
		got := testutil.MustParse(t, nil, entities, nil)
		if value := got.Vehicles[0].WheelchairAccessible; value == nil || *value != gtfsrt.VehicleDescriptor_NO_VALUE {
			t.Errorf("explicit position override = %v, want NO_VALUE", value)
		}
	}
	position.Vehicle.Vehicle.WheelchairAccessible = nil
	got = testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{position}, nil)
	if got.Vehicles[0].WheelchairAccessible != nil {
		t.Error("absent accessibility became populated")
	}
}
