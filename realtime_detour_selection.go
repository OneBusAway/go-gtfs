package gtfs

import "slices"

// RunDetour contains the published detour entity and any replacement shape
// designated for the affected trip. The shape may come from either feed.
type RunDetour struct {
	Entity  *RealtimeTripModification
	ShapeID string
}

// DetoursForRun returns detours that cover run's trip ID, service date and any
// specified departure. An exact modified-trip selector also restricts the
// entity ID. Results refer to live entities in the current message and follow
// their feed order. A run without a known service date has no matches.
func (feed *Realtime) DetoursForRun(run TripID) []RunDetour {
	id := run.ID
	if run.ModifiedTrip.AffectedTripID != "" {
		id = run.ModifiedTrip.AffectedTripID
	}
	if id == "" || !run.HasStartDate || run.StartDate.IsZero() {
		return nil
	}
	date := run.StartDate.Format("20060102")
	withdrawn := make(map[string]bool, len(feed.PayloadlessDeletions))
	for _, entityID := range feed.PayloadlessDeletions {
		withdrawn[entityID] = true
	}
	for _, entity := range feed.TripModifications {
		if entity.IsDeleted && entity.EntityID != "" {
			withdrawn[entity.EntityID] = true
		}
	}
	var result []RunDetour
	for i := range feed.TripModifications {
		entity := &feed.TripModifications[i]
		modification := entity.Modification
		if entity.IsDeleted || withdrawn[entity.EntityID] ||
			(run.ModifiedTrip.ModificationsID != "" && run.ModifiedTrip.ModificationsID != entity.EntityID) ||
			!slices.Contains(modification.GetServiceDates(), date) {
			continue
		}
		if times := modification.GetStartTimes(); len(times) != 0 {
			if !run.HasStartTime || !slices.ContainsFunc(times, func(raw string) bool {
				ok, offset := parseStartTime(&raw)
				return ok && offset == run.StartTime
			}) {
				continue
			}
		}
		for _, selection := range modification.GetSelectedTrips() {
			if slices.Contains(selection.GetTripIds(), id) {
				result = append(result, RunDetour{Entity: entity, ShapeID: selection.GetShapeId()})
				break
			}
		}
	}
	return result
}
