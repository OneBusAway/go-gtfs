package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestModifiedTripSelectorDistinguishesRunDatesAndTimes(t *testing.T) {
	descriptor := func(date, start string) *gtfsrt.TripDescriptor {
		t.Helper()
		modified := &gtfsrt.TripDescriptor_ModifiedTripSelector{
			ModificationsId: proto.String("detour"),
			AffectedTripId:  proto.String("loop"),
		}
		var identity []byte
		identity = protowire.AppendString(protowire.AppendTag(identity, 3, protowire.BytesType), start)
		identity = protowire.AppendString(protowire.AppendTag(identity, 4, protowire.BytesType), date)
		modified.ProtoReflect().SetUnknown(identity)
		return &gtfsrt.TripDescriptor{ModifiedTrip: modified}
	}
	first := descriptor("20261224", "25:30:00")
	message := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id:         proto.String("first"),
			TripUpdate: &gtfsrt.TripUpdate{Trip: first},
		}, {
			Id:         proto.String("second"),
			TripUpdate: &gtfsrt.TripUpdate{Trip: descriptor("20261224", "25:45:00")},
		}, {
			Id:         proto.String("third"),
			TripUpdate: &gtfsrt.TripUpdate{Trip: descriptor("20261225", "25:30:00")},
		}, {
			Id:      proto.String("position"),
			Vehicle: &gtfsrt.VehiclePosition{Trip: first, Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String("bus")}},
		}},
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	feed, err := ParseRealtime(wire, nil)
	if err != nil || len(feed.Trips) != 3 {
		t.Fatalf("parse = %+v, %v; want three distinct modified instances", feed, err)
	}
	for i, tc := range []struct {
		date string
		time time.Duration
	}{
		{"20261224", 25*time.Hour + 30*time.Minute},
		{"20261225", 25*time.Hour + 30*time.Minute},
		{"20261224", 25*time.Hour + 45*time.Minute},
	} {
		trip := feed.Trips[i]
		if !trip.ID.HasStartDate || trip.ID.StartDate.Format("20060102") != tc.date ||
			!trip.ID.HasStartTime || trip.ID.StartTime != tc.time || !trip.IsEntityInMessage {
			t.Errorf("trip %d = %+v, want date %s time %v with its update", i, trip, tc.date, tc.time)
		}
		if hasVehicle := trip.Vehicle != nil; hasVehicle != (i == 0) {
			t.Errorf("trip %d wrongly shares the first run's vehicle: %+v", i, trip.Vehicle)
		}
	}
}
