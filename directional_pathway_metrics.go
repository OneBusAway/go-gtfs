package gtfs

// StairCount returns the path's signed stair count in the step's direction.
// Positive values mean the rider ascends. An omitted count has no value.
func (step PathwayStep) StairCount() (int64, bool) {
	if step.Pathway == nil || step.Pathway.StairCount == nil {
		return 0, false
	}
	return int64(*step.Pathway.StairCount) * int64(step.traversalDirection()), true
}

// Slope returns the path's published slope ratio in the step's direction.
// Positive values mean uphill travel. An omitted slope has no value.
func (step PathwayStep) Slope() (float64, bool) {
	if step.Pathway == nil || step.Pathway.MaxSlope == nil {
		return 0, false
	}
	return *step.Pathway.MaxSlope * float64(step.traversalDirection()), true
}

func (step PathwayStep) traversalDirection() int {
	if step.From == step.Pathway.To && step.From != step.Pathway.From {
		return -1
	}
	return 1
}
