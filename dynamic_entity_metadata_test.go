package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestShapeAndStopEntityMetadata(t *testing.T) {
	feed := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{
			{Id: proto.String("shape-entity"), Shape: &gtfsrt.Shape{ShapeId: proto.String("shape")}},
			{Id: proto.String("stop-entity"), Stop: &gtfsrt.Stop{StopId: proto.String("stop")}, IsDeleted: proto.Bool(true)},
		},
	}
	encoded, err := proto.Marshal(feed)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseRealtime(encoded, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(out.ShapeEntities) != 1 || out.ShapeEntities[0].EntityID != "shape-entity" ||
		out.ShapeEntities[0].IsDeleted || out.ShapeEntities[0].Shape != out.Shapes[0] {
		t.Fatal("shape entity lost its ID or payload")
	}
	if len(out.StopEntities) != 1 || out.StopEntities[0].EntityID != "stop-entity" ||
		!out.StopEntities[0].IsDeleted || out.StopEntities[0].Stop != out.Stops[0] {
		t.Fatal("stop entity lost its ID, payload, or deletion state")
	}
}
