package gtfs

import (
	"testing"
)

func TestShapePointBounds(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
		"line,47.5,-122.2,-1", "line,47.1,-122.1,0", "line,91,-122.3,1",
		"line,47.2,181,2", "line,47.3,-122.3,3").build()
	typed, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	streamed := streamedStatic(t, feed, ParseStaticOptions{})
	for _, out := range []*Static{typed, streamed} {
		if len(out.Shapes) != 1 || len(out.Shapes[0].Points) != 2 ||
			out.Shapes[0].Points[0].Latitude != 47.1 || out.Shapes[0].Points[1].Latitude != 47.3 {
			t.Errorf("expected only the two usable points, got %+v", out.Shapes)
		}
	}
}
