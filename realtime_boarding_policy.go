package gtfs

import gtfsrt "github.com/OneBusAway/go-gtfs/proto"

// BoardingPolicies returns the pickup and drop-off policies for this scheduled
// visit after applying a matching realtime stop update. An omitted override
// retains the scheduled value. A skipped visit prohibits pickup and drop-off.
func (stop ScheduledStopTime) BoardingPolicies(update *StopTimeUpdate) (pickup, dropOff PickupDropOffPolicy) {
	if update == nil {
		return stop.PickupType, stop.DropOffType
	}
	if update.ScheduleRelationship == gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED {
		return PickupDropOffPolicy_No, PickupDropOffPolicy_No
	}
	if properties := update.StopTimeProperties; properties != nil {
		return realtimeBoardingPolicy(stop.PickupType, properties.PickupType),
			realtimeBoardingPolicy(stop.DropOffType, properties.DropOffType)
	}
	return stop.PickupType, stop.DropOffType
}

func realtimeBoardingPolicy(scheduled PickupDropOffPolicy, override *gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_DropOffPickupType) PickupDropOffPolicy {
	if override == nil {
		return scheduled
	}
	switch *override {
	case gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_REGULAR:
		return PickupDropOffPolicy_Yes
	case gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_NONE:
		return PickupDropOffPolicy_No
	case gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_PHONE_AGENCY:
		return PickupDropOffPolicy_PhoneAgency
	case gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties_COORDINATE_WITH_DRIVER:
		return PickupDropOffPolicy_CoordinateWithDriver
	default:
		return scheduled
	}
}
