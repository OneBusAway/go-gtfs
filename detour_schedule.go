package gtfs

import (
	"fmt"
	"math"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// TimedDetourVisit contains a detour visit and its scheduled arrival and
// departure offsets. An offset is nil when the feed does not establish it.
type TimedDetourVisit struct {
	DetourVisit
	Arrival   *time.Duration
	Departure *time.Duration
}

// DetourStopTimes applies the published travel times and propagated delays to
// a scheduled detour. It uses the original trip template's service offsets.
// Replacement stops have an arrival when the feed supplies travel_time_to_stop
// and no departure offset. It leaves missing times for the caller to handle.
func (trip *ScheduledTrip) DetourStopTimes(modifications ...*gtfsrt.TripModifications_Modification) ([]TimedDetourVisit, error) {
	spans, err := trip.detourSpans(modifications, true)
	if err != nil {
		return nil, err
	}
	visits := make([]TimedDetourVisit, 0, len(trip.StopTimes))
	var delay time.Duration
	cursor := 0
	appendScheduled := func(end int) error {
		for i := cursor; i < end; i++ {
			visit := &trip.StopTimes[i]
			var arrival, departure *time.Duration
			if hasScheduledDetourTime(visit) {
				arrival, departure = detourOffset(visit.ArrivalTime, delay), detourOffset(visit.DepartureTime, delay)
				if arrival == nil || departure == nil {
					return fmt.Errorf("detour timing at stop %q exceeds the supported duration", visit.Stop.Id)
				}
			}
			visits = append(visits, TimedDetourVisit{
				DetourVisit: DetourVisit{StopID: visit.Stop.Id, Scheduled: visit},
				Arrival:     arrival,
				Departure:   departure,
			})
		}
		return nil
	}
	for _, span := range spans {
		if err := appendScheduled(span.start); err != nil {
			return nil, err
		}
		for _, replacement := range span.stops {
			visit := TimedDetourVisit{DetourVisit: DetourVisit{StopID: replacement.GetStopId(), Replacement: replacement}}
			if replacement.TravelTimeToStop != nil {
				reference := trip.StopTimes[max(0, span.start-1)]
				if hasScheduledDetourTime(&reference) {
					travel := time.Duration(replacement.GetTravelTimeToStop()) * time.Second
					offset := detourOffset(reference.ArrivalTime, delay)
					if offset == nil {
						return nil, fmt.Errorf("detour reference timing at stop %q exceeds the supported duration", reference.Stop.Id)
					}
					visit.Arrival = detourOffset(*offset, travel)
					if visit.Arrival == nil {
						return nil, fmt.Errorf("detour timing at stop %q exceeds the supported duration", visit.StopID)
					}
				}
			}
			visits = append(visits, visit)
		}
		propagated := detourOffset(delay, span.delay)
		if propagated == nil {
			return nil, fmt.Errorf("cumulative detour delay exceeds the supported duration")
		}
		delay = *propagated
		cursor = span.end
	}
	if err := appendScheduled(len(trip.StopTimes)); err != nil {
		return nil, err
	}
	return visits, nil
}

func hasScheduledDetourTime(visit *ScheduledStopTime) bool {
	return !visit.TimesMissing && !visit.IsWindowed() && visit.ArrivalTime >= 0 && visit.DepartureTime >= 0
}

func detourOffset(offset, delay time.Duration) *time.Duration {
	if (delay > 0 && offset > math.MaxInt64-delay) || (delay < 0 && offset < math.MinInt64-delay) {
		return nil
	}
	shifted := offset + delay
	return &shifted
}
