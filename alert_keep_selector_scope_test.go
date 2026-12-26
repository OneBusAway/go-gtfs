package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestAlertRetainsScopedRouteFallback(t *testing.T) {
	input := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{Id: proto.String("stop-alert"), Alert: &gtfsrt.Alert{
			InformedEntity: []*gtfsrt.EntitySelector{{StopId: proto.String("S"), Trip: &gtfsrt.TripDescriptor{
				RouteId: proto.String("R"), DirectionId: proto.Uint32(0),
			}}},
		}}},
	}
	b, err := proto.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseRealtime(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := out.Alerts[0].InformedEntities
	if len(got) != 1 || got[0].RouteID == nil || *got[0].RouteID != "R" || got[0].StopID == nil || *got[0].StopID != "S" || got[0].DirectionID != DirectionID_False {
		t.Fatalf("want one outbound route R selector confined to stop S, got %+v", got)
	}
}
