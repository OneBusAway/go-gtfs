package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestNewestTripPredictionWinsInEitherOrder(t *testing.T) {
	update := func(id string, stamp uint64, delay int32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: ptr(id), TripUpdate: &gtfsrt.TripUpdate{Timestamp: ptr(stamp), Delay: ptr(delay), Trip: &gtfsrt.TripDescriptor{TripId: ptr("run")}, Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr(id)}}}
	}
	newer, older := update("current", 300, 120), update("former", 200, 15)
	for _, entities := range [][]*gtfsrt.FeedEntity{{newer, older}, {older, newer}} {
		b, err := proto.Marshal(&gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}, Entity: entities})
		if err != nil {
			t.Fatal(err)
		}
		feed, err := ParseRealtime(b, nil)
		if err != nil {
			t.Fatal(err)
		}
		trip := feed.Trips[0]
		if trip.Delay == nil || *trip.Delay != 120*time.Second || trip.Vehicle == nil || trip.Vehicle.ID.ID != "current" || len(feed.Vehicles) != 1 {
			t.Fatalf("trip=%+v, vehicles=%+v", trip, feed.Vehicles)
		}
	}
}
