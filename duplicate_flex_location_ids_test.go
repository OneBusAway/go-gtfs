package gtfs

import (
	"testing"
)

func TestDuplicateFlexLocationID(t *testing.T) {
	const first = `{"type":"Feature","id":"zone","properties":{"stop_name":"First"},"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}`
	const second = `{"type":"Feature","id":"zone","properties":{"stop_name":"Second"},"geometry":{"type":"Polygon","coordinates":[[[2,2],[3,2],[3,3],[2,2]]]}}`
	input := []byte(`{"type":"FeatureCollection","features":[` + first + "," + second + "]}")
	locations, warnings, err := parseLocations(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(locations) != 1 || locations[0].Name != "First" || len(warnings) != 1 {
		t.Fatalf("want first polygon with one warning, got %+v and %v", locations, warnings)
	}
}
