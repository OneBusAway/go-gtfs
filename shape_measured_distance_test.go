package gtfs

import (
	"math"
	"testing"
)

func TestShapeCumulativeDistancesKeepPathOrder(t *testing.T) {
	shape := Shape{ID: "detour", Points: []ShapePoint{
		{Latitude: 0, Longitude: 179.9},
		{Latitude: 0, Longitude: -179.9},
		{Latitude: 0, Longitude: -179.9},
		{Latitude: 0.1, Longitude: -179.9},
	}}
	encoded, err := EncodeRealtimeShape(shape)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeRealtimeShape(encoded)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decoded.CumulativeDistancesMeters()
	if !ok || len(got) != 4 {
		t.Fatalf("distances = %v, %t; want four cumulative measurements", got, ok)
	}
	if got[0] != 0 || math.Abs(got[1]-22239) > 30 || got[2] != got[1] || math.Abs(got[3]-33358) > 30 {
		t.Errorf("distances = %v, want 0, about 22.2km, about 22.2km and about 33.4km", got)
	}
	decoded.Points[1].Latitude = 91
	if _, ok := decoded.CumulativeDistancesMeters(); ok {
		t.Error("measured a shape across an invalid coordinate")
	}
}
