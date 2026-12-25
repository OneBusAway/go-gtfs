package gtfs

import (
	"testing"
)

func TestStaticStopParentCycles(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("stops.txt", "stop_id,location_type,parent_station",
		"self,0,self", "left,0,right", "right,0,left", "station,1,", "platform,0,station").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stops := stopsByID(out.Stops)
	for _, id := range []string{"self", "left", "right"} {
		if stops[id] == nil || stops[id].Parent != nil {
			t.Errorf("expected %s with no cyclic parent", id)
		}
	}
	if platform := stops["platform"]; platform == nil || platform.Parent == nil || platform.Parent.Id != "station" {
		t.Error("valid platform parent was lost")
	}
	if len(out.Warnings) != 3 {
		t.Errorf("want one warning per cyclic link, got %v", out.Warnings)
	}
}
