package gtfs

import (
	"slices"
	"testing"
)

func TestPathwayRoute(t *testing.T) {
	feed := parsePathwaysFeed(t, pathwayStops,
		"pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional,signposted_as,reversed_signposted_as",
		"STAIRS,E,P,2,1,Direct to platform,Direct to street",
		"EL,E,N,5,1,To concourse,Street level",
		"GATE,N,P,6,0,To trains,",
	)
	stops := make(map[string]*Stop)
	for i := range feed.Stops {
		stops[feed.Stops[i].Id] = &feed.Stops[i]
	}
	stepFree := func(step PathwayStep) bool { return step.Pathway.Mode != PathwayMode_Stairs }

	if route, ok := feed.PathwayRoute(stops["E"], stops["P"], nil); !ok || len(route) != 1 || route[0].Pathway.Id != "STAIRS" {
		t.Errorf("direct route = %+v, %t", route, ok)
	}
	route, ok := feed.PathwayRoute(stops["E"], stops["P"], stepFree)
	if !ok {
		t.Fatal("elevator route missing")
	}
	var signs []string
	for _, step := range route {
		signs = append(signs, step.Sign)
	}
	if !slices.Equal(signs, []string{"To concourse", "To trains"}) {
		t.Errorf("elevator route signs = %v", signs)
	}
	if route, ok := feed.PathwayRoute(stops["P"], stops["E"], stepFree); ok || len(route) != 0 {
		t.Errorf("route went backwards through a one-way gate: %+v", route)
	}
	if route, ok := feed.PathwayRoute(stops["N"], stops["E"], nil); !ok || len(route) != 1 || route[0].Sign != "Street level" {
		t.Errorf("reverse signage route = %+v, %t", route, ok)
	}
	if route, ok := feed.PathwayRoute(stops["E"], stops["E"], nil); !ok || len(route) != 0 {
		t.Errorf("same-stop route = %+v, %t", route, ok)
	}
}
