package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeNewTripRelationship(t *testing.T) {
	const input = `{
		"header": {"gtfsRealtimeVersion": "2.0"},
		"entity": [{
			"id": "run",
			"tripUpdate": {
				"trip": {"tripId": "extra-run", "routeId": "R1", "scheduleRelationship": "NEW"},
				"stopTimeUpdate": [{
					"stopSequence": 1, "stopId": "S1",
					"arrival": {"time": "1800000000"},
					"departure": {"time": "1800000030"}
				}]
			}
		}]
	}`
	message := &gtfsrt.FeedMessage{}
	if err := protojson.Unmarshal([]byte(input), message); err != nil {
		t.Fatalf("decoding a NEW trip: %v", err)
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Trips) != 1 {
		t.Fatalf("got %d trips, want 1", len(got.Trips))
	}
	trip := got.Trips[0]
	if trip.ID.ScheduleRelationship.String() != "NEW" || trip.ID.ID != "extra-run" || len(trip.StopTimeUpdates) != 1 {
		t.Errorf("parsed trip = %+v, want NEW with its extra run ID and stop update", trip)
	}
}
