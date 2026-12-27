package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeShapeCatalogResolvesLiveDetourGeometry(t *testing.T) {
	geometry := func(id string) *gtfsrt.Shape {
		t.Helper()
		result, err := EncodeRealtimeShape(Shape{
			ID:     id,
			Points: []ShapePoint{{Latitude: 47.60, Longitude: -122.33}, {Latitude: 47.61, Longitude: -122.34}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	static := &Static{Shapes: []Shape{{ID: "published", Points: []ShapePoint{{Latitude: 47.60}, {Latitude: 47.61}}}}}
	data, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{
			{Id: proto.String("wire-detour"), Shape: geometry("detour")},
			{Id: proto.String("wire-old"), Shape: geometry("old")},
			{Id: proto.String("wire-old"), IsDeleted: proto.Bool(true)},
			{Id: proto.String("wire-removed"), Shape: geometry("removed"), IsDeleted: proto.Bool(true)},
			{Id: proto.String("wire-shadow"), Shape: geometry("published")},
			{Id: proto.String("update"), TripUpdate: &gtfsrt.TripUpdate{
				Trip:           &gtfsrt.TripDescriptor{TripId: proto.String("trip")},
				TripProperties: &gtfsrt.TripUpdate_TripProperties{ShapeId: proto.String("detour")},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := ParseRealtime(data, nil)
	if err != nil || len(snapshot.Trips) != 1 {
		t.Fatalf("parse realtime = %+v, %v", snapshot, err)
	}
	catalog := NewRealtimeShapeCatalog(static, snapshot)
	id := snapshot.Trips[0].TripProperties.GetShapeId()
	match, ok := catalog.Lookup(id)
	if !ok || match.Dynamic == nil || match.Dynamic.EntityID != "wire-detour" {
		t.Fatalf("detour reference = %+v, %t", match, ok)
	}
	decoded, err := DecodeRealtimeShape(match.Dynamic.Shape)
	if err != nil || decoded.ID != "detour" || len(decoded.Points) != 2 {
		t.Fatalf("detour geometry = %+v, %v", decoded, err)
	}
	if match, ok := catalog.Lookup("published"); !ok || match.Scheduled != &static.Shapes[0] || match.Dynamic != nil {
		t.Fatalf("published geometry lost precedence: %+v, %t", match, ok)
	}
	for _, id := range []string{"wire-detour", "old", "removed"} {
		if _, ok := catalog.Lookup(id); ok {
			t.Errorf("found an entity ID or removed shape %q", id)
		}
	}
}
