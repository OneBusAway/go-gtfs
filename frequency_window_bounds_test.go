package gtfs

import (
	"testing"
)

func TestFrequencyWindowBounds(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("frequencies.txt", "trip_id,start_time,end_time,headway_secs",
		"trip_id,07:00:00,09:00:00,600", "trip_id,10:00:00,09:00:00,600", "trip_id,10:00:00,10:00:00,600").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Trips) != 1 || len(out.Trips[0].Frequencies) != 1 {
		t.Fatalf("want only the valid window, got %+v", out.Trips)
	}
	if len(out.Warnings) != 2 {
		t.Errorf("want two row warnings, got %v", out.Warnings)
	}
}
