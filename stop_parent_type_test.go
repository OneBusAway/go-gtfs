package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestStopParentLinkUsesRequiredLocationType(t *testing.T) {
	input := newZipBuilderWithDefaults().add("stops.txt",
		"stop_id,stop_name,location_type,parent_station,stop_timezone",
		"station,Station,1,,America/Los_Angeles",
		"platform,Platform,0,station,",
		"boarding,Boarding area,4,platform,",
		"bad-platform,Platform,0,platform,",
		"bad-entrance,Entrance,2,boarding,",
		"bad-station,Other station,1,station,America/New_York",
		"bad-area,Boarding area,4,station,",
	).build()
	feed, err := ParseStatic(input, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stops := stopsByID(feed.Stops)
	if stops["platform"].Parent != stops["station"] || stops["boarding"].Parent != stops["platform"] {
		t.Error("valid platform and boarding-area parents should be retained")
	}
	for _, id := range []string{"bad-platform", "bad-entrance", "bad-station", "bad-area"} {
		if stops[id].Parent != nil {
			t.Errorf("%s was attached to an invalid parent of type %v", id, stops[id].Parent.Type)
		}
	}
	if timezone := stops["bad-station"].EffectiveTimezone("UTC"); timezone != "America/New_York" {
		t.Errorf("independent station's timezone = %s, want America/New_York", timezone)
	}
	if len(feed.Warnings) != 4 {
		t.Fatalf("want one warning per invalid link, got %+v", feed.Warnings)
	}
	for i, id := range []string{"bad-platform", "bad-entrance", "bad-station", "bad-area"} {
		if warning, ok := feed.Warnings[i].Kind.(warnings.StopParentInvalid); !ok || warning.StopID != id {
			t.Errorf("warning %d = %+v, want invalid parent link for %q", i, feed.Warnings[i], id)
		}
	}
}
