package gtfs

import (
	"strings"
	"testing"
)

func TestFlexServiceZoneCoordinateBounds(t *testing.T) {
	for _, coord := range []string{"[195,30]", "[-85,95]"} {
		feed := newFlexZipBuilder().add("locations.geojson", strings.Replace(flexZonesGeoJSON, "[-84.9,45.0]", coord, 1)).build()
		out, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Locations) != 1 || out.Locations[0].Id != "zone_b" {
			t.Errorf("coordinate %s: retained locations %+v", coord, out.Locations)
		}
	}
}
