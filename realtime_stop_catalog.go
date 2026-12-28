package gtfs

// StopReference contains either a scheduled stop or a dynamically added
// stop. A dynamic reference retains both the public stop and the feed
// entity that supplied it.
type StopReference struct {
	Scheduled *Stop
	Dynamic   *RealtimeStopEntity
}

// Coordinates returns the latitude and longitude when the reference has a
// usable pair. Both coordinates must be present and inside geographic bounds.
func (reference StopReference) Coordinates() (latitude, longitude float64, ok bool) {
	switch {
	case reference.Scheduled != nil:
		stop := reference.Scheduled
		if stop.Latitude == nil || stop.Longitude == nil {
			return 0, 0, false
		}
		latitude, longitude = *stop.Latitude, *stop.Longitude
	case reference.Dynamic != nil && reference.Dynamic.Stop != nil:
		stop := reference.Dynamic.Stop
		if stop.StopLat == nil || stop.StopLon == nil {
			return 0, 0, false
		}
		latitude, longitude = float64(*stop.StopLat), float64(*stop.StopLon)
	default:
		return 0, 0, false
	}
	if !validStopCoordinates(latitude, longitude) {
		return 0, 0, false
	}
	return latitude, longitude, true
}

// RealtimeStopCatalog resolves stop IDs against a schedule and one
// realtime snapshot. It refers to the original parsed stop data.
type RealtimeStopCatalog struct {
	stops map[string]StopReference
}

// NewRealtimeStopCatalog indexes scheduled and active dynamic stops. It
// resolves against this message only; it does not apply incremental updates
// to an earlier catalog. If IDs collide, scheduled stops and then the first
// active dynamic record take precedence. Either feed may be nil.
func NewRealtimeStopCatalog(schedule *Static, snapshot *Realtime) *RealtimeStopCatalog {
	catalog := &RealtimeStopCatalog{stops: make(map[string]StopReference)}
	if schedule != nil {
		for i := range schedule.Stops {
			stop := &schedule.Stops[i]
			if _, exists := catalog.stops[stop.Id]; stop.Id != "" && !exists {
				catalog.stops[stop.Id] = StopReference{Scheduled: stop}
			}
		}
	}
	if snapshot == nil {
		return catalog
	}

	deleted := make(map[string]struct{}, len(snapshot.PayloadlessDeletions))
	for _, id := range snapshot.PayloadlessDeletions {
		deleted[id] = struct{}{}
	}
	for i := range snapshot.StopEntities {
		entity := &snapshot.StopEntities[i]
		if entity.IsDeleted && entity.EntityID != "" {
			deleted[entity.EntityID] = struct{}{}
		}
	}
	for i := range snapshot.StopEntities {
		entity := &snapshot.StopEntities[i]
		id := entity.Stop.GetStopId()
		_, withdrawn := deleted[entity.EntityID]
		if id == "" || entity.IsDeleted || withdrawn {
			continue
		}
		if _, exists := catalog.stops[id]; !exists {
			catalog.stops[id] = StopReference{Dynamic: entity}
		}
	}
	return catalog
}

// Lookup finds a stop by its public stop ID. Feed entity IDs are separate.
func (catalog *RealtimeStopCatalog) Lookup(stopID string) (StopReference, bool) {
	stop, ok := catalog.stops[stopID]
	return stop, ok
}

// ResolveUpdate finds the stop served by an update. If the update supplies
// only a sequence, pass the matching scheduled stop time. An empty stop ID
// counts as missing. An assigned platform must name a scheduled stop and
// carry a sequence, and a stop ID sent with it must be the same.
//
// A stop ID that differs from the scheduled visit's is not a conflict: the
// update's stop is returned. MBTA, for example, reports the platform a train
// will use this way, and a detour can serve a different stop. An unknown stop
// ID does not fall back to the scheduled stop. A scheduled visit whose
// sequence differs from the update's is a conflict and resolves to nothing.
func (catalog *RealtimeStopCatalog) ResolveUpdate(update StopTimeUpdate, scheduled *ScheduledStopTime) (StopReference, bool) {
	if scheduled != nil && update.StopSequence != nil && int64(scheduled.StopSequence) != int64(*update.StopSequence) {
		return StopReference{}, false
	}
	hasStopID := update.StopID != nil && *update.StopID != ""
	if update.AssignedStopID != nil && *update.AssignedStopID != "" {
		assigned := *update.AssignedStopID
		if update.StopSequence == nil || (hasStopID && *update.StopID != assigned) {
			return StopReference{}, false
		}
		if stop, ok := catalog.Lookup(assigned); ok && stop.Scheduled != nil {
			return stop, true
		}
		return StopReference{}, false
	}
	if hasStopID {
		return catalog.Lookup(*update.StopID)
	}
	if scheduled == nil || scheduled.Stop == nil || update.StopSequence == nil {
		return StopReference{}, false
	}
	return catalog.Lookup(scheduled.Stop.Id)
}
