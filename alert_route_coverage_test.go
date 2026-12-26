package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRouteAlertSurvivesSeparateStopSelector(t *testing.T) {
	stop := &gtfsrt.EntitySelector{RouteId: ptr("R"), StopId: ptr("A")}
	route := &gtfsrt.EntitySelector{Trip: &gtfsrt.TripDescriptor{RouteId: ptr("R")}}
	for _, entities := range [][]*gtfsrt.EntitySelector{{stop, route}, {route, stop}} {
		b, err := proto.Marshal(&gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}, Entity: []*gtfsrt.FeedEntity{{Id: ptr("alert"), Alert: &gtfsrt.Alert{InformedEntity: entities}}}})
		if err != nil {
			t.Fatal(err)
		}
		feed, err := ParseRealtime(b, nil)
		if err != nil {
			t.Fatal(err)
		}
		sels := feed.Alerts[0].InformedEntities
		if len(sels) != 2 || sels[0].StopID == nil || sels[1].StopID != nil || sels[1].RouteID == nil || *sels[1].RouteID != "R" {
			t.Fatalf("want stop A and independent route R, got %+v", sels)
		}
	}
}
