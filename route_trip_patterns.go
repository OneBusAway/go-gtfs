package gtfs

import (
	"encoding/binary"
	"time"
)

// RouteTripPattern groups trips with the same direction and ordered visits.
// The first trip can be used to display the representative stop pattern.
type RouteTripPattern struct {
	DirectionID DirectionID
	Trips       []*ScheduledTrip
}

// RouteTripPatterns groups a route's trips by direction and their ordered
// stops or Flex places, including repeated visits. Patterns and trips within
// them follow their first appearance in the parsed feed. In stops-only mode
// the patterns use the fixed stops retained by that mode.
func (feed *Static) RouteTripPatterns(route *Route) []RouteTripPattern {
	return feed.routeTripPatterns(route, time.Time{})
}

// RouteTripPatternsOn groups the route's trips operating on the supplied
// service date, applying any calendar exceptions. It uses the same direction,
// visit ordering and stop-time parsing modes as RouteTripPatterns.
func (feed *Static) RouteTripPatternsOn(route *Route, date time.Time) []RouteTripPattern {
	if date.IsZero() {
		return nil
	}
	return feed.routeTripPatterns(route, date)
}

func (feed *Static) routeTripPatterns(route *Route, date time.Time) []RouteTripPattern {
	if route == nil {
		return nil
	}
	type patternKey struct {
		direction DirectionID
		visits    string
	}
	index := make(map[patternKey]int)
	var patterns []RouteTripPattern
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		if trip.Route != route || (!date.IsZero() && (trip.Service == nil || !trip.Service.ActiveOn(date))) {
			continue
		}
		visits := tripPatternVisits(trip)
		if len(visits) == 0 {
			continue
		}
		key := patternKey{direction: trip.DirectionId, visits: string(visits)}
		position, exists := index[key]
		if !exists {
			position = len(patterns)
			index[key] = position
			patterns = append(patterns, RouteTripPattern{DirectionID: trip.DirectionId})
		}
		patterns[position].Trips = append(patterns[position].Trips, trip)
	}
	return patterns
}

func tripPatternVisits(trip *ScheduledTrip) []byte {
	var visits []byte
	if len(trip.Stops) > 0 {
		for _, stop := range trip.Stops {
			if stop == nil {
				return nil
			}
			visits = appendPatternVisit(visits, 's', stop.Id)
		}
		return visits
	}
	for _, visit := range trip.StopTimes {
		group, zone := visit.LocationGroup(), visit.Location()
		switch {
		case visit.Stop != nil:
			visits = appendPatternVisit(visits, 's', visit.Stop.Id)
		case group != nil:
			visits = appendPatternVisit(visits, 'g', group.Id)
		case zone != nil:
			visits = appendPatternVisit(visits, 'z', zone.Id)
		default:
			return nil
		}
	}
	return visits
}

func appendPatternVisit(visits []byte, kind byte, id string) []byte {
	// Length prefixes keep distinct itineraries distinct even when IDs
	// include the characters a separator-based key would use.
	visits = append(visits, kind)
	visits = binary.AppendUvarint(visits, uint64(len(id)))
	return append(visits, id...)
}
