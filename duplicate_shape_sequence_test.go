package gtfs

import (
	"bytes"
	"slices"
	"testing"
)

func TestDuplicateShapeSequenceKeepsFirstPoint(t *testing.T) {
	input := newZipBuilderWithDefaults().add("shapes.txt",
		"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
		"river,47,-122,1,0",
		"hill,47.1,-122.1,1,0",
		"river,47.2,-122.2,3,10",
		"river,48,-123,01,500",
	).build()
	assertShape := func(shape Shape) {
		t.Helper()
		want := []float64{47, 47.2}
		if shape.ID == "hill" {
			want = []float64{47.1}
		}
		var latitudes []float64
		for _, point := range shape.Points {
			latitudes = append(latitudes, point.Latitude)
		}
		if !slices.Equal(latitudes, want) {
			t.Errorf("shape %s latitudes %v, want %v", shape.ID, latitudes, want)
		}
	}
	feed, err := ParseStatic(input, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Shapes) != 2 {
		t.Fatalf("got %d shapes, want two", len(feed.Shapes))
	}
	for _, shape := range feed.Shapes {
		assertShape(shape)
	}
	stream, err := ParseStaticStream(bytes.NewReader(input), int64(len(input)), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	emitted := 0
	if err := stream.EachShape(func(shape Shape) error {
		emitted++
		assertShape(shape)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if emitted != 2 {
		t.Errorf("stream emitted %d shapes, want two", emitted)
	}
}
