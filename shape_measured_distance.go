package gtfs

import "math"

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

func greatCircleDistanceMeters(latitude, longitude, otherLatitude, otherLongitude float64) float64 {
	if latitude == otherLatitude && math.Abs(latitude) == 90 {
		return 0
	}
	halfLat := math.Sin(degreesToRadians * (otherLatitude - latitude) / 2)
	deltaLon := math.Remainder(otherLongitude-longitude, 360)
	halfLon := math.Sin(degreesToRadians * deltaLon / 2)
	h := halfLat*halfLat + halfLon*halfLon*math.Cos(latitude*degreesToRadians)*math.Cos(otherLatitude*degreesToRadians)
	return 2 * sphericalEarthRadiusMeters * math.Asin(math.Sqrt(min(1, h)))
}
