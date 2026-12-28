package gtfs

import (
	"math"
	"slices"
	"time"
)

// HeadwayWindow is a period of headway-only service at a boardable stop visit.
// Start is inclusive and End is exclusive. Headway describes the published
// spacing between vehicles during the window.
type HeadwayWindow struct {
	Trip    *ScheduledTrip
	Visit   *ScheduledStopTime
	Start   time.Time
	End     time.Time
	Headway time.Duration
}

// HeadwayWindowsAt returns the headway-only service windows at a boarding stop
// on one service date, ordered by their start. Supply the service date in the
// agency timezone and the stop pointer from this feed. The windows are shifted
// from the first stop by the template's departure difference for each visit.
// Use ScheduledDeparturesAt for exact frequency service.
func (feed *Static) HeadwayWindowsAt(stop *Stop, date time.Time) []HeadwayWindow {
	if stop == nil || date.IsZero() {
		return nil
	}
	base := ServiceTime(date, 0)
	var out []HeadwayWindow
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		if trip.Service == nil || !trip.Service.ActiveOn(date) || len(trip.StopTimes) < 2 || len(trip.Frequencies) == 0 {
			continue
		}
		first := trip.StopTimes[0]
		if first.TimesMissing || first.DepartureTime < 0 || first.IsWindowed() {
			continue
		}
		for j := range trip.StopTimes[:len(trip.StopTimes)-1] {
			visit := &trip.StopTimes[j]
			if visit.Stop != stop || visit.PickupType == PickupDropOffPolicy_No || visit.IsWindowed() || visit.TimesMissing ||
				visit.DepartureTime < first.DepartureTime {
				continue
			}
			offset := visit.DepartureTime - first.DepartureTime
			for _, frequency := range trip.Frequencies {
				if frequency.ExactTimes != FrequencyBased || frequency.Headway <= 0 || frequency.StartTime < 0 ||
					frequency.EndTime <= frequency.StartTime || frequency.EndTime > time.Duration(math.MaxInt64)-offset {
					continue
				}
				out = append(out, HeadwayWindow{
					Trip:    trip,
					Visit:   visit,
					Start:   base.Add(frequency.StartTime + offset),
					End:     base.Add(frequency.EndTime + offset),
					Headway: frequency.Headway,
				})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b HeadwayWindow) int { return a.Start.Compare(b.Start) })
	return out
}
