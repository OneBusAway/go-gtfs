package gtfs

import (
	"math"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeStopReferenceReturnsOnlyUsableCoordinates(t *testing.T) {
	payload := func(id string, lat, lon *float32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{
			Id:   proto.String("entity-" + id),
			Stop: &gtfsrt.Stop{StopId: proto.String(id), StopLat: lat, StopLon: lon},
		}
	}
	raw, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{
			payload("valid", proto.Float32(0), proto.Float32(-180)),
			payload("missing-latitude", nil, proto.Float32(20)),
			payload("invalid-latitude", proto.Float32(95), proto.Float32(20)),
			payload("invalid-longitude", proto.Float32(20), proto.Float32(float32(math.Inf(1)))),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := ParseRealtime(raw, nil)
	if err != nil || len(snapshot.StopEntities) != 4 {
		t.Fatalf("raw stop payloads should be retained: %+v, %v", snapshot, err)
	}
	catalog := NewRealtimeStopCatalog(nil, snapshot)
	valid, found := catalog.Lookup("valid")
	if lat, lon, ok := valid.Coordinates(); !found || !ok || lat != 0 || lon != -180 {
		t.Fatalf("valid stop on the equator was lost: %+v, coordinates %v %v %t", valid, lat, lon, ok)
	}
	for _, id := range []string{"missing-latitude", "invalid-latitude", "invalid-longitude"} {
		ref, found := catalog.Lookup(id)
		if !found {
			t.Errorf("catalog lost the stop reference %q", id)
		} else if _, _, ok := ref.Coordinates(); ok {
			t.Errorf("catalog returned unplottable coordinates for %q", id)
		}
	}
	static := Stop{Latitude: proto.Float64(47.625), Longitude: proto.Float64(-122.5)}
	if lat, lon, ok := (StopReference{Scheduled: &static}).Coordinates(); !ok || lat != 47.625 || lon != -122.5 {
		t.Errorf("scheduled stop coordinates = %v %v %t", lat, lon, ok)
	}
	static.Longitude = nil
	if _, _, ok := (StopReference{Scheduled: &static}).Coordinates(); ok {
		t.Error("scheduled stop returned only one coordinate")
	}
}
