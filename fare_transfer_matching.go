package gtfs

import (
	"math"
	"time"
)

// FareTransferQuery describes consecutive transfers between effective fare
// legs. For a chain of transfers within one leg group, pass the first and
// last legs' scheduled fare-validation times and the number of transfers
// in that chain.
type FareTransferQuery struct {
	FromLegGroupID string
	ToLegGroupID   string
	TransferCount  int
	FirstDeparture time.Time
	FirstArrival   time.Time
	LastDeparture  time.Time
	LastArrival    time.Time
}

// MatchingFareTransferRules returns eligible GTFS-Fares V2 transfer rules
// in feed order. Blank groups apply to known groups left out on that side
// of the rule table. Among rules that cover the transfer count and timing,
// the smallest sufficient transfer allowance wins. Tied options remain
// available for the caller to evaluate against applicable fare products.
func (feed *Static) MatchingFareTransferRules(q FareTransferQuery) []FareTransferRule {
	if q.TransferCount < 1 || q.FromLegGroupID == "" || q.ToLegGroupID == "" {
		return nil
	}
	var knownFrom, knownTo bool
	for _, leg := range feed.FareLegRules {
		knownFrom = knownFrom || leg.LegGroupId == q.FromLegGroupID
		knownTo = knownTo || leg.LegGroupId == q.ToLegGroupID
	}
	if !knownFrom || !knownTo {
		return nil
	}

	var namedFrom, namedTo bool
	for _, rule := range feed.FareTransferRules {
		namedFrom = namedFrom || rule.FromLegGroupId == q.FromLegGroupID
		namedTo = namedTo || rule.ToLegGroupId == q.ToLegGroupID
	}

	best := int64(math.MaxInt64)
	var matches []FareTransferRule
	for _, rule := range feed.FareTransferRules {
		if rule.FromLegGroupId != q.FromLegGroupID && (rule.FromLegGroupId != "" || namedFrom) {
			continue
		}
		if rule.ToLegGroupId != q.ToLegGroupID && (rule.ToLegGroupId != "" || namedTo) {
			continue
		}

		capacity := int64(1)
		if rule.TransferCount != nil {
			capacity = int64(*rule.TransferCount)
			if capacity == -1 {
				capacity = math.MaxInt64
			}
		}
		if capacity < int64(q.TransferCount) || capacity > best ||
			!rule.WithinDurationLimit(q.FirstDeparture, q.FirstArrival, q.LastDeparture, q.LastArrival) {
			continue
		}
		if capacity < best {
			best = capacity
			matches = matches[:0]
		}
		matches = append(matches, rule)
	}
	return matches
}
