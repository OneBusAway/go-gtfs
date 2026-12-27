package nycttrips_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/extensions/nycttrips"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestNYCTAssignmentPreservesStandardVehicleDetails(t *testing.T) {
	for _, position := range []bool{false, true} {
		for _, id := range []string{"train", ""} {
			trip := &gtfsrt.TripDescriptor{TripId: ptr("run")}
			proto.SetExtension(trip, gtfsrt.E_NyctTripDescriptor, &gtfsrt.NyctTripDescriptor{IsAssigned: proto.Bool(true), TrainId: ptr(id)})
			access := gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE
			v := &gtfsrt.VehicleDescriptor{Id: ptr("standard"), Label: ptr("Express"), WheelchairAccessible: &access}
			e := &gtfsrt.FeedEntity{Id: ptr("entity")}
			if position {
				e.Vehicle = &gtfsrt.VehiclePosition{Trip: trip, Vehicle: v}
			} else {
				e.TripUpdate = &gtfsrt.TripUpdate{Trip: trip, Vehicle: v}
			}
			feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{e}, &gtfs.ParseRealtimeOptions{Extension: nycttrips.Extension(nycttrips.ExtensionOpts{})})
			want := id
			if want == "" {
				want = "standard"
			}
			if len(feed.Vehicles) != 1 || feed.Vehicles[0].ID == nil || feed.Vehicles[0].ID.ID != want || feed.Vehicles[0].ID.Label != "Express" || feed.Vehicles[0].WheelchairAccessible == nil || *feed.Vehicles[0].WheelchairAccessible != access {
				t.Errorf("position=%t train=%q vehicles=%+v", position, id, feed.Vehicles)
			}
		}
	}
}

func TestAssignedNYCTTripWithoutTrainIDStillHasVehicle(t *testing.T) {
	trip := &gtfsrt.TripDescriptor{TripId: ptr("run")}
	proto.SetExtension(trip, gtfsrt.E_NyctTripDescriptor, &gtfsrt.NyctTripDescriptor{IsAssigned: proto.Bool(true)})
	entity := &gtfsrt.FeedEntity{Id: ptr("entity"), TripUpdate: &gtfsrt.TripUpdate{Trip: trip}}
	opts := &gtfs.ParseRealtimeOptions{Extension: nycttrips.Extension(nycttrips.ExtensionOpts{})}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{entity}, opts)
	if len(feed.Trips) != 1 || feed.Trips[0].Vehicle == nil {
		t.Fatalf("assigned trip lost its vehicle: %+v", feed.Trips)
	}
	if id := feed.Trips[0].Vehicle.GetID().ID; id != "" {
		t.Errorf("assigned trip has an unexpected vehicle ID %q", id)
	}
}
