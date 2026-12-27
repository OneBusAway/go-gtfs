package gtfs

import "time"

// ImpactsAt reports whether a published impact period covers at. Use ActiveAt
// separately to decide whether the alert should be shown. Informative display
// periods and missing impact periods cannot establish an operational impact.
func (alert Alert) ImpactsAt(at time.Time) bool {
	if alert.IsDeleted {
		return false
	}
	for _, period := range alert.ImpactPeriods {
		if (period.StartsAt != nil || period.EndsAt != nil) && period.contains(at) {
			return true
		}
	}
	return false
}

func (period AlertActivePeriod) contains(at time.Time) bool {
	return (period.StartsAt == nil || !at.Before(*period.StartsAt)) &&
		(period.EndsAt == nil || at.Before(*period.EndsAt))
}
