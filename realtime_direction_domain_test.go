package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeInvalidDirectionIsNotInbound(t *testing.T) {
	m := &gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}, Entity: []*gtfsrt.FeedEntity{
		{Id: ptr("t"), TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{TripId: ptr("bus"), DirectionId: ptr(uint32(2))}}},
		{Id: ptr("a"), Alert: &gtfsrt.Alert{InformedEntity: []*gtfsrt.EntitySelector{{RouteId: ptr("r"), DirectionId: ptr(uint32(2))}}}},
	}}
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	feed, err := ParseRealtime(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if feed.Trips[0].ID.DirectionID != DirectionID_Unspecified || feed.Alerts[0].InformedEntities[0].DirectionID != DirectionID_Unspecified {
		t.Fatal("unknown direction was exposed as a valid direction")
	}
}
