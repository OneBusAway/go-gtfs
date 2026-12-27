package gtfs

import (
	"fmt"
	"math"
	"sort"
)

// SliceByDistance returns the part of a measured shape between two values
// in the shape's own distance units. It preserves measured points in the
// interval and interpolates its two endpoints along the adjoining segments,
// using the short path in longitude across the antimeridian. The shape must
// have finite, strictly increasing distances at every point.
func (shape Shape) SliceByDistance(start, end float64) ([]ShapePoint, error) {
	if !(start >= 0 && end > start && end <= math.MaxFloat64) {
		return nil, fmt.Errorf("shape %q has an invalid distance range", shape.ID)
	}
	points := shape.Points
	if len(points) < 2 {
		return nil, fmt.Errorf("shape %q needs at least two measured points", shape.ID)
	}
	previous := -1.0
	for i, point := range points {
		if point.Distance == nil || !(*point.Distance >= 0 && *point.Distance > previous && *point.Distance <= math.MaxFloat64) {
			return nil, fmt.Errorf("shape %q has an invalid distance at point %d", shape.ID, i+1)
		}
		if !(point.Latitude >= -90 && point.Latitude <= 90 && point.Longitude >= -180 && point.Longitude <= 180) {
			return nil, fmt.Errorf("shape %q has invalid coordinates at point %d", shape.ID, i+1)
		}
		previous = *point.Distance
	}
	if start < *points[0].Distance || end > *points[len(points)-1].Distance {
		return nil, fmt.Errorf("distance range is outside shape %q", shape.ID)
	}

	first := sort.Search(len(points), func(i int) bool { return *points[i].Distance >= start })
	last := sort.Search(len(points), func(i int) bool { return *points[i].Distance >= end })
	segment := make([]ShapePoint, 0, last-first+2)
	segment = append(segment, measuredShapePoint(points, first, start))
	for i := first; i < last; i++ {
		distance := *points[i].Distance
		if distance > start {
			segment = append(segment, measuredShapePoint(points, i, distance))
		}
	}
	return append(segment, measuredShapePoint(points, last, end)), nil
}

func measuredShapePoint(points []ShapePoint, index int, distance float64) ShapePoint {
	after := points[index]
	if *after.Distance == distance {
		after.Distance = &distance
		return after
	}
	before := points[index-1]
	fraction := (distance - *before.Distance) / (*after.Distance - *before.Distance)
	deltaLon := after.Longitude - before.Longitude
	if deltaLon > 180 {
		deltaLon -= 360
	} else if deltaLon < -180 {
		deltaLon += 360
	}
	longitude := before.Longitude + fraction*deltaLon
	if longitude > 180 {
		longitude -= 360
	} else if longitude < -180 {
		longitude += 360
	}
	return ShapePoint{
		Latitude:  before.Latitude + fraction*(after.Latitude-before.Latitude),
		Longitude: longitude,
		Distance:  &distance,
	}
}
