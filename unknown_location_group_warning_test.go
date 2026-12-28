package gtfs

import (
	"strings"
	"testing"
)

func TestUnknownFlexLocationGroupMembershipIsReported(t *testing.T) {
	data := newFlexZipBuilder().
		add("location_group_stops.txt", "location_group_id,stop_id", "unlisted_group,stop_1", "group_1,stop_2").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{StopTimes: StopTimesNone})
	if err != nil {
		t.Fatal(err)
	}
	group := feed.LocationGroups[0]
	if len(group.Stops) != 1 || group.Stops[0].Id != "stop_2" {
		t.Fatalf("group members = %+v, want stop_2 only", group.Stops)
	}
	for _, warning := range feed.Warnings {
		if warning.File == "location_group_stops.txt" && warning.RowNumber == 1 &&
			strings.Contains(warning.Kind.Error(), "unlisted_group") && strings.Contains(warning.Kind.Error(), "stop_1") {
			return
		}
	}
	t.Fatalf("warnings = %+v, want the rejected location-group membership", feed.Warnings)
}
