package gtfs

import (
	"testing"
	"time"
)

func TestOverlappingFrequencyWindows(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("frequencies.txt", "trip_id,start_time,end_time,headway_secs",
		"trip_id,08:00:00,09:00:00,600", "trip_id,08:30:00,09:30:00,900", "trip_id,09:00:00,10:00:00,300").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got := out.Trips[0].Frequencies
	if len(got) != 2 || got[0].Headway != 10*time.Minute || got[1].Headway != 5*time.Minute || len(out.Warnings) != 1 {
		t.Fatalf("want first and adjacent windows with a warning, got %v and %v", got, out.Warnings)
	}
}
