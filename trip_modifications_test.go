package gtfs_test

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeModifiedTrips(t *testing.T) {
	selector := func(trip string) *gtfsrt.TripDescriptor {
		return &gtfsrt.TripDescriptor{ModifiedTrip: &gtfsrt.TripDescriptor_ModifiedTripSelector{
			ModificationsId: ptr("detour"), AffectedTripId: ptr(trip),
		}}
	}
	update := func(id string, delay int32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: ptr(id), TripUpdate: &gtfsrt.TripUpdate{Trip: selector(id), Delay: ptr(delay)}}
	}
	detour := &gtfsrt.TripModifications{
		SelectedTrips: []*gtfsrt.TripModifications_SelectedTrips{{TripIds: []string{"trip-a", "trip-b"}, ShapeId: ptr("detour-shape")}},
		ServiceDates:  []string{"20261225"},
		Modifications: []*gtfsrt.TripModifications_Modification{{
			StartStopSelector: &gtfsrt.StopSelector{StopSequence: ptr(uint32(1))},
			EndStopSelector:   &gtfsrt.StopSelector{StopSequence: ptr(uint32(1))},
			ReplacementStops:  []*gtfsrt.ReplacementStop{{StopId: ptr("replacement-stop")}},
		}},
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		{Id: ptr("detour"), TripModifications: detour},
		update("trip-b", 20),
		{Id: ptr("position"), Vehicle: &gtfsrt.VehiclePosition{
			Trip: selector("trip-a"), Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("bus")},
			Position: &gtfsrt.Position{Latitude: ptr(float32(40)), Longitude: ptr(float32(-74))},
		}},
		update("trip-a", 10),
	}, nil)
	if len(got.Trips) != 2 {
		t.Fatalf("got %d trips, want two distinct modified trips", len(got.Trips))
	}
	if len(got.TripModifications) != 1 || got.TripModifications[0].EntityID != "detour" ||
		!proto.Equal(got.TripModifications[0].Modification, detour) {
		t.Fatalf("detours = %v", got.TripModifications)
	}
	for i, id := range []string{"trip-a", "trip-b"} {
		row := got.Trips[i]
		if row.ID.ModifiedTrip != (gtfs.ModifiedTripSelector{ModificationsID: "detour", AffectedTripID: id}) ||
			row.Delay == nil || *row.Delay != time.Duration(10*(i+1))*time.Second {
			t.Errorf("trip %d = %+v", i, row)
		}
	}
	if len(got.Vehicles) != 1 || got.Vehicles[0].Trip == nil || got.Vehicles[0].Trip.ID != got.Trips[0].ID {
		t.Fatalf("position is not linked to trip-a: %+v", got.Vehicles)
	}
}
