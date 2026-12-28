package gtfs

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// DetourVisit is a retained or inserted visit in a detour stop pattern.
// Scheduled points to an unchanged visit and Replacement to an added visit.
// Replacement stop IDs may refer to static or realtime stops.
type DetourVisit struct {
	StopID      string
	Scheduled   *ScheduledStopTime
	Replacement *gtfsrt.ReplacementStop
}

type detourSpan struct {
	start, end int // Half-open indexes in the original schedule.
	stops      []*gtfsrt.ReplacementStop
	delay      time.Duration
	delayOnly  bool
}

// DetourStopPattern applies the modifications selected for this run to the
// original fixed-stop schedule. An end selector replaces the inclusive span;
// without one, new visits are inserted before the start selector. A shape-only
// modification leaves the stop pattern as it was. The result carries the
// original visit or replacement payload without computing new times.
// Ambiguous selectors and overlapping modifications yield an error.
func (trip *ScheduledTrip) DetourStopPattern(modifications ...*gtfsrt.TripModifications_Modification) ([]DetourVisit, error) {
	spans, err := trip.detourSpans(modifications, false)
	if err != nil {
		return nil, err
	}
	visits := make([]DetourVisit, 0, len(trip.StopTimes))
	cursor := 0
	appendScheduled := func(end int) {
		for i := cursor; i < end; i++ {
			visit := &trip.StopTimes[i]
			visits = append(visits, DetourVisit{StopID: visit.Stop.Id, Scheduled: visit})
		}
	}
	for _, span := range spans {
		appendScheduled(span.start)
		for _, stop := range span.stops {
			visits = append(visits, DetourVisit{StopID: stop.GetStopId(), Replacement: stop})
		}
		cursor = span.end
	}
	appendScheduled(len(trip.StopTimes))
	return visits, nil
}

func (trip *ScheduledTrip) detourSpans(modifications []*gtfsrt.TripModifications_Modification, includeShapeDelays bool) ([]detourSpan, error) {
	for _, visit := range trip.StopTimes {
		if visit.Stop == nil {
			return nil, fmt.Errorf("trip %q has a visit without a fixed stop", trip.ID)
		}
	}
	if len(trip.StopTimes) == 0 {
		return nil, fmt.Errorf("trip %q has no scheduled stop times", trip.ID)
	}

	spans := make([]detourSpan, 0, len(modifications))
	for i, modification := range modifications {
		start, err := detourVisitIndex(trip.StopTimes, modification.GetStartStopSelector())
		if err != nil {
			return nil, fmt.Errorf("modification %d start: %w", i, err)
		}
		span := detourSpan{
			start: start, end: start, stops: modification.GetReplacementStops(),
			delay: time.Duration(modification.GetPropagatedModificationDelay()) * time.Second,
		}
		if selector := modification.GetEndStopSelector(); selector != nil {
			end, err := detourVisitIndex(trip.StopTimes, selector)
			if err != nil {
				return nil, fmt.Errorf("modification %d end: %w", i, err)
			}
			if end < start {
				return nil, fmt.Errorf("modification %d ends before it starts", i)
			}
			span.end = end + 1
		} else if len(span.stops) == 0 {
			if !includeShapeDelays || span.delay == 0 || start == len(trip.StopTimes)-1 {
				continue
			}
			// A shape-only delay starts at the stop after the selector.
			span.start, span.end = start+1, start+1
			span.delayOnly = true
		}
		for _, replacement := range span.stops {
			if replacement.GetStopId() == "" {
				return nil, fmt.Errorf("modification %d has a replacement without a stop ID", i)
			}
		}
		spans = append(spans, span)
	}

	slices.SortStableFunc(spans, func(a, b detourSpan) int {
		order := cmp.Compare(a.start, b.start)
		if order != 0 || a.delayOnly == b.delayOnly {
			return order
		}
		if a.delayOnly {
			return -1
		}
		return 1
	})
	cursor, previousStart := 0, -1
	for _, span := range spans {
		if span.start < cursor || (!span.delayOnly && span.start == previousStart) {
			return nil, fmt.Errorf("overlapping modifications at stop sequence %d", trip.StopTimes[span.start].StopSequence)
		}
		cursor = span.end
		if !span.delayOnly {
			previousStart = span.start
		}
	}
	return spans, nil
}

func detourVisitIndex(visits []ScheduledStopTime, selector *gtfsrt.StopSelector) (int, error) {
	id := selector.GetStopId()
	if selector == nil || (selector.StopSequence == nil && id == "") {
		return 0, fmt.Errorf("missing stop ID and sequence")
	}
	found := -1
	for i, visit := range visits {
		if (selector.StopSequence != nil && uint64(visit.StopSequence) != uint64(selector.GetStopSequence())) ||
			(id != "" && visit.Stop.Id != id) {
			continue
		}
		if found != -1 {
			return 0, fmt.Errorf("stop selector matches more than one visit")
		}
		found = i
	}
	if found < 0 {
		return 0, fmt.Errorf("stop selector does not match a visit")
	}
	return found, nil
}
