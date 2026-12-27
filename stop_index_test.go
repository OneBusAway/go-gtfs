package gtfs

import (
	"math"
	"slices"
	"testing"
)

func TestStopIndexFindsNearbyBoardingStops(t *testing.T) {
	makeStop := func(id string, latitude, longitude float64) Stop {
		return Stop{Id: id, Latitude: &latitude, Longitude: &longitude}
	}
	station := makeStop("station", 0, 179.999)
	station.Type = StopType_Station
	entrance := makeStop("entrance", 0, 179.999)
	entrance.Type = StopType_EntranceOrExit
	feed := &Static{Stops: []Stop{
		station, entrance,
		makeStop("west", 0, -179.998),
		makeStop("east-b", 0, 179.995),
		makeStop("east-a", 0, 179.995),
		makeStop("far", 0.08, 179.999),
		makeStop("polar", 89.999, -160),
		makeStop("invalid", math.NaN(), 179.999),
		{Id: "missing"},
	}}
	index := NewStopIndex(feed)
	first := index.Nearby(0, 179.999, 1000, 2)
	if len(first) != 2 || first[0].Stop.Id != "west" || first[1].Stop.Id != "east-a" {
		t.Fatalf("nearby stops = %+v, want west then east-a", first)
	}
	if first[0].DistanceMeters < 330 || first[0].DistanceMeters > 340 {
		t.Errorf("cross-dateline distance = %f metres", first[0].DistanceMeters)
	}
	var ids []string
	for _, match := range index.Nearby(0, 179.999, 1000, 20) {
		ids = append(ids, match.Stop.Id)
	}
	if want := []string{"west", "east-a", "east-b"}; !slices.Equal(ids, want) {
		t.Errorf("nearby stops = %v, want %v", ids, want)
	}
	if got := index.Nearby(89.999, 160, 100, 10); len(got) != 1 || got[0].Stop.Id != "polar" {
		t.Errorf("nearby polar stop = %+v, want polar", got)
	}
	if got := index.Nearby(0, 179.995, 0, 3); len(got) != 2 || got[0].DistanceMeters != 0 {
		t.Errorf("exact-coordinate matches = %+v, want two", got)
	}
	seam := NewStopIndex(&Static{Stops: []Stop{makeStop("seam", 0, 180), makeStop("pole", 90, 60)}})
	if got := seam.Nearby(0, -180, 0, 1); len(got) != 1 || got[0].DistanceMeters != 0 {
		t.Errorf("antimeridian coordinate matches = %+v, want one", got)
	}
	if got := seam.Nearby(90, -170, 0, 1); len(got) != 1 || got[0].DistanceMeters != 0 {
		t.Errorf("same-pole coordinate matches = %+v, want one", got)
	}
	if got := index.Nearby(math.NaN(), 0, 100, 4); len(got) != 0 {
		t.Errorf("invalid query returned %+v", got)
	}
}
