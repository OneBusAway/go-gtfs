package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestParseRealtimeStopEventScheduledTime(t *testing.T) {
	const scheduled = 1800000000
	const predicted = scheduled + 120
	arrival := &gtfsrt.TripUpdate_StopTimeEvent{Time: proto.Int64(predicted)}
	// Use the producer's wire tag rather than relying on the generated setter.
	arrival.ProtoReflect().SetUnknown(protowire.AppendVarint(protowire.AppendTag(nil, 4, protowire.VarintType), scheduled))
	departure := &gtfsrt.TripUpdate_StopTimeEvent{Time: proto.Int64(predicted + 30)}
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{Id: proto.String("duplicate"), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{TripId: proto.String("template"), ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED.Enum()},
			TripProperties: &gtfsrt.TripUpdate_TripProperties{
				TripId: proto.String("extra-run"), StartDate: proto.String("20270115"), StartTime: proto.String("08:00:00"),
			},
			StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
				StopSequence: proto.Uint32(1), Arrival: arrival, Departure: departure,
			}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Trips) != 1 || len(parsed.Trips[0].StopTimeUpdates) != 1 {
		t.Fatalf("expected one trip with one stop update, got %+v", parsed.Trips)
	}
	got := parsed.Trips[0].StopTimeUpdates[0].Arrival
	if got == nil || got.Time == nil || got.Time.Unix() != predicted {
		t.Fatalf("arrival estimate = %+v, want estimate at %d", got, predicted)
	}
	if got.ScheduledTime == nil || got.ScheduledTime.Unix() != scheduled {
		t.Errorf("scheduled arrival = %v, want %d", got.ScheduledTime, scheduled)
	}
	if gotDeparture := parsed.Trips[0].StopTimeUpdates[0].Departure; gotDeparture == nil || gotDeparture.ScheduledTime != nil {
		t.Errorf("departure = %+v, want an event with an absent scheduled time", gotDeparture)
	}
}
