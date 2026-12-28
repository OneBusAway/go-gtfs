package gtfs

import "testing"

func TestNearbyStopsFiltersBeforeApplyingLimit(t *testing.T) {
	file := newZipBuilderWithDefaults().add("stops.txt",
		"stop_id,stop_name,stop_lat,stop_lon,parent_station,location_type,wheelchair_boarding",
		"closest,Near inaccessible stop,47.61,-122.33,,0,2",
		"unknown,Unknown access,47.6101,-122.33,,0,0",
		"S,Accessible station,47.6105,-122.33,,1,1",
		"P,Platform at accessible station,47.6105,-122.33,S,0,0",
	).build()
	feed, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	index := NewStopIndex(feed)
	unfiltered := index.Nearby(47.61, -122.33, 100, 1)
	if len(unfiltered) != 1 || unfiltered[0].Stop.Id != "closest" {
		t.Fatal("fixture needs an inaccessible nearest stop")
	}
	usable := func(stop *Stop) bool { return stop.EffectiveWheelchairBoarding() == WheelchairBoarding_Possible }
	got := index.NearbyWhere(47.61, -122.33, 100, 1, usable)
	if len(got) != 1 || got[0].Stop.Id != "P" {
		t.Fatalf("accessible matches = %+v, want the platform", got)
	}
	if got := index.NearbyWhere(47.61, -122.33, 20, 1, usable); len(got) != 0 {
		t.Fatalf("radius must still apply when filtering, got %+v", got)
	}
}
