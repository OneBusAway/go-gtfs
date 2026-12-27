package gtfs

import (
	"math"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeVehicleCoordinatesRejectInvalidFixes(t *testing.T) {
	for _, tc := range []struct {
		name string
		lat  float32
		lon  float32
		want bool
	}{
		{"valid", 47.61, -122.33, true},
		{"equator", 0, 20, true},
		{"antimeridian", 40, 180, true},
		{"bad latitude", 91, 20, false},
		{"bad longitude", 20, -181, false},
		{"NaN", float32(math.NaN()), 20, false},
		{"infinity", 20, float32(math.Inf(1)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := &gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
				Entity: []*gtfsrt.FeedEntity{{
					Id: proto.String("report"),
					Vehicle: &gtfsrt.VehiclePosition{
						Vehicle:  &gtfsrt.VehicleDescriptor{Id: proto.String("vehicle")},
						Position: &gtfsrt.Position{Latitude: proto.Float32(tc.lat), Longitude: proto.Float32(tc.lon)},
						StopId:   proto.String("platform"),
					},
				}},
			}
			wire, err := proto.Marshal(message)
			if err != nil {
				t.Fatal(err)
			}
			feed, err := ParseRealtime(wire, nil)
			if err != nil || len(feed.Vehicles) != 1 {
				t.Fatalf("parse = %+v, %v, want the vehicle report", feed, err)
			}
			vehicle := feed.Vehicles[0]
			if (vehicle.Position != nil) != tc.want {
				t.Errorf("position = %+v, want a usable coordinate pair: %t", vehicle.Position, tc.want)
			}
			if vehicle.ID == nil || vehicle.ID.ID != "vehicle" || vehicle.StopID == nil || *vehicle.StopID != "platform" {
				t.Errorf("lost other vehicle information: %+v", vehicle)
			}
		})
	}
}
