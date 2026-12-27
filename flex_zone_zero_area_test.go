package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestStaticFlexZoneMustEncloseAnArea(t *testing.T) {
	const zones = `{"type":"FeatureCollection","features":[
		{"type":"Feature","id":"line","geometry":{"type":"Polygon","coordinates":[[[1,1],[2,2],[3,3],[1,1]]]}},
		{"type":"Feature","id":"square","geometry":{"type":"Polygon","coordinates":[[[1,1],[3,1],[3,3],[1,3],[1,1]]]}}
	]}`
	feed, err := ParseStatic(newFlexZipBuilder().add("locations.geojson", zones).build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, zone := range feed.Locations {
		if zone.Id == "line" {
			t.Errorf("zero-area Flex zone parsed as eligible at its edge: %t", zone.Geometry.Contains(2, 2))
		}
	}
	if len(feed.Locations) != 1 || feed.Locations[len(feed.Locations)-1].Id != "square" {
		t.Errorf("locations = %+v, want only the valid square", feed.Locations)
	}
	for _, warning := range feed.Warnings {
		if kind, ok := warning.Kind.(warnings.LocationInvalidGeometry); ok && kind.LocationID == "line" {
			return
		}
	}
	t.Error("missing invalid geometry warning for the zero-area zone")
}
