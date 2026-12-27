package gtfs

import (
	"cmp"
	"slices"
	"time"
)

// BlockRun is a dated, scheduled run in a published vehicle block.
type BlockRun struct {
	Trip  *ScheduledTrip
	Start time.Time
	End   time.Time
}

// BlockRuns returns the scheduled runs of a block in start-time order for one
// service day. Supply the service date in the agency timezone. Trips following
// midnight stay on that service day when their offsets exceed 24 hours.
// Headway-only trips and trips without fixed start and end times are omitted.
func (feed *Static) BlockRuns(blockID string, date time.Time) []BlockRun {
	if blockID == "" || date.IsZero() {
		return nil
	}
	base := ServiceTime(date, 0)
	var runs []BlockRun
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		if trip.BlockID != blockID || trip.Service == nil || !trip.Service.ActiveOn(date) || len(trip.StopTimes) == 0 {
			continue
		}
		addRun := func(start time.Duration) {
			end, _, ok := trip.TimesAtDeparture(len(trip.StopTimes)-1, start)
			if ok && end >= start {
				runs = append(runs, BlockRun{Trip: trip, Start: base.Add(start), End: base.Add(end)})
			}
		}
		if len(trip.Frequencies) == 0 {
			addRun(trip.StopTimes[0].DepartureTime)
			continue
		}
		for _, frequency := range trip.Frequencies {
			for start := range frequency.ExactDepartures() {
				addRun(start)
			}
		}
	}
	slices.SortStableFunc(runs, func(a, b BlockRun) int {
		if order := a.Start.Compare(b.Start); order != 0 {
			return order
		}
		return cmp.Compare(a.Trip.ID, b.Trip.ID)
	})
	return runs
}
