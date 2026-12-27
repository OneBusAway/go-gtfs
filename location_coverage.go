package gtfs

// Contains reports whether the parsed GeoJSON geometry covers a point. The
// input is longitude followed by latitude, in degrees. Exterior and hole
// boundaries count as covered. Points strictly inside a hole do not. Polygons
// follow GeoJSON's straight segments in coordinate space. A point on the
// antimeridian is checked at both -180 and +180 degrees.
func (geometry LocationGeometry) Contains(longitude, latitude float64) bool {
	if !(longitude >= -180 && longitude <= 180 && latitude >= -90 && latitude <= 90) {
		return false
	}
	for _, polygon := range geometry.Polygons {
		if polygonContains(polygon, longitude, latitude) {
			return true
		}
		if (longitude == -180 || longitude == 180) && polygonContains(polygon, -longitude, latitude) {
			return true
		}
	}
	return false
}

func polygonContains(polygon [][][2]float64, longitude, latitude float64) bool {
	if len(polygon) == 0 {
		return false
	}
	inside, boundary := ringContains(polygon[0], longitude, latitude)
	if boundary {
		return true
	}
	if !inside {
		return false
	}
	for _, hole := range polygon[1:] {
		inside, boundary := ringContains(hole, longitude, latitude)
		if inside || boundary {
			return boundary
		}
	}
	return true
}

func ringContains(ring [][2]float64, longitude, latitude float64) (inside, boundary bool) {
	for i := 1; i < len(ring); i++ {
		x1, y1 := ring[i-1][0], ring[i-1][1]
		x2, y2 := ring[i][0], ring[i][1]
		cross := (x2-x1)*(latitude-y1) - (y2-y1)*(longitude-x1)
		if cross == 0 && longitude >= min(x1, x2) && longitude <= max(x1, x2) &&
			latitude >= min(y1, y2) && latitude <= max(y1, y2) {
			return false, true
		}
		// A half-open latitude test counts a shared vertex only once.
		if (y1 > latitude) != (y2 > latitude) && (cross > 0) == (y2 > y1) {
			inside = !inside
		}
	}
	return inside, false
}
