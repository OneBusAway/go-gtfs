package gtfs

import (
	"slices"
	"time"
)

// ScheduledDeparture is one boardable visit to a stop. A frequency-based
// template can supply several departures, each with its own TripStart.
type ScheduledDeparture struct {
	Trip  *ScheduledTrip
	Visit *ScheduledStopTime
	Time  time.Time
	// TripStart is zero when the trip's first departure is unknown.
	TripStart time.Time
}

// ScheduledDeparturesAt returns a stop's scheduled departures on one service
// date in time order. Supply a stop from this feed and a date in the agency
// timezone. The offset interval [from, to) is measured from the GTFS service
// day's start and may extend past 24 hours. The supplied stop must be the
// exact boarding stop. A parent station does not include its platforms.
// Trips loaded with StopTimesStopsOnly have no departure times to query.
// Exact frequency windows produce scheduled runs. Terminal visits,
// headway-only service, and Flex windows are omitted.
func (feed *Static) ScheduledDeparturesAt(stop *Stop, date time.Time, from, to time.Duration) []ScheduledDeparture {
	if stop == nil || date.IsZero() || from < 0 || to <= from {
		return nil
	}
	base := ServiceTime(date, 0)
	var out []ScheduledDeparture
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		if trip.Service == nil || !trip.Service.ActiveOn(date) || len(trip.StopTimes) == 0 {
			continue
		}
		first := trip.StopTimes[0]
		for j := range trip.StopTimes[:len(trip.StopTimes)-1] {
			visit := &trip.StopTimes[j]
			if visit.Stop != stop || visit.PickupType == PickupDropOffPolicy_No || visit.IsWindowed() || visit.TimesMissing {
				continue
			}
			if len(trip.Frequencies) == 0 {
				if from <= visit.DepartureTime && visit.DepartureTime < to {
					var start time.Time
					if !first.TimesMissing && !first.IsWindowed() {
						start = base.Add(first.DepartureTime)
					}
					out = append(out, ScheduledDeparture{Trip: trip, Visit: visit, Time: base.Add(visit.DepartureTime), TripStart: start})
				}
				continue
			}
			if first.TimesMissing || first.DepartureTime < 0 || visit.DepartureTime < first.DepartureTime {
				continue
			}
			delta := visit.DepartureTime - first.DepartureTime
			for _, frequency := range trip.Frequencies {
				for start := range clipFrequency(frequency, from-delta, to-delta).ExactDepartures() {
					departure := start
					if j > 0 {
						var ok bool
						_, departure, ok = trip.TimesAtDeparture(j, start)
						if !ok {
							continue
						}
					}
					// At the first stop, the published run start is the departure.
					// A template's earlier arrival can precede the service day.
					out = append(out, ScheduledDeparture{Trip: trip, Visit: visit, Time: base.Add(departure), TripStart: base.Add(start)})
				}
			}
		}
	}
	slices.SortStableFunc(out, func(a, b ScheduledDeparture) int { return a.Time.Compare(b.Time) })
	return out
}

func clipFrequency(frequency Frequency, from, to time.Duration) Frequency {
	frequency.EndTime = min(frequency.EndTime, to)
	if frequency.StartTime < 0 || frequency.Headway <= 0 || frequency.StartTime >= frequency.EndTime || from >= frequency.EndTime {
		return Frequency{}
	}
	if from > frequency.StartTime {
		// Move directly to the first run inside the query, preserving the
		// original headway phase and avoiding overflow near duration bounds.
		shift := from - frequency.StartTime
		steps := 1 + (shift-1)/frequency.Headway
		if steps > (frequency.EndTime-1-frequency.StartTime)/frequency.Headway {
			return Frequency{}
		}
		frequency.StartTime += steps * frequency.Headway
	}
	return frequency
}
