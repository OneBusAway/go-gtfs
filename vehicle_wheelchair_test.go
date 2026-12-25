package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
)

func TestRealtimeVehicleAccessibility(t *testing.T) {
	trip := &gtfsrt.TripDescriptor{TripId: ptr("trip")}
	update := &gtfsrt.FeedEntity{Id: ptr("trip-update"), TripUpdate: &gtfsrt.TripUpdate{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{
			Id: ptr("vehicle"),
		},
	}}
	position := &gtfsrt.FeedEntity{Id: ptr("position"), Vehicle: &gtfsrt.VehiclePosition{
		Trip: trip, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("vehicle")},
		Position: &gtfsrt.Position{Latitude: ptr(float32(40)), Longitude: ptr(float32(-74))},
	}}
	inaccessible := gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE.Enum()
	accessible := gtfsrt.VehicleDescriptor_WHEELCHAIR_ACCESSIBLE.Enum()
	unknown := gtfsrt.VehicleDescriptor_UNKNOWN.Enum()
	noValue := gtfsrt.VehicleDescriptor_NO_VALUE.Enum()
	for _, tc := range []struct {
		name                   string
		update, position, want *gtfsrt.VehicleDescriptor_WheelchairAccessible
	}{
		{"position absent uses trip update", inaccessible, nil, inaccessible},
		{"position NO_VALUE uses trip update", inaccessible, noValue, inaccessible},
		{"explicit position override wins", inaccessible, accessible, accessible},
		{"explicit position UNKNOWN wins", inaccessible, unknown, unknown},
		{"position NO_VALUE is preserved without fallback", nil, noValue, noValue},
		{"trip NO_VALUE is preserved without position value", noValue, nil, noValue},
		{"omitted values stay absent", nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			update.TripUpdate.Vehicle.WheelchairAccessible = tc.update
			position.Vehicle.Vehicle.WheelchairAccessible = tc.position
			for i, entities := range [][]*gtfsrt.FeedEntity{{position, update}, {update, position}} {
				got := testutil.MustParse(t, nil, entities, nil)
				if len(got.Vehicles) != 1 {
					t.Fatalf("got %d vehicles, want one", len(got.Vehicles))
				}
				if diff := cmp.Diff(tc.want, got.Vehicles[0].WheelchairAccessible); diff != "" {
					t.Errorf("report order %d wheelchair accessibility (-want +got):\n%s", i, diff)
				}
			}
		})
	}
}
