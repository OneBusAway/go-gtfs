package gtfs

import (
	"slices"
	"time"
)

// FareLegQuery describes a leg for GTFS Fares V2 rule selection. Give the
// scheduled fare validation times in the respective stop or agency timezones.
// A zero time cannot match a rule that requires a timeframe.
type FareLegQuery struct {
	NetworkID string
	FromStop  *Stop
	ToStop    *Stop
	Departure time.Time
	Arrival   time.Time
}

type fareLegBlankFields struct {
	network, fromArea, toArea bool
}

// MatchingFareLegRules returns the applicable rules in feed order. With a
// rule_priority column, any empty network or area is allowed and only the
// highest-priority matches are returned. Otherwise exact matches win and
// empty fields cover only networks and areas that their column leaves unnamed.
func (feed *Static) MatchingFareLegRules(leg FareLegQuery) []FareLegRule {
	fromGroups := matchingTimeframeGroups(feed.Timeframes, leg.Departure)
	toGroups := matchingTimeframeGroups(feed.Timeframes, leg.Arrival)
	if slices.ContainsFunc(feed.FareLegRules, func(rule FareLegRule) bool { return rule.RulePriority != nil }) {
		return matchingFareLegRules(feed.FareLegRules, leg, fareLegBlankFields{true, true, true}, fromGroups, toGroups)
	}

	exact := fareLegBlankFields{
		network:  leg.NetworkID == "",
		fromArea: !slices.ContainsFunc(feed.Areas, func(area Area) bool { return area.Contains(leg.FromStop) }),
		toArea:   !slices.ContainsFunc(feed.Areas, func(area Area) bool { return area.Contains(leg.ToStop) }),
	}
	if matches := matchingFareLegRules(feed.FareLegRules, leg, exact, fromGroups, toGroups); len(matches) != 0 {
		return matches
	}

	fallback := fareLegBlankFields{true, true, true}
	for _, rule := range feed.FareLegRules {
		if rule.Network != nil && rule.Network.Id == leg.NetworkID {
			fallback.network = false
		}
		if rule.FromArea != nil && rule.FromArea.Contains(leg.FromStop) {
			fallback.fromArea = false
		}
		if rule.ToArea != nil && rule.ToArea.Contains(leg.ToStop) {
			fallback.toArea = false
		}
	}
	return matchingFareLegRules(feed.FareLegRules, leg, fallback, fromGroups, toGroups)
}

func matchingTimeframeGroups(timeframes []Timeframe, at time.Time) map[string]bool {
	groups := map[string]bool{}
	if !at.IsZero() {
		for _, timeframe := range timeframes {
			if timeframe.Contains(at) {
				groups[timeframe.GroupId] = true
			}
		}
	}
	return groups
}

func matchingFareLegRules(rules []FareLegRule, leg FareLegQuery, blank fareLegBlankFields, fromGroups, toGroups map[string]bool) []FareLegRule {
	var matches []FareLegRule
	var best int32
	for _, rule := range rules {
		if !matchesFareLeg(rule, leg, blank) ||
			(rule.FromTimeframeGroupId != "" && !fromGroups[rule.FromTimeframeGroupId]) ||
			(rule.ToTimeframeGroupId != "" && !toGroups[rule.ToTimeframeGroupId]) {
			continue
		}
		var priority int32
		if rule.RulePriority != nil {
			priority = *rule.RulePriority
		}
		if len(matches) == 0 || priority > best {
			matches = matches[:0]
			best = priority
		}
		if priority == best {
			matches = append(matches, rule)
		}
	}
	return matches
}

func matchesFareLeg(rule FareLegRule, leg FareLegQuery, blank fareLegBlankFields) bool {
	network := (rule.Network == nil && blank.network) || (rule.Network != nil && rule.Network.Id == leg.NetworkID)
	from := (rule.FromArea == nil && blank.fromArea) || (rule.FromArea != nil && rule.FromArea.Contains(leg.FromStop))
	to := (rule.ToArea == nil && blank.toArea) || (rule.ToArea != nil && rule.ToArea.Contains(leg.ToStop))
	return network && from && to
}
