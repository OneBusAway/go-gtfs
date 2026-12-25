package gtfs

import (
	"math"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeTimestampRange(t *testing.T) {
	invalid := uint64(math.MaxUint64)
	feed := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0"), Timestamp: &invalid},
		Entity: []*gtfsrt.FeedEntity{
			{Id: proto.String("v"), Vehicle: &gtfsrt.VehiclePosition{Timestamp: &invalid, Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String("bus")}}},
			{Id: proto.String("a"), Alert: &gtfsrt.Alert{ActivePeriod: []*gtfsrt.TimeRange{{Start: &invalid, End: proto.Uint64(1700000000)}}}},
		},
	}
	wire, err := proto.Marshal(feed)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.CreatedAt.IsZero() || parsed.Vehicles[0].Timestamp != nil || parsed.Alerts[0].ActivePeriods[0].StartsAt != nil {
		t.Fatalf("unrepresentable timestamp became a real date: %+v", parsed)
	}
	if end := parsed.Alerts[0].ActivePeriods[0].EndsAt; end == nil || end.Unix() != 1700000000 {
		t.Errorf("valid timestamp was lost: %v", end)
	}
}
