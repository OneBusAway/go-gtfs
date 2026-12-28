package gtfs

import "time"

// TripServiceCoverage reports the earliest and latest operating dates of the
// trips in the feed. Both bounds are inclusive and use the parsed calendar's
// timezone. It includes added service dates and ignores services without trips.
// A feed with no operating trips has no coverage interval.
func (feed *Static) TripServiceCoverage() (first, last time.Time, ok bool) {
	seen := make(map[*Service]bool)
	for _, trip := range feed.Trips {
		service := trip.Service
		if service == nil || seen[service] {
			continue
		}
		seen[service] = true
		start, end := service.StartDate, service.EndDate
		for _, date := range service.AddedDates {
			if start.IsZero() || date.Before(start) {
				start = date
			}
			if end.IsZero() || date.After(end) {
				end = date
			}
		}
		if start.IsZero() || end.IsZero() || (ok && !start.Before(first) && !end.After(last)) {
			continue
		}
		for date := range service.ActiveDates(start, end) {
			if !ok || date.Before(first) {
				first = date
			}
			if !ok || date.After(last) {
				last = date
			}
			ok = true
		}
	}
	return first, last, ok
}
