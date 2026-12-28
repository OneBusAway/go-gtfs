package gtfs

import (
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// RealtimeStartOffset returns the first departure offset when the realtime
// descriptor identifies a run of this static trip on the given service date.
// Supply the service date in the agency timezone. The trip ID must be present.
// Scheduled frequency runs must fall on their published headway grid, and
// headway-only runs use the start published by the realtime producer.
// This resolves scheduled or unscheduled instances of the original template.
func (trip *ScheduledTrip) RealtimeStartOffset(descriptor TripID, serviceDate time.Time) (time.Duration, bool) {
	if trip == nil || descriptor.ID == "" || descriptor.ID != trip.ID || serviceDate.IsZero() ||
		trip.Service == nil || !trip.Service.ActiveOn(serviceDate) || len(trip.StopTimes) == 0 || trip.StopTimes[0].IsWindowed() || trip.StopTimes[0].TimesMissing ||
		descriptor.ModifiedTrip != (ModifiedTripSelector{}) {
		return 0, false
	}
	if descriptor.RouteID != "" && (trip.Route == nil || descriptor.RouteID != trip.Route.Id) {
		return 0, false
	}
	if descriptor.DirectionID != DirectionID_Unspecified && trip.DirectionId != DirectionID_Unspecified &&
		descriptor.DirectionID != trip.DirectionId {
		return 0, false
	}
	if descriptor.HasStartDate && descriptor.StartDate.Format("20060102") != serviceDate.Format("20060102") {
		return 0, false
	}

	if len(trip.Frequencies) == 0 {
		offset := trip.StopTimes[0].DepartureTime
		if offset < 0 || descriptor.ScheduleRelationship != gtfsrt.TripDescriptor_SCHEDULED ||
			(descriptor.HasStartTime && descriptor.StartTime != offset) {
			return 0, false
		}
		return offset, true
	}
	if !descriptor.HasStartDate || !descriptor.HasStartTime || descriptor.StartTime < 0 {
		return 0, false
	}
	for _, frequency := range trip.Frequencies {
		if frequency.StartTime < 0 || frequency.Headway <= 0 || frequency.EndTime <= frequency.StartTime {
			continue
		}
		offset := descriptor.StartTime
		switch descriptor.ScheduleRelationship {
		case gtfsrt.TripDescriptor_UNSCHEDULED:
			if frequency.ExactTimes == FrequencyBased {
				return offset, true
			}
		case gtfsrt.TripDescriptor_SCHEDULED:
			if frequency.ExactTimes == ScheduleBased && offset >= frequency.StartTime && offset < frequency.EndTime &&
				(offset-frequency.StartTime)%frequency.Headway == 0 {
				return offset, true
			}
		}
	}
	return 0, false
}

// ResolveRealtimeTrip finds a unique trip and first-departure offset for a
// realtime descriptor on the given service date in the agency timezone.
// A fixed scheduled trip without a trip ID must match route, direction,
// start date, and start time. Frequency-based trips require a trip ID.
// An unknown or ambiguous descriptor returns nil and a zero offset.
func (feed *Static) ResolveRealtimeTrip(descriptor TripID, serviceDate time.Time) (*ScheduledTrip, time.Duration) {
	idMissing := descriptor.ID == ""
	if idMissing && (descriptor.ScheduleRelationship != gtfsrt.TripDescriptor_SCHEDULED ||
		descriptor.RouteID == "" || descriptor.DirectionID == DirectionID_Unspecified ||
		!descriptor.HasStartDate || !descriptor.HasStartTime) {
		return nil, 0
	}

	var match *ScheduledTrip
	var start time.Duration
	for i := range feed.Trips {
		trip := &feed.Trips[i]
		candidate := descriptor
		if idMissing {
			if len(trip.Frequencies) != 0 || trip.DirectionId != descriptor.DirectionID {
				continue
			}
			candidate.ID = trip.ID
		}
		offset, ok := trip.RealtimeStartOffset(candidate, serviceDate)
		if !ok {
			continue
		}
		if match != nil {
			return nil, 0
		}
		match, start = trip, offset
	}
	return match, start
}
