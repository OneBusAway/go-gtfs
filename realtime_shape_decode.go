package gtfs

import (
	"errors"
	"fmt"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

const realtimePolylineScale = 100_000

// DecodeRealtimeShape converts a GTFS Realtime Shape's encoded polyline into
// the same latitude and longitude representation used for static shapes.
// It returns an error for a missing ID, fewer than two points, or invalid
// geometry. Realtime shapes have no per-point distance values.
func DecodeRealtimeShape(source *gtfsrt.Shape) (Shape, error) {
	id := source.GetShapeId()
	if id == "" {
		return Shape{}, errors.New("realtime shape has no shape ID")
	}
	var points []ShapePoint
	var latitude, longitude int64
	for remaining := source.GetEncodedPolyline(); remaining != ""; {
		deltaLatitude, rest, ok := decodePolylineDelta(remaining)
		if !ok {
			return Shape{}, fmt.Errorf("realtime shape %q has invalid latitude encoding at point %d", id, len(points)+1)
		}
		deltaLongitude, rest, ok := decodePolylineDelta(rest)
		if !ok {
			return Shape{}, fmt.Errorf("realtime shape %q has invalid longitude encoding at point %d", id, len(points)+1)
		}
		latitude += deltaLatitude
		longitude += deltaLongitude
		if latitude < -90*realtimePolylineScale || latitude > 90*realtimePolylineScale || longitude < -180*realtimePolylineScale || longitude > 180*realtimePolylineScale {
			return Shape{}, fmt.Errorf("realtime shape %q has out-of-range coordinates at point %d", id, len(points)+1)
		}
		points = append(points, ShapePoint{Latitude: float64(latitude) / realtimePolylineScale, Longitude: float64(longitude) / realtimePolylineScale})
		remaining = rest
	}
	if len(points) < 2 {
		return Shape{}, fmt.Errorf("realtime shape %q needs at least two points", id)
	}
	return Shape{ID: id, Points: points}, nil
}

func decodePolylineDelta(encoded string) (delta int64, rest string, ok bool) {
	// Six five-bit groups hold any delta between geographic coordinates at
	// the format's five decimal digits of precision.
	var value int64
	for i := 0; i < min(len(encoded), 6); i++ {
		if encoded[i] < 63 || encoded[i] > 126 {
			break
		}
		chunk := encoded[i] - 63
		value |= int64(chunk&31) << (5 * i)
		if chunk&32 == 0 {
			if value&1 != 0 {
				return ^(value >> 1), encoded[i+1:], true
			}
			return value >> 1, encoded[i+1:], true
		}
	}
	return 0, "", false
}
