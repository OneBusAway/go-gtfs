package gtfs

import "testing"

func TestPathwayRouteToStreetFindsReachableExit(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon,location_type,parent_station,stop_access",
			"S,Station,40,-70,1,,", "A,Entry only,40,-70,2,S,", "N,Landing,,,3,S,",
			"E,Street exit,40.2,-70.2,2,S,", "P,Platform,40.1,-70.1,0,S,0", "D,Street platform,40.3,-70.3,0,S,1").
		add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional,signposted_as",
			"entry,A,P,6,0,Platform", "hall,P,N,1,1,Concourse", "exit,N,E,7,0,Street").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	from := &feed.Stops[4]
	got, ok := feed.PathwayRouteToStreet(from, nil)
	if !ok || len(got) != 2 || got[1].To.Id != "E" || got[1].Sign != "Street" {
		t.Fatalf("street route = %+v, %t; want the signed exit to E", got, ok)
	}
	if _, ok := feed.PathwayRouteToStreet(from, func(step PathwayStep) bool { return step.Pathway.Id != "exit" }); ok {
		t.Error("reported a street route when the only exit is unavailable")
	}
	if steps, ok := feed.PathwayRouteToStreet(&feed.Stops[5], nil); !ok || len(steps) != 0 {
		t.Errorf("street-access platform has route = %+v, %t; want no internal steps", steps, ok)
	}
}
