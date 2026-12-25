package gtfs

import (
	"testing"
)

func TestStaticStopCoordinateBounds(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("stops.txt", "stop_id,stop_lat,stop_lon",
		"bad,91,-181", "valid,-90,180", "malformed,NaN,-122.1", "station,,").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stops := stopsByID(out.Stops)
	if len(stops) != 4 || stops["bad"].Latitude != nil || stops["bad"].Longitude != nil {
		t.Fatalf("bad coordinates should be unset on the retained stop: %+v", stops["bad"])
	}
	if valid := stops["valid"]; valid.Latitude == nil || *valid.Latitude != -90 || valid.Longitude == nil || *valid.Longitude != 180 {
		t.Errorf("valid boundary coordinates lost: %+v", valid)
	}
	if malformed := stops["malformed"]; malformed.Latitude != nil || malformed.Longitude == nil || *malformed.Longitude != -122.1 {
		t.Errorf("an invalid latitude should preserve the valid longitude: %+v", malformed)
	}
	if len(out.Warnings) != 3 {
		t.Errorf("want three coordinate warnings, got %v", out.Warnings)
	}
}
