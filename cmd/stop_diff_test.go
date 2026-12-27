package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDiffStopsFindsMovedRenamedAndReassignedStops(t *testing.T) {
	writeFixture := func(stops string) string {
		t.Helper()
		archive := zipFiles(t, map[string]string{
			"agency.txt":   "agency_id,agency_name,agency_url,agency_timezone\na,Transit,https://example.org,UTC",
			"routes.txt":   "route_id,route_type\nR,3",
			"calendar.txt": "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nS,1,1,1,1,1,1,1,20261201,20261231",
			"trips.txt":    "route_id,service_id,trip_id\nR,S,T",
			"stops.txt":    "stop_id,stop_name,stop_lat,stop_lon,location_type,parent_station,wheelchair_boarding\n" + stops,
		})
		path := filepath.Join(t.TempDir(), "stops.zip")
		if err := os.WriteFile(path, archive, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	before := writeFixture("S,Station,40,-70,1,,1\nX,Old Station,41,-71,1,,1\nP,Old Platform,40.1,-70.1,0,S,1\nD,Closed,42,-72,0,,0")
	after := writeFixture("S,Station,40,-70,1,,1\nX,Old Station,41,-71,1,,1\nP,New Platform,40.2,-70.1,0,X,2\nN,New,43,-73,0,,0")
	var stdout bytes.Buffer
	app := newApp()
	app.Writer = &stdout
	if err := app.Run([]string{"gtfs", "diff-stops", before, after}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Added   []string `json:"added_stops"`
		Removed []string `json:"removed_stops"`
		Changed []struct {
			ID     string   `json:"stop_id"`
			Fields []string `json:"fields"`
		} `json:"changed_stops"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("decode stop changes: %v", err)
	}
	if diff := cmp.Diff([]string{"N"}, got.Added); diff != "" {
		t.Errorf("added stops (-want +got): %s", diff)
	}
	if diff := cmp.Diff([]string{"D"}, got.Removed); diff != "" {
		t.Errorf("removed stops (-want +got): %s", diff)
	}
	if len(got.Changed) != 1 || got.Changed[0].ID != "P" {
		t.Fatalf("changed stops = %+v, want the moved platform", got.Changed)
	}
	if diff := cmp.Diff([]string{"name", "position", "parent_station", "wheelchair_boarding"}, got.Changed[0].Fields); diff != "" {
		t.Errorf("changed fields (-want +got): %s", diff)
	}
}
