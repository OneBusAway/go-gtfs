package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestPathwaysWarnOnParentPlatformWithBoardingAreas(t *testing.T) {
	file := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,location_type,parent_station,stop_lat,stop_lon",
			"S,Station,1,,47,-122", "P,Platform,0,S,47,-122",
			"E,Entrance,2,S,47,-122", "B,Boarding area,4,P,47,-122").
		add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional",
			"invalid-to,E,P,1,1", "invalid-from,P,E,1,1", "legitimate,E,B,1,1").
		build()
	feed, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Pathways) != 3 || feed.Pathways[2].Id != "legitimate" {
		t.Errorf("got %d pathways, want all three published edges", len(feed.Pathways))
	}
	if len(feed.Warnings) != 2 {
		t.Fatalf("want a warning for each platform endpoint, got %+v", feed.Warnings)
	}
	for i, id := range []string{"invalid-to", "invalid-from"} {
		if warning := feed.Warnings[i].Kind; warning != (warnings.PathwayPlatformWithBoardingAreas{PathwayID: id, StopID: "P"}) {
			t.Errorf("warning %d = %+v, want invalid pathway %q", i, feed.Warnings[i], id)
		}
	}
}
