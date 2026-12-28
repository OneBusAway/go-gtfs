package gtfs

import (
	"slices"
	"time"
)

// FlexPickupWindow is a published pickup window at a trip visit to a zone.
// The visit provides the pickup policy and any booking rule.
type FlexPickupWindow struct {
	Trip  *ScheduledTrip
	Visit *ScheduledStopTime
	Start time.Time
	End   time.Time
}

// FlexPickupWindowsAt returns pickup windows in zones covering the given
// longitude and latitude, sorted by their start. Supply the service date in
// the agency timezone. This consults geographic zones from locations.geojson.
// The returned windows describe published service, independent of booking
// deadlines or vehicle availability.
func (feed *Static) FlexPickupWindowsAt(longitude, latitude float64, date time.Time) []FlexPickupWindow {
	if date.IsZero() || !validStopCoordinates(latitude, longitude) {
		return nil
	}
	covered := make(map[*Location]bool)
	for i := range feed.Locations {
		zone := &feed.Locations[i]
		if zone.Geometry.Contains(longitude, latitude) {
			covered[zone] = true
		}
	}
	if len(covered) == 0 {
		return nil
	}

	base := ServiceTime(date, 0)
	var windows []FlexPickupWindow
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		if trip.Service == nil || !trip.Service.ActiveOn(date) || len(trip.StopTimes) < 2 {
			continue
		}
		for j := range trip.StopTimes[:len(trip.StopTimes)-1] {
			visit := &trip.StopTimes[j]
			if visit.PickupType != PickupDropOffPolicy_No && visit.IsWindowed() && covered[visit.Location()] {
				windows = append(windows, FlexPickupWindow{
					Trip: trip, Visit: visit,
					Start: base.Add(*visit.StartPickupDropOffWindow()),
					End:   base.Add(*visit.EndPickupDropOffWindow()),
				})
			}
		}
	}
	slices.SortStableFunc(windows, func(a, b FlexPickupWindow) int { return a.Start.Compare(b.Start) })
	return windows
}
