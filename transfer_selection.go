package gtfs

// MostSpecificTransfers returns the applicable transfers with the highest GTFS
// specificity for this ordered connection. A station rule includes its child
// platforms. Linked-trip rules with omitted stop IDs match without those stops.
// Use the trip and stop pointers from the parsed feed. If the feed publishes
// conflicting rules of the same specificity, all tied rows are returned in
// feed order. A nil result means no published rule applies.
func (feed *Static) MostSpecificTransfers(fromTrip, toTrip *ScheduledTrip, fromStop, toStop *Stop) []*Transfer {
	if fromTrip == nil || toTrip == nil {
		return nil
	}

	var matches []*Transfer
	best := -1
	for i := range feed.Transfers {
		transfer := &feed.Transfers[i]
		from := transferSideSpecificity(transfer.FromTrip, transfer.FromRoute, fromTrip)
		to := transferSideSpecificity(transfer.ToTrip, transfer.ToRoute, toTrip)
		if from < 0 || to < 0 || !transferStopMatches(transfer.From, fromStop) || !transferStopMatches(transfer.To, toStop) {
			continue
		}
		specificity := from + to
		if specificity < best {
			continue
		}
		if specificity > best {
			best = specificity
			matches = matches[:0]
		}
		matches = append(matches, transfer)
	}
	return matches
}

func transferStopMatches(rule, stop *Stop) bool {
	return rule == nil || rule == stop ||
		(rule.Type == StopType_Station && stop != nil && stop.Type == StopType_Stop && stop.Parent == rule)
}

func transferSideSpecificity(ruleTrip *ScheduledTrip, ruleRoute *Route, trip *ScheduledTrip) int {
	// One trip qualifier outranks even two route qualifiers. On the same
	// side, a trip qualifier takes precedence over a redundant route.
	switch {
	case ruleTrip != nil && ruleTrip == trip:
		return 3
	case ruleTrip != nil:
		return -1
	case ruleRoute != nil && ruleRoute == trip.Route:
		return 1
	case ruleRoute != nil:
		return -1
	default:
		return 0
	}
}
