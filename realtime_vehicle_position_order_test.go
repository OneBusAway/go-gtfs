package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeKeepsNewestVehiclePositionAndTrip(t *testing.T) {
	position := func(entityID, tripID string, stamp uint64, lat float32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{
			Id: ptr(entityID),
			Vehicle: &gtfsrt.VehiclePosition{
				Vehicle:   &gtfsrt.VehicleDescriptor{Id: ptr("vehicle")},
				Trip:      &gtfsrt.TripDescriptor{TripId: ptr(tripID)},
				Position:  &gtfsrt.Position{Latitude: ptr(lat), Longitude: ptr(float32(-122))},
				Timestamp: ptr(stamp),
			},
		}
	}
	newer := position("new", "current-trip", 1_800_000_060, 47.65)
	older := position("old", "previous-trip", 1_800_000_000, 47.61)
	for _, tc := range []struct {
		name     string
		entities []*gtfsrt.FeedEntity
	}{
		{"newer first", []*gtfsrt.FeedEntity{newer, older}},
		{"older first", []*gtfsrt.FeedEntity{older, newer}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
			feed := testutil.MustParse(t, header, tc.entities, &gtfs.ParseRealtimeOptions{})
			if len(feed.Vehicles) != 1 {
				t.Fatalf("got %d vehicles, want 1", len(feed.Vehicles))
			}
			vehicle := feed.Vehicles[0]
			if vehicle.Timestamp == nil || vehicle.Timestamp.Unix() != int64(newer.Vehicle.GetTimestamp()) {
				t.Errorf("vehicle timestamp = %v, want %d", vehicle.Timestamp, newer.Vehicle.GetTimestamp())
			}
			if vehicle.Position == nil || vehicle.Position.Latitude == nil || *vehicle.Position.Latitude != newer.Vehicle.Position.GetLatitude() {
				t.Errorf("position = %+v, want location of the newest report", vehicle.Position)
			}
			if got := vehicle.GetTrip().ID.ID; got != "current-trip" {
				t.Errorf("vehicle trip = %q, want current-trip", got)
			}
		})
	}
}
