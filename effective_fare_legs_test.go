package gtfs

import (
	"slices"
	"testing"
)

func TestEffectiveFareLegs(t *testing.T) {
	feed := parseFaresV2Feed(t, transferRuleFiles(map[string][]string{
		"stops.txt":               {"stop_id,location_type,parent_station", "A,0,", "S,1,", "S1,0,S", "S2,0,S", "T,1,", "T1,0,T", "U,1,", "U1,0,U", "B,0,"},
		"routes.txt":              {"route_id,route_type,network_id", "route_id,3,n1", "r2,3,n2", "r3,3,n3"},
		"fare_leg_join_rules.txt": {"from_network_id,to_network_id,from_stop_id,to_stop_id", "n1,n2,,", "n2,n3,T,U"},
	}))
	if len(feed.FareLegJoinRules) != 2 {
		t.Fatalf("join rules = %+v", feed.FareLegJoinRules)
	}
	routes := make(map[string]*Route, len(feed.Routes))
	for i := range feed.Routes {
		routes[feed.Routes[i].Id] = &feed.Routes[i]
	}
	stops := make(map[string]*Stop, len(feed.Stops))
	for i := range feed.Stops {
		stops[feed.Stops[i].Id] = &feed.Stops[i]
	}
	first := FareJourneyLeg{Route: routes["route_id"], Board: stops["A"], Alight: stops["S1"]}
	second := FareJourneyLeg{Route: routes["r2"], Board: stops["S2"], Alight: stops["T1"]}
	third := FareJourneyLeg{Route: routes["r3"], Board: stops["U1"], Alight: stops["B"]}
	fourth := FareJourneyLeg{Route: routes["r2"], Board: stops["B"], Alight: stops["A"]}
	wrongStation := second
	wrongStation.Board = stops["U1"]
	wrongOverride := third
	wrongOverride.Board = stops["S2"]
	unknownStop := second
	unknownStop.Board = nil
	reverse := FareJourneyLeg{Route: routes["r2"], Board: stops["B"], Alight: stops["S2"]}
	returnLeg := FareJourneyLeg{Route: routes["route_id"], Board: stops["S1"], Alight: stops["A"]}

	for _, tt := range []struct {
		name  string
		legs  []FareJourneyLeg
		sizes []int
	}{
		{"no legs", nil, nil},
		{"consecutive default and cross-station joins", []FareJourneyLeg{first, second, third, fourth}, []int{3, 1}},
		{"default join needs same station", []FareJourneyLeg{first, wrongStation}, []int{1, 1}},
		{"override needs selected station", []FareJourneyLeg{second, wrongOverride}, []int{1, 1}},
		{"join is directional", []FareJourneyLeg{reverse, returnLeg}, []int{1, 1}},
		{"missing interchange stop", []FareJourneyLeg{first, unknownStop}, []int{1, 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var sizes []int
			for _, leg := range feed.EffectiveFareLegs(tt.legs) {
				sizes = append(sizes, len(leg))
			}
			if !slices.Equal(sizes, tt.sizes) {
				t.Fatalf("group sizes = %v, want %v", sizes, tt.sizes)
			}
			if !slices.Equal(slices.Concat(feed.EffectiveFareLegs(tt.legs)...), tt.legs) {
				t.Fatal("effective legs did not preserve the journey")
			}
		})
	}
}
