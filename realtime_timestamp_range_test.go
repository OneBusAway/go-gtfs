package gtfs

import (
	"math"
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeTimestampRange(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value uint64
	}{
		{"first second of year 10000", 253402300800},
		{"max int64", math.MaxInt64},
		{"max uint64", math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkUnrepresentableRealtimeTimestamp(t, tc.value)
		})
	}
}

func checkUnrepresentableRealtimeTimestamp(t *testing.T, invalid uint64) {
	t.Helper()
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

func TestRealtimeTimestampKeepsLastSecondOfYear9999(t *testing.T) {
	const lastSecondOfYear9999 = 253402300799
	got := convertOptionalTimestamp(proto.Uint64(lastSecondOfYear9999), time.UTC)
	want := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
	if got == nil || !got.Equal(want) {
		t.Fatalf("last UTC timestamp in year 9999: got %v, want %v", got, want)
	}
}
