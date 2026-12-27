package gtfs

import (
	"errors"
	"fmt"
	"math"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// EncodeRealtimeShape prepares an ordered path for a GTFS Realtime shape
// entity. Coordinates are rounded to the wire format's five decimal places.
// Shape distances are not part of the realtime format. A missing ID, fewer
// than two points, or coordinates outside geographic bounds yield an error.
func EncodeRealtimeShape(shape Shape) (*gtfsrt.Shape, error) {
	if shape.ID == "" {
		return nil, errors.New("realtime shape has no shape ID")
	}
	if len(shape.Points) < 2 {
		return nil, fmt.Errorf("realtime shape %q needs at least two points", shape.ID)
	}
	encoded := make([]byte, 0, len(shape.Points)*4)
	var previousLat, previousLon int64
	for i, point := range shape.Points {
		if !(point.Latitude >= -90 && point.Latitude <= 90 && point.Longitude >= -180 && point.Longitude <= 180) {
			return nil, fmt.Errorf("realtime shape %q has out-of-range coordinates at point %d", shape.ID, i+1)
		}
		latitude := int64(math.Round(point.Latitude * realtimePolylineScale))
		longitude := int64(math.Round(point.Longitude * realtimePolylineScale))
		encoded = appendPolylineDelta(encoded, latitude-previousLat)
		encoded = appendPolylineDelta(encoded, longitude-previousLon)
		previousLat, previousLon = latitude, longitude
	}
	polyline := string(encoded)
	return &gtfsrt.Shape{ShapeId: &shape.ID, EncodedPolyline: &polyline}, nil
}

func appendPolylineDelta(encoded []byte, delta int64) []byte {
	// Pack the sign into the low bit. The higher bits are stored in groups
	// of five, with bit five indicating that another group follows.
	value := uint64(delta<<1) ^ uint64(delta>>63)
	for value >= 32 {
		encoded = append(encoded, byte((value&31)|32)+63)
		value >>= 5
	}
	return append(encoded, byte(value)+63)
}
