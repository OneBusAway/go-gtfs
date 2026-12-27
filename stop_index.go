package gtfs

import (
	"cmp"
	"math"
	"slices"
	"sort"
)

const sphericalEarthRadiusMeters = 6_371_000.0
const degreesToRadians = math.Pi / 180

// StopIndex supports proximity queries over the fixed boarding stops and
// platforms of a GTFS feed.
type StopIndex struct {
	stops []indexedStopPosition
}

type indexedStopPosition struct {
	stop                *Stop
	latitude, longitude float64
}

// NearbyStop pairs a parsed stop with its approximate spherical distance.
type NearbyStop struct {
	Stop           *Stop
	DistanceMeters float64
}

// NewStopIndex captures the coordinates of boarding stops and platforms from
// a parsed feed. Stations, entrances and unusable coordinates are excluded.
func NewStopIndex(feed *Static) *StopIndex {
	index := &StopIndex{}
	for i := range feed.Stops {
		stop := &feed.Stops[i]
		if stop.Type != StopType_Stop || stop.Latitude == nil || stop.Longitude == nil {
			continue
		}
		latitude, longitude := *stop.Latitude, *stop.Longitude
		if validStopCoordinates(latitude, longitude) {
			index.stops = append(index.stops, indexedStopPosition{stop: stop, latitude: latitude, longitude: longitude})
		}
	}
	slices.SortFunc(index.stops, func(a, b indexedStopPosition) int { return cmp.Compare(a.latitude, b.latitude) })
	return index
}

// Nearby returns up to limit stops within radiusMeters, nearest first.
// Coordinates are latitude and longitude in degrees. Equal distances sort
// by stop ID. Invalid coordinates, radii or limits return no results.
func (index *StopIndex) Nearby(latitude, longitude, radiusMeters float64, limit int) []NearbyStop {
	return index.NearbyWhere(latitude, longitude, radiusMeters, limit, nil)
}

// NearbyWhere returns the nearest boarding stops accepted by allow, using
// the same distance ordering and query bounds as Nearby. The result limit
// applies after filtering. A nil filter accepts every stop in range.
func (index *StopIndex) NearbyWhere(latitude, longitude, radiusMeters float64, limit int, allow func(*Stop) bool) []NearbyStop {
	if !validStopCoordinates(latitude, longitude) || !(radiusMeters >= 0 && radiusMeters <= math.MaxFloat64) || limit <= 0 {
		return nil
	}
	deltaLat := radiusMeters / sphericalEarthRadiusMeters / degreesToRadians
	lower, upper := latitude-deltaLat, latitude+deltaLat
	first := sort.Search(len(index.stops), func(i int) bool { return index.stops[i].latitude >= lower })
	var nearby []NearbyStop
	for _, candidate := range index.stops[first:] {
		if candidate.latitude > upper {
			break
		}
		if distance := stopDistanceMeters(latitude, longitude, candidate); distance <= radiusMeters && (allow == nil || allow(candidate.stop)) {
			nearby = append(nearby, NearbyStop{Stop: candidate.stop, DistanceMeters: distance})
		}
	}
	slices.SortFunc(nearby, func(a, b NearbyStop) int {
		if order := cmp.Compare(a.DistanceMeters, b.DistanceMeters); order != 0 {
			return order
		}
		return cmp.Compare(a.Stop.Id, b.Stop.Id)
	})
	return nearby[:min(len(nearby), limit)]
}

func validStopCoordinates(latitude, longitude float64) bool {
	return latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180
}

func stopDistanceMeters(latitude, longitude float64, candidate indexedStopPosition) float64 {
	if latitude == candidate.latitude && math.Abs(latitude) == 90 {
		return 0
	}
	halfLat := math.Sin(degreesToRadians * (candidate.latitude - latitude) / 2)
	deltaLon := math.Remainder(candidate.longitude-longitude, 360)
	halfLon := math.Sin(degreesToRadians * deltaLon / 2)
	h := halfLat*halfLat + halfLon*halfLon*math.Cos(latitude*degreesToRadians)*math.Cos(candidate.latitude*degreesToRadians)
	return 2 * sphericalEarthRadiusMeters * math.Asin(math.Sqrt(min(1, h)))
}
