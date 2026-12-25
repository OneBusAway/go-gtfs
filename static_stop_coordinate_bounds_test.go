package gtfs

import (
	"testing"
)

func TestStaticStopCoordinateBounds(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("stops.txt", "stop_id,stop_lat,stop_lon",
		"bad,91,-181", "valid,-90,180", "station,,").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stops := stopsByID(out.Stops)
	if len(stops) != 3 || stops["bad"].Latitude != nil || stops["bad"].Longitude != nil {
		t.Fatalf("bad coordinates should be unset on the retained stop: %+v", stops["bad"])
	}
	if valid := stops["valid"]; valid.Latitude == nil || *valid.Latitude != -90 || valid.Longitude == nil || *valid.Longitude != 180 {
		t.Errorf("valid boundary coordinates lost: %+v", valid)
	}
	if len(out.Warnings) != 2 {
		t.Errorf("want two coordinate warnings, got %v", out.Warnings)
	}
}
