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
			"levels.txt":   "level_id,level_index,level_name\nstreet,0,Street\nmezz,1,Mezzanine",
			"stops.txt":    "stop_id,stop_name,stop_lat,stop_lon,location_type,parent_station,wheelchair_boarding,stop_code,level_id,stop_desc,tts_stop_name,stop_url,direction\n" + stops,
		})
		path := filepath.Join(t.TempDir(), "stops.zip")
		if err := os.WriteFile(path, archive, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	before := writeFixture("S,Station,40,-70,1,,1\nX,Old Station,41,-71,1,,1\nP,Old Platform,40.1,-70.1,0,S,1,,,Old description,Old speech,https://example.org/old,North\nD,Closed,42,-72,0,,0\nC,Code,40.5,-70.5,0,,0,123\nL,Level,40.6,-70.6,0,S,0,,street")
	after := writeFixture("S,Station,40,-70,1,,1\nX,Old Station,41,-71,1,,1\nP,New Platform,40.2,-70.1,0,X,2,,,New description,New speech,https://example.org/new,South\nN,New,43,-73,0,,0\nC,Code,40.5,-70.5,0,,0,456\nL,Level,40.6,-70.6,0,S,0,,mezz")
	var stdout bytes.Buffer
	app := newApp()
	app.Writer = &stdout
	if err := app.Run([]string{"gtfs", "diff-stops", before, after}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Added   []string      `json:"added_stops"`
		Removed []string      `json:"removed_stops"`
		Changed []changedStop `json:"changed_stops"`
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
	wantChanged := []changedStop{
		{ID: "C", Fields: []string{"stop_code"}},
		{ID: "L", Fields: []string{"level_id"}},
		{ID: "P", Fields: []string{"name", "position", "parent_station", "wheelchair_boarding", "stop_desc", "tts_stop_name", "stop_url", "direction"}},
	}
	if diff := cmp.Diff(wantChanged, got.Changed); diff != "" {
		t.Errorf("changed stops (-want +got): %s", diff)
	}
}
