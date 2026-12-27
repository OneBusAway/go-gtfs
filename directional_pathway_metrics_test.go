package gtfs

import "testing"

func TestPathwayStepMetricsFollowDirectionOfTravel(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon,location_type,parent_station",
			"S,Station,40,-70,1,", "A,Entrance,40,-70,2,S", "N,Landing,,,3,S", "B,Platform,40.1,-70.1,0,S").
		add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional,stair_count,max_slope",
			"stairs,A,N,2,1,12,", "ramp,N,B,1,1,,0.05").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	a, b := &feed.Stops[1], &feed.Stops[3]
	forward, forwardOK := feed.PathwayRoute(a, b, nil)
	reverse, reverseOK := feed.PathwayRoute(b, a, nil)
	if !forwardOK || !reverseOK || len(forward) != 2 || len(reverse) != 2 {
		t.Fatalf("paths = %+v, %+v", forward, reverse)
	}
	if count, ok := forward[0].StairCount(); !ok || count != 12 {
		t.Errorf("forward stairs = %d, %t; want 12", count, ok)
	}
	if count, ok := reverse[1].StairCount(); !ok || count != -12 {
		t.Errorf("reverse stairs = %d, %t; want -12", count, ok)
	}
	if slope, ok := forward[1].Slope(); !ok || slope != 0.05 {
		t.Errorf("forward slope = %v, %t; want +0.05", slope, ok)
	}
	if slope, ok := reverse[0].Slope(); !ok || slope != -0.05 {
		t.Errorf("reverse slope = %v, %t; want -0.05", slope, ok)
	}
	if _, ok := reverse[1].Slope(); ok {
		t.Error("reported a slope for the stairs without a published slope")
	}
}
