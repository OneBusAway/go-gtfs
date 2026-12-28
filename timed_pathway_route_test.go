package gtfs

import (
	"testing"
	"time"
)

func TestFastestPathwayRouteUsesTravelTimes(t *testing.T) {
	feed := parsePathwaysFeed(t, pathwayStops,
		"pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional,traversal_time",
		"slow,E,B,1,1,180",
		"elevator,E,N,5,1,30",
		"gate,N,B,6,0,20",
		"untimed,E,B,1,1,",
	)
	stops := stopsByID(feed.Stops)
	from, to := stops["E"], stops["B"]
	if path, ok := feed.PathwayRoute(from, to, nil); !ok || len(path) != 1 || path[0].Pathway.Id != "slow" {
		t.Fatalf("fixture needs a slow direct route, got %v", path)
	}
	route, duration, ok := feed.FastestPathwayRoute(from, to, nil)
	if !ok || len(route) != 2 || route[0].Pathway.Id != "elevator" || route[1].Pathway.Id != "gate" ||
		duration != 50*time.Second {
		t.Fatalf("route %v took %v, want elevator and gate in 50 seconds", route, duration)
	}
	route, duration, ok = feed.FastestPathwayRoute(to, from, nil)
	if !ok || len(route) != 1 || route[0].Pathway.Id != "slow" || duration != 180*time.Second {
		t.Fatalf("reverse route %v took %v, want slow in 180 seconds", route, duration)
	}
	route, duration, ok = feed.FastestPathwayRoute(from, to, func(step PathwayStep) bool {
		return step.Pathway.Id == "untimed"
	})
	if ok || len(route) != 0 || duration != 0 {
		t.Fatalf("guessed travel time for untimed route: %v, %v", route, duration)
	}
}
