package gtfs

// FareJourneyLeg represents one ride in a journey, between its boarding and
// alighting stops. Use route and stop pointers from the parsed feed.
type FareJourneyLeg struct {
	Route  *Route
	Board  *Stop
	Alight *Stop
}

// EffectiveFareLegs groups consecutive rides according to fare_leg_join_rules.
// Each group is a view of the input rides in journey order. A group's first
// and last ride supply its boarding and alighting events for fare matching.
func (feed *Static) EffectiveFareLegs(legs []FareJourneyLeg) [][]FareJourneyLeg {
	if len(legs) == 0 {
		return nil
	}
	var groups [][]FareJourneyLeg
	start := 0
	for i := 1; i < len(legs); i++ {
		if !feed.joinsFareLegs(legs[i-1], legs[i]) {
			groups = append(groups, legs[start:i:i])
			start = i
		}
	}
	return append(groups, legs[start:len(legs):len(legs)])
}

func (feed *Static) joinsFareLegs(from, to FareJourneyLeg) bool {
	if from.Route == nil || to.Route == nil || from.Alight == nil || to.Board == nil ||
		!isStopOrStation(from.Alight) || !isStopOrStation(to.Board) {
		return false
	}
	for _, rule := range feed.FareLegJoinRules {
		if rule.FromNetwork == nil || rule.ToNetwork == nil ||
			rule.FromNetwork != from.Route.Network || rule.ToNetwork != to.Route.Network {
			continue
		}
		if rule.FromStop == nil && rule.ToStop == nil {
			if fareInterchange(from.Alight) == fareInterchange(to.Board) {
				return true
			}
		} else if fareJoinStopMatches(rule.FromStop, from.Alight) && fareJoinStopMatches(rule.ToStop, to.Board) {
			return true
		}
	}
	return false
}

func fareInterchange(stop *Stop) *Stop {
	if stop.Type == StopType_Stop && stop.Parent != nil && stop.Parent.Type == StopType_Station {
		return stop.Parent
	}
	return stop
}

func fareJoinStopMatches(rule, stop *Stop) bool {
	return rule != nil && (rule == stop || (rule.Type == StopType_Station && fareInterchange(stop) == rule))
}
