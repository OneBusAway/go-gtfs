package gtfs

import (
	"math"
	"testing"
)

func TestLocationContains(t *testing.T) {
	locations, warnings, err := parseLocations([]byte(`{
	  "type":"FeatureCollection",
	  "features":[
	    {"type":"Feature","id":"flex","geometry":{"type":"MultiPolygon","coordinates":[
	      [[[10,1],[20,1],[20,11],[10,11],[10,1]],[[12,3],[12,7],[16,7],[16,3],[12,3]]],
	      [[[30,3],[35,8],[30,8],[30,3]]]
	    ]}},
	    {"type":"Feature","id":"dateline","geometry":{"type":"MultiPolygon","coordinates":[
	      [[[178,20],[180,20],[180,22],[178,22],[178,20]]],
	      [[[-180,20],[-178,20],[-178,22],[-180,22],[-180,20]]]
	    ]}},
	    {"type":"Feature","id":"east","geometry":{"type":"Polygon","coordinates":[
	      [[178,20],[180,20],[180,22],[178,22],[178,20]]
	    ]}}
	  ]
	}`))
	if err != nil || len(warnings) != 0 || len(locations) != 3 {
		t.Fatalf("parseLocations returned %d locations, %v warnings and error %v", len(locations), warnings, err)
	}

	for _, tt := range []struct {
		name     string
		location Location
		lon, lat float64
		contains bool
	}{
		{"covered", locations[0], 11, 2, true},
		{"exterior edge", locations[0], 10, 5, true},
		{"exterior vertex", locations[0], 20, 11, true},
		{"hole interior", locations[0], 14, 5, false},
		{"hole edge", locations[0], 12, 5, true},
		{"between components", locations[0], 25, 5, false},
		{"second component", locations[0], 32, 7, true},
		{"diagonal edge", locations[0], 32, 5, true},
		{"outside diagonal", locations[0], 33, 5, false},
		{"east of split", locations[1], 179, 21, true},
		{"west of split", locations[1], -179, 21, true},
		{"outside the split", locations[1], 0, 21, false},
		{"other sign at dateline", locations[2], -180, 21, true},
		{"zero value", Location{}, 0, 0, false},
		{"invalid longitude", locations[0], 181, 2, false},
		{"invalid latitude", locations[0], 15, 91, false},
		{"not a number", locations[0], math.NaN(), 2, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.location.Geometry.Contains(tt.lon, tt.lat); got != tt.contains {
				t.Fatalf("Contains(%v, %v) = %v, want %v", tt.lon, tt.lat, got, tt.contains)
			}
		})
	}
}
