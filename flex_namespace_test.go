package gtfs

import (
	"fmt"
	"strings"
	"testing"
)

func TestFlexPlaceIDsCannotSilentlyOverlap(t *testing.T) {
	data := newFlexZipBuilder().add("locations.geojson", strings.Replace(flexZonesGeoJSON, "zone_a", "stop_1", 1)).add("location_groups.txt", "location_group_id,location_group_name", "group_1,Existing", "stop_1,Ambiguous").add("stop_times.txt", "trip_id,stop_sequence,stop_id,arrival_time,departure_time", "trip_id,0,stop_1,08:00:00,08:00:00").build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Warnings) != 2 || !strings.Contains(fmt.Sprint(feed.Warnings), "stop_1") {
		t.Fatalf("conflict warnings=%v", feed.Warnings)
	}
	if len(feed.Locations) != 2 || len(feed.LocationGroups) != 2 || feed.Trips[0].StopTimes[0].Stop != &feed.Stops[0] {
		t.Fatal("typed locations no longer available")
	}
}
