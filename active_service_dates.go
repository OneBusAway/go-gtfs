package gtfs

import (
	"iter"
	"time"
)

// ActiveDates yields the service's operating dates in ascending order in the
// inclusive calendar-date range first through last. Give both bounds in the
// agency's timezone. Results mark the first instant of each date in first's
// timezone and can be passed to ServiceTime. Skipped civil dates yield nothing.
func (service Service) ActiveDates(first, last time.Time) iter.Seq[time.Time] {
	utcDate := func(date time.Time) time.Time {
		year, month, day := date.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	return func(yield func(time.Time) bool) {
		start, end := utcDate(first), utcDate(last)
		if start.After(end) {
			return
		}
		exceptions := make(map[time.Time]bool, len(service.AddedDates)+len(service.RemovedDates))
		for _, date := range service.AddedDates {
			exceptions[utcDate(date)] = true
		}
		// Match ActiveOn's precedence when a feed both adds and removes a date.
		for _, date := range service.RemovedDates {
			exceptions[utcDate(date)] = false
		}
		regular := service
		regular.AddedDates, regular.RemovedDates = nil, nil
		for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
			active, exception := exceptions[date]
			if !exception {
				active = regular.ActiveOn(date)
			}
			if !active {
				continue
			}
			localDate, err := parseServiceDate(date.Format("20060102"), first.Location())
			if err == nil && !yield(localDate) {
				return
			}
		}
	}
}
