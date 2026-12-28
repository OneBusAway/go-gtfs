package gtfs

// ShapeReference points to a scheduled shape or an active realtime shape
// entity. Decode a dynamic reference with DecodeRealtimeShape when needed.
type ShapeReference struct {
	Scheduled *Shape
	Dynamic   *RealtimeShapeEntity
}

// RealtimeShapeCatalog resolves public shape IDs against a schedule and one
// realtime snapshot. It does not apply incremental snapshots to earlier ones.
type RealtimeShapeCatalog struct {
	shapes map[string]ShapeReference
}

// NewRealtimeShapeCatalog indexes scheduled and active dynamic shapes. When
// IDs collide, scheduled shapes and then the first active realtime entity
// take precedence. References point into the supplied data. Either feed may
// be nil.
func NewRealtimeShapeCatalog(schedule *Static, snapshot *Realtime) *RealtimeShapeCatalog {
	catalog := &RealtimeShapeCatalog{shapes: make(map[string]ShapeReference)}
	if schedule != nil {
		for i := range schedule.Shapes {
			shape := &schedule.Shapes[i]
			if _, exists := catalog.shapes[shape.ID]; shape.ID != "" && !exists {
				catalog.shapes[shape.ID] = ShapeReference{Scheduled: shape}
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
	for _, entity := range snapshot.ShapeEntities {
		if entity.IsDeleted && entity.EntityID != "" {
			deleted[entity.EntityID] = struct{}{}
		}
	}
	for i := range snapshot.ShapeEntities {
		entity := &snapshot.ShapeEntities[i]
		id := entity.Shape.GetShapeId()
		if _, withdrawn := deleted[entity.EntityID]; id == "" || entity.IsDeleted || withdrawn {
			continue
		}
		if _, exists := catalog.shapes[id]; !exists {
			catalog.shapes[id] = ShapeReference{Dynamic: entity}
		}
	}
	return catalog
}

// Lookup finds a shape by its public ID, which is separate from a realtime
// feed entity ID.
func (catalog *RealtimeShapeCatalog) Lookup(shapeID string) (ShapeReference, bool) {
	shape, ok := catalog.shapes[shapeID]
	return shape, ok
}
