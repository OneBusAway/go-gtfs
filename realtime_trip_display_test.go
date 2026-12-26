package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestParseRealtimeTripDisplayOverrides(t *testing.T) {
	const feed = `{
		"header": {"gtfsRealtimeVersion": "2.0"},
		"entity": [{
			"id": "train-409",
			"tripUpdate": {
				"trip": {"tripId": "409", "routeId": "R"},
				"tripProperties": {"tripHeadsign": "North Terminal", "tripShortName": "409X", "shapeId": "diversion"},
				"stopTimeUpdate": [{"stopSequence": 4, "departure": {"delay": 60}}]
			}
		}, {
			"id": "train-501",
			"tripUpdate": {
				"trip": {"tripId": "501", "routeId": "R"},
				"tripProperties": {"shapeId": "mainline"},
				"stopTimeUpdate": [{"stopSequence": 4, "departure": {"delay": 60}}]
			}
		}]
	}`
	message := &gtfsrt.FeedMessage{}
	if err := protojson.Unmarshal([]byte(feed), message); err != nil {
		t.Fatalf("decode trip display overrides: %v", err)
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Trips) != 2 {
		t.Fatalf("got %d trips, want 2", len(parsed.Trips))
	}
	first := parsed.Trips[0].TripProperties
	if first.GetTripHeadsign() != "North Terminal" || first.GetTripShortName() != "409X" || first.GetShapeId() != "diversion" {
		t.Errorf("first trip properties = %v, want both display overrides and the detour shape", first)
	}
	second := parsed.Trips[1].TripProperties
	if second == nil || second.TripHeadsign != nil || second.TripShortName != nil || second.GetShapeId() != "mainline" {
		t.Errorf("second trip properties = %v, want only the mainline shape", second)
	}
}
