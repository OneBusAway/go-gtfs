package gtfs

import (
	"math"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSliceShapeByDistance(t *testing.T) {
	data := newZipBuilderWithDefaults().add("shapes.txt",
		"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
		"segment,10,179,1,0",
		"segment,20,-179,2,10",
		"segment,30,-177,3,20",
	).build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil || len(feed.Shapes) != 1 {
		t.Fatalf("shape fixture: %v, %v", feed.Shapes, err)
	}
	shape := feed.Shapes[0]
	got, err := shape.SliceByDistance(5, 15)
	if err != nil {
		t.Fatal(err)
	}
	want := []ShapePoint{
		{Latitude: 15, Longitude: 180, Distance: ptr(5.0)},
		{Latitude: 20, Longitude: -179, Distance: ptr(10.0)},
		{Latitude: 25, Longitude: -178, Distance: ptr(15.0)},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("clipped shape (-want +got):\n%s", diff)
	}
	full, err := shape.SliceByDistance(0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(shape.Points, full); diff != "" {
		t.Errorf("clipping at measured boundaries (-want +got):\n%s", diff)
	}
	*full[1].Distance = 14
	if *shape.Points[1].Distance != 10 {
		t.Fatal("result distance aliases the source shape")
	}
}

func TestSliceShapeByDistanceRejectsUnusableRanges(t *testing.T) {
	points := []ShapePoint{{Distance: ptr(0.0)}, {Distance: ptr(10.0)}}
	valid := Shape{Points: points}
	for _, tt := range []struct {
		name       string
		shape      Shape
		start, end float64
	}{
		{"inverted", valid, 8, 7},
		{"outside", valid, 5, 11},
		{"empty", valid, 5, 5},
		{"nonfinite", valid, 0, math.Inf(1)},
		{"missing measure", Shape{Points: []ShapePoint{points[0], {}}}, 0, 5},
		{"descending", Shape{Points: []ShapePoint{points[1], points[0]}}, 0, 5},
		{"invalid coordinate", Shape{Points: []ShapePoint{points[0], {Latitude: math.NaN(), Distance: ptr(10.0)}}}, 0, 5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := tt.shape.SliceByDistance(tt.start, tt.end); err == nil || got != nil {
				t.Fatalf("SliceByDistance returned %v, %v, want an error and no result", got, err)
			}
		})
	}
}
