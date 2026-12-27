package gtfs

// CumulativeDistancesMeters returns the sum of spherical segment distances
// through each point of the shape. The first point has distance zero. The
// values are geometric measurements in meters. Existing GTFS distance values
// remain in the producer's units. An empty shape or invalid point has no
// measurable path.
func (shape Shape) CumulativeDistancesMeters() ([]float64, bool) {
	if len(shape.Points) == 0 {
		return nil, false
	}
	distances := make([]float64, len(shape.Points))
	for i, point := range shape.Points {
		if !validStopCoordinates(point.Latitude, point.Longitude) {
			return nil, false
		}
		if i > 0 {
			previous := shape.Points[i-1]
			distances[i] = distances[i-1] + greatCircleDistanceMeters(previous.Latitude, previous.Longitude, point.Latitude, point.Longitude)
		}
	}
	return distances, true
}
