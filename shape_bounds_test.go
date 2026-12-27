package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestShapeBoundsAcrossAntimeridian(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
			"cross,51,179,1", "cross,52,-179,2", "cross,53,-178,3",
			"local,40,-73,1", "local,41,-74,2").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]ShapeBounds{
		"cross": {South: 51, North: 53, West: 179, East: -178},
		"local": {South: 40, North: 41, West: -74, East: -73},
	}
	for _, shape := range feed.Shapes {
		bounds, ok := shape.Bounds()
		if !ok || bounds != want[shape.ID] {
			t.Errorf("shape %s bounds = %+v, %t; want %+v", shape.ID, bounds, ok, want[shape.ID])
		}
		delete(want, shape.ID)
	}
	if len(want) != 0 {
		t.Fatalf("fixture did not parse shapes %v", want)
	}
	if _, ok := (Shape{}).Bounds(); ok {
		t.Error("reported bounds for an empty shape")
	}
}

func TestRealtimeShapeBoundsAcrossAntimeridian(t *testing.T) {
	points := []ShapePoint{{Latitude: 51, Longitude: 180}, {Latitude: 52, Longitude: -179}}
	encoded, err := EncodeRealtimeShape(Shape{ID: "detour", Points: points})
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeRealtimeShape(&gtfsrt.Shape{ShapeId: encoded.ShapeId, EncodedPolyline: encoded.EncodedPolyline})
	if err != nil {
		t.Fatal(err)
	}
	want := ShapeBounds{South: 51, North: 52, West: -180, East: -179}
	if got, ok := decoded.Bounds(); !ok || got != want {
		t.Fatalf("bounds = %+v, %t; want %+v", got, ok, want)
	}
}
