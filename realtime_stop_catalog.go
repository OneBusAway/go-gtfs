package gtfs

// StopReference contains either a scheduled stop or a dynamically added
// stop. A dynamic reference retains both the public stop and the feed
// entity that supplied it.
type StopReference struct {
	Scheduled *Stop
	Dynamic   *RealtimeStopEntity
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
// only a sequence, pass the matching scheduled stop time. An assigned
// platform must name a scheduled stop and carry a sequence. Unknown or
// conflicting stop references do not fall back to the original stop.
func (catalog *RealtimeStopCatalog) ResolveUpdate(update StopTimeUpdate, scheduled *ScheduledStopTime) (StopReference, bool) {
	if scheduled != nil && update.StopSequence != nil && int64(scheduled.StopSequence) != int64(*update.StopSequence) {
		return StopReference{}, false
	}
	if update.AssignedStopID != nil {
		assigned := *update.AssignedStopID
		if update.StopSequence == nil || (update.StopID != nil && *update.StopID != assigned) {
			return StopReference{}, false
		}
		if stop, ok := catalog.Lookup(assigned); ok && stop.Scheduled != nil {
			return stop, true
		}
		return StopReference{}, false
	}
	if update.StopID != nil {
		return catalog.Lookup(*update.StopID)
	}
	if scheduled == nil || scheduled.Stop == nil || update.StopSequence == nil {
		return StopReference{}, false
	}
	return catalog.Lookup(scheduled.Stop.Id)
}
