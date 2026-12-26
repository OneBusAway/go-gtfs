package gtfs

import (
	"slices"
	"testing"
	"time"
)

func TestMatchingFareLegRulesPriorities(t *testing.T) {
	metro := &Network{Id: "metro"}
	zone := &Area{Id: "center"}
	station := &Stop{Id: "station", Type: StopType_Station, Areas: []*Area{zone}}
	platform := &Stop{Id: "platform", Type: StopType_Stop, Parent: station}
	day := time.Date(2026, time.December, 29, 0, 0, 0, 0, time.UTC)
	service := &Service{AddedDates: []time.Time{day}}
	feed := Static{
		Areas:      []Area{*zone},
		Timeframes: []Timeframe{{GroupId: "peak", StartTime: 8 * time.Hour, EndTime: 9 * time.Hour, Service: service}},
		FareLegRules: []FareLegRule{
			{FareProductId: "base", Network: metro, RulePriority: ptr(int32(0))},
			{FareProductId: "peak-card", FromArea: zone, FromTimeframeGroupId: "peak", RulePriority: ptr(int32(10))},
			{FareProductId: "peak-cash", FromArea: zone, FromTimeframeGroupId: "peak", RulePriority: ptr(int32(10))},
		},
	}
	leg := FareLegQuery{NetworkID: metro.Id, FromStop: platform, Departure: day.Add(8 * time.Hour)}
	if got := fareProductIDs(feed.MatchingFareLegRules(leg)); !slices.Equal(got, []string{"peak-card", "peak-cash"}) {
		t.Errorf("inherited station fare during peak = %v", got)
	}
	leg.Departure = day.Add(9 * time.Hour)
	if got := fareProductIDs(feed.MatchingFareLegRules(leg)); !slices.Equal(got, []string{"base"}) {
		t.Errorf("fare after peak = %v, want base", got)
	}
	leg.Departure = time.Time{}
	if got := fareProductIDs(feed.MatchingFareLegRules(leg)); !slices.Equal(got, []string{"base"}) {
		t.Errorf("fare with unknown validation time = %v, want base", got)
	}
}

func TestMatchingFareLegRulesLegacyFallBack(t *testing.T) {
	metro := &Network{Id: "metro"}
	center := &Area{Id: "center"}
	outer := &Area{Id: "outer"}
	centralStop := &Stop{Id: "central", Areas: []*Area{center}}
	outerStop := &Stop{Id: "outer", Areas: []*Area{outer}}
	feed := Static{
		Areas: []Area{*center, *outer},
		FareLegRules: []FareLegRule{
			{Network: metro, FromArea: center, ToArea: center, FareProductId: "center"},
			{FareProductId: "other"},
		},
	}
	leg := FareLegQuery{NetworkID: "metro", FromStop: centralStop, ToStop: centralStop}
	if got := fareProductIDs(feed.MatchingFareLegRules(leg)); !slices.Equal(got, []string{"center"}) {
		t.Errorf("exact fare = %v, want center", got)
	}
	leg.ToStop = outerStop
	if got := feed.MatchingFareLegRules(leg); len(got) != 0 {
		t.Errorf("blank network and origin cover only unnamed values, got %v", got)
	}
	leg = FareLegQuery{NetworkID: "shuttle", FromStop: outerStop, ToStop: outerStop}
	if got := fareProductIDs(feed.MatchingFareLegRules(leg)); !slices.Equal(got, []string{"other"}) {
		t.Errorf("fare for unnamed network and zones = %v, want other", got)
	}
}

func fareProductIDs(rules []FareLegRule) []string {
	ids := make([]string, 0, len(rules))
	for _, rule := range rules {
		ids = append(ids, rule.FareProductId)
	}
	return ids
}
