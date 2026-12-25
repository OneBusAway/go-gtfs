package gtfs

import (
	"testing"
)

func TestUniqueFlexGroupMembers(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("location_groups.txt", "location_group_id", "zone1", "zone2").
		add("location_group_stops.txt", "location_group_id,stop_id", "zone1,stop_id", "zone1,stop_id", "zone2,stop_id").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.LocationGroups) != 2 || len(out.LocationGroups[0].Stops) != 1 || len(out.LocationGroups[1].Stops) != 1 || len(out.Warnings) != 1 {
		t.Fatalf("each group should contain the stop once, with a warning, got %+v and %v", out.LocationGroups, out.Warnings)
	}
}
