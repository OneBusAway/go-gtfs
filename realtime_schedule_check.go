package gtfs

import (
	"slices"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// ScheduleCheck describes the declared versions and unknown scheduled trip
// references found when comparing a realtime feed to a static schedule.
type ScheduleCheck struct {
	StaticVersion   string
	RealtimeVersion string
	UnknownTripIDs  []string
}

// VersionsMatch reports whether the declared versions agree. When either
// feed omits its version, known is false.
func (check ScheduleCheck) VersionsMatch() (match, known bool) {
	if check.StaticVersion == "" || check.RealtimeVersion == "" {
		return false, false
	}
	return check.StaticVersion == check.RealtimeVersion, true
}

// CheckSchedule compares the declared versions and the static trip IDs in
// accepted trip updates. Trips explicitly introduced by the realtime feed
// do not require a static reference. Unknown IDs are sorted and deduplicated.
func (feed *Realtime) CheckSchedule(schedule *Static) ScheduleCheck {
	var check ScheduleCheck
	if feed.FeedVersion != nil {
		check.RealtimeVersion = *feed.FeedVersion
	}
	if schedule == nil {
		return check
	}
	if schedule.FeedInfo != nil {
		check.StaticVersion = schedule.FeedInfo.Version
	}
	known := make(map[string]bool, len(schedule.Trips))
	for _, trip := range schedule.Trips {
		known[trip.ID] = true
	}
	for _, trip := range feed.Trips {
		if !trip.IsEntityInMessage || trip.ID.ScheduleRelationship == gtfsrt.TripDescriptor_NEW ||
			trip.ID.ScheduleRelationship == gtfsrt.TripDescriptor_ADDED {
			continue
		}
		id := trip.ID.ID
		if affected := trip.ID.ModifiedTrip.AffectedTripID; affected != "" {
			id = affected
		}
		if id != "" && !known[id] {
			check.UnknownTripIDs = append(check.UnknownTripIDs, id)
		}
	}
	slices.Sort(check.UnknownTripIDs)
	check.UnknownTripIDs = slices.Compact(check.UnknownTripIDs)
	return check
}
