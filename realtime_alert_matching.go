package gtfs

// AlertTarget contains the known identifiers for a route, stop, or trip
// instance. Supply the fields that the consumer can resolve from the feed.
// An empty identifier, nil route type, or unspecified direction cannot
// satisfy a field on the outer selector. When the trip descriptor supplies
// a trip ID or a modified-trip selector, its route and direction are compared
// only when both sides provide them. The parser can infer trip route details
// from other payloads in the same feed.
type AlertTarget struct {
	AgencyID    string
	RouteID     string
	StopID      string
	RouteType   *RouteType
	DirectionID DirectionID
	Trip        *TripID
}

// AppliesTo reports whether at least one selector matches target using the
// field matching rules described by AlertTarget. Deleted alerts never apply.
// Use ActiveAt separately to check whether the alert should be displayed now.
func (alert Alert) AppliesTo(target AlertTarget) bool {
	if alert.IsDeleted {
		return false
	}
	for _, selector := range alert.InformedEntities {
		if selector.matches(target) {
			return true
		}
	}
	return false
}

func (selector AlertInformedEntity) matches(target AlertTarget) bool {
	if !alertInformedEntityInformsAtLeastOneEntity(selector) ||
		!alertIDMatches(selector.AgencyID, target.AgencyID) ||
		!alertIDMatches(selector.RouteID, target.RouteID) ||
		!alertIDMatches(selector.StopID, target.StopID) {
		return false
	}
	if selector.RouteType != RouteType_Unknown && (target.RouteType == nil || selector.RouteType != *target.RouteType) {
		return false
	}
	if selector.DirectionID != DirectionID_Unspecified &&
		(selector.RouteID == nil || selector.DirectionID != target.DirectionID) {
		return false
	}
	return selector.TripID == nil || (target.Trip != nil && alertTripMatches(*selector.TripID, *target.Trip))
}

func alertIDMatches(want *string, got string) bool {
	return want == nil || (*want != "" && *want == got)
}

func alertTripMatches(want, got TripID) bool {
	viaSchedule := want.ID == "" && want.ModifiedTrip == (ModifiedTripSelector{})
	if !tripIDUniquelyIdentifiesTrip(&want) ||
		(want.ID != "" && want.ID != got.ID) ||
		(want.RouteID != "" && (viaSchedule || got.RouteID != "") && want.RouteID != got.RouteID) ||
		(want.DirectionID != DirectionID_Unspecified && (viaSchedule || got.DirectionID != DirectionID_Unspecified) && want.DirectionID != got.DirectionID) ||
		(want.HasStartTime && (!got.HasStartTime || want.StartTime != got.StartTime)) {
		return false
	}
	// A GTFS start date is a calendar label, independent of a UTC offset.
	if want.HasStartDate && (!got.HasStartDate || want.StartDate.Format("20060102") != got.StartDate.Format("20060102")) {
		return false
	}
	return want.ModifiedTrip == (ModifiedTripSelector{}) || want.ModifiedTrip == got.ModifiedTrip
}
