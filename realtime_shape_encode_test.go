package gtfs_test

import (
	"math"
	"testing"

	gtfs "github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
)

func TestEncodeRealtimeShape(t *testing.T) {
	shape := gtfs.Shape{ID: "west", Points: []gtfs.ShapePoint{
		{Latitude: 38.5, Longitude: -120.2},
		{Latitude: 40.7, Longitude: -120.95},
		{Latitude: 43.252, Longitude: -126.453},
	}}
	encoded, err := gtfs.EncodeRealtimeShape(shape)
	if err != nil {
		t.Fatal(err)
	}
	if encoded.GetShapeId() != "west" || encoded.GetEncodedPolyline() != "_p~iF~ps|U_ulLnnqC_mqNvxq`@" {
		t.Fatalf("encoded shape = %v", encoded)
	}
	shape.Points = []gtfs.ShapePoint{{Latitude: -42.987654, Longitude: -179.999997}, {Latitude: 42.987654, Longitude: 179.999997}, {Latitude: 42.987654, Longitude: 179.999997}}
	encoded, err = gtfs.EncodeRealtimeShape(shape)
	if err != nil {
		t.Fatal(err)
	}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: proto.String("detour-entity"), Shape: encoded}}, nil)
	if len(feed.Shapes) != 1 {
		t.Fatalf("decoded feed has %d shapes", len(feed.Shapes))
	}
	got, err := gtfs.DecodeRealtimeShape(feed.Shapes[0])
	if err != nil {
		t.Fatal(err)
	}
	want := gtfs.Shape{ID: "west", Points: []gtfs.ShapePoint{{Latitude: -42.98765, Longitude: -180}, {Latitude: 42.98765, Longitude: 180}, {Latitude: 42.98765, Longitude: 180}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("round trip (-want +got):\n%s", diff)
	}
}

func TestEncodeRealtimeShapeRejectsInvalidInput(t *testing.T) {
	for _, shape := range []gtfs.Shape{
		{Points: []gtfs.ShapePoint{{}, {Latitude: 1}}},
		{ID: "empty"},
		{ID: "one", Points: []gtfs.ShapePoint{{Latitude: 1}}},
		{ID: "bad latitude", Points: []gtfs.ShapePoint{{}, {Latitude: 90.000001}}},
		{ID: "bad longitude", Points: []gtfs.ShapePoint{{}, {Longitude: math.Inf(1)}}},
		{ID: "nan", Points: []gtfs.ShapePoint{{}, {Latitude: math.NaN()}}},
	} {
		if got, err := gtfs.EncodeRealtimeShape(shape); err == nil || got != nil {
			t.Errorf("invalid shape %q returned %v, %v", shape.ID, got, err)
		}
	}
}
