package gtfs_test

import (
	"testing"

	gtfs "github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
)

func TestDecodeRealtimeShape(t *testing.T) {
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: proto.String("entity-17"),
			Shape: &gtfsrt.Shape{
				ShapeId:         proto.String("detour-west"),
				EncodedPolyline: proto.String("_p~iF~ps|U_ulLnnqC_mqNvxq`@"),
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := gtfs.ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Shapes) != 1 {
		t.Fatalf("got %d shapes, want one", len(feed.Shapes))
	}
	got, err := gtfs.DecodeRealtimeShape(feed.Shapes[0])
	if err != nil {
		t.Fatal(err)
	}
	want := gtfs.Shape{ID: "detour-west", Points: []gtfs.ShapePoint{
		{Latitude: 38.5, Longitude: -120.2},
		{Latitude: 40.7, Longitude: -120.95},
		{Latitude: 43.252, Longitude: -126.453},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("decoded shape mismatch (-want +got):\n%s", diff)
	}
}

func TestDecodeRealtimeShapeInvalidGeometry(t *testing.T) {
	for _, tt := range []struct {
		name     string
		polyline string
	}{
		{"missing coordinates", ""},
		{"only one point", "??"},
		{"incomplete coordinate pair", "???"},
		{"incomplete delta", "??_"},
		{"invalid character", "??<?"},
		{"delta exceeds coordinate precision", "????______?"},
		{"latitude outside bounds", "_mljP???"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			shape := &gtfsrt.Shape{ShapeId: proto.String("invalid"), EncodedPolyline: proto.String(tt.polyline)}
			if got, err := gtfs.DecodeRealtimeShape(shape); err == nil || len(got.Points) != 0 {
				t.Errorf("invalid shape returned %+v, %v", got, err)
			}
		})
	}
}
