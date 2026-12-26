package gtfs

// MatchingFaresV1ForRide returns the Fares V1 fares applicable to one ride on
// the given trip. Boarding and alighting are indexes in the trip's stop times,
// so a ride that passes the same stop twice can select the intended visit.
// Route and endpoint rules are alternatives for a fare. Every contains_id
// required by that fare must occur between the two visits, including endpoints.
// Results are in feed order. This method works with Fares V1 data. Use Fares V2
// when available, as recommended by GTFS.
func (feed *Static) MatchingFaresV1ForRide(trip *ScheduledTrip, boarding, alighting int) []*FareAttribute {
	if trip == nil || trip.Route == nil || boarding < 0 || alighting <= boarding || alighting >= len(trip.StopTimes) {
		return nil
	}
	origin := fareZone(trip.StopTimes[boarding].Stop)
	destination := fareZone(trip.StopTimes[alighting].Stop)
	zones := make(map[string]bool)
	for _, visit := range trip.StopTimes[boarding : alighting+1] {
		zone := fareZone(visit.Stop)
		if zone != "" {
			zones[zone] = true
		}
	}

	type fareConstraints struct {
		matchesScope bool
		missingZone  bool
	}
	constraints := make(map[*FareAttribute]fareConstraints)
	for _, rule := range feed.FareRules {
		c := constraints[rule.Fare]
		if (rule.Route == nil || rule.Route == trip.Route) &&
			(rule.OriginZoneId == "" || rule.OriginZoneId == origin) &&
			(rule.DestinationZoneId == "" || rule.DestinationZoneId == destination) {
			c.matchesScope = true
		}
		if rule.ContainsZoneId != "" && !zones[rule.ContainsZoneId] {
			c.missingZone = true
		}
		constraints[rule.Fare] = c
	}

	var fares []*FareAttribute
	for i := range feed.FareAttributes {
		fare := &feed.FareAttributes[i]
		if fare.Agency != nil && fare.Agency != trip.Route.Agency {
			continue
		}
		c, hasRules := constraints[fare]
		if !hasRules || (c.matchesScope && !c.missingZone) {
			fares = append(fares, fare)
		}
	}
	return fares
}

func fareZone(stop *Stop) string {
	if stop == nil {
		return ""
	}
	return stop.ZoneId
}
