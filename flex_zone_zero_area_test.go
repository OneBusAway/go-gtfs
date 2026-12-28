package gtfs

import (
	"strings"
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestStaticFlexZoneMustEncloseAnArea(t *testing.T) {
	const zones = `{"type":"FeatureCollection","features":[
		{"type":"Feature","id":"line","geometry":{"type":"Polygon","coordinates":[[[1,1],[2,2],[3,3],[1,1]]]}},
		{"type":"Feature","id":"decimal-line","geometry":{"type":"Polygon","coordinates":[[[-122.3,47.6],[-122.2,47.7],[-122.1,47.8],[-122.3,47.6]]]}},
		{"type":"Feature","id":"tiny-square","geometry":{"type":"Polygon","coordinates":[[[-122.3,47.6],[-122.2999999,47.6],[-122.2999999,47.6000001],[-122.3,47.6000001],[-122.3,47.6]]]}},
		{"type":"Feature","id":"square","geometry":{"type":"Polygon","coordinates":[
			[[-122.4,47.5],[-122,47.5],[-122,47.9],[-122.4,47.9],[-122.4,47.5]],
			[[-122.3,47.6],[-122.2,47.7],[-122.1,47.8],[-122.3,47.6]]
		]}}
	]}`
	feed, err := ParseStatic(newFlexZipBuilder().add("locations.geojson", zones).build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wantLocations := map[string]bool{"tiny-square": true, "square": true}
	for _, zone := range feed.Locations {
		if !wantLocations[zone.Id] {
			t.Errorf("unexpected collapsed zone %q", zone.Id)
			continue
		}
		delete(wantLocations, zone.Id)
		if zone.Id == "square" && (len(zone.Geometry.Polygons[0]) != 1 || !zone.Geometry.Contains(-122.2, 47.7)) {
			t.Error("valid square did not retain service at the collapsed hole")
		}
	}
	if len(wantLocations) != 0 {
		t.Errorf("valid locations missing: %v", wantLocations)
	}
	wantWarnings := map[string]string{
		"line": "does not enclose an area", "decimal-line": "does not enclose an area",
		"square": "dropped hole",
	}
	for _, warning := range feed.Warnings {
		kind, ok := warning.Kind.(warnings.LocationInvalidGeometry)
		if !ok {
			continue
		}
		if reason, expected := wantWarnings[kind.LocationID]; expected && strings.Contains(kind.Reason, reason) {
			delete(wantWarnings, kind.LocationID)
		}
	}
	if len(wantWarnings) != 0 {
		t.Errorf("missing geometry warnings: %v", wantWarnings)
	}
}
