package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestParseRealtimeStopBoardingOverrides(t *testing.T) {
	const feed = `{
		"header": {"gtfsRealtimeVersion": "2.0"},
		"entity": [{
			"id": "shuttle",
			"tripUpdate": {
				"trip": {"tripId": "shuttle", "routeId": "S"},
				"stopTimeUpdate": [{
					"stopSequence": 3,
					"scheduleRelationship": "NO_DATA",
					"stopTimeProperties": {"assignedStopId": "P2", "stopHeadsign": "South Loop", "pickupType": "REGULAR", "dropOffType": "NONE"}
				}, {"stopSequence": 4, "scheduleRelationship": "NO_DATA"}, {
					"stopSequence": 5,
					"scheduleRelationship": "NO_DATA",
					"stopTimeProperties": {"stopHeadsign": "East Loop"}
				}]
			}
		}]
	}`
	message := &gtfsrt.FeedMessage{}
	if err := protojson.Unmarshal([]byte(feed), message); err != nil {
		t.Fatalf("decode stop boarding overrides: %v", err)
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Trips) != 1 || len(parsed.Trips[0].StopTimeUpdates) != 3 {
		t.Fatalf("expected one trip with three stop updates, got %+v", parsed.Trips)
	}
	updates := parsed.Trips[0].StopTimeUpdates
	if updates[0].AssignedStopID == nil || *updates[0].AssignedStopID != "P2" {
		t.Error("platform assignment was not preserved")
	}
	props := updates[0].StopTimeProperties
	if props == nil || props.GetStopHeadsign() != "South Loop" ||
		props.PickupType == nil || props.GetPickupType() != gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_REGULAR ||
		props.DropOffType == nil || props.GetDropOffType() != gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_NONE {
		t.Errorf("stop properties = %v, want headsign, explicit regular pickup and no drop-off", props)
	}
	if updates[1].StopTimeProperties != nil {
		t.Errorf("second stop properties = %v, want nil", updates[1].StopTimeProperties)
	}
	headsignOnly := updates[2].StopTimeProperties
	if headsignOnly == nil || headsignOnly.GetStopHeadsign() != "East Loop" ||
		headsignOnly.PickupType != nil || headsignOnly.DropOffType != nil {
		t.Errorf("headsign-only properties = %v, want East Loop and omitted pickup and drop-off", headsignOnly)
	}
}
