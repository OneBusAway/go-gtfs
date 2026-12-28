package gtfs

import "slices"

// ShapeBounds encloses a shape's positions. West is greater than East when
// the longitude interval crosses the antimeridian.
type ShapeBounds struct {
	South float64
	North float64
	West  float64
	East  float64
}

// Bounds returns the smallest longitude interval and latitude range that
// cover the shape's points. It uses the same bounds for static shapes and
// decoded realtime shapes. A shape with no valid points has no bounds.
func (shape Shape) Bounds() (ShapeBounds, bool) {
	var bounds ShapeBounds
	longitudes := make([]float64, 0, len(shape.Points))
	for _, point := range shape.Points {
		if !validStopCoordinates(point.Latitude, point.Longitude) {
			continue
		}
		if len(longitudes) == 0 {
			bounds.South, bounds.North = point.Latitude, point.Latitude
		} else {
			bounds.South = min(bounds.South, point.Latitude)
			bounds.North = max(bounds.North, point.Latitude)
		}
		longitude := point.Longitude
		if longitude == 180 {
			longitude = -180
		}
		longitudes = append(longitudes, longitude)
	}
	if len(longitudes) == 0 {
		return ShapeBounds{}, false
	}
	slices.Sort(longitudes)
	first, last := longitudes[0], longitudes[len(longitudes)-1]
	bounds.West, bounds.East = first, last
	largestGap := (180 - last) + (first + 180)
	for i := 1; i < len(longitudes); i++ {
		if gap := longitudes[i] - longitudes[i-1]; gap > largestGap {
			largestGap = gap
			bounds.West, bounds.East = longitudes[i], longitudes[i-1]
		}
	}
	return bounds, true
}
