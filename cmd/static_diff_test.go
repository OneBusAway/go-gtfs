package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestStaticDiffCommand(t *testing.T) {
	before := writeStaticDiffFixture(t, false)
	after := writeStaticDiffFixture(t, true)
	var stdout bytes.Buffer
	app := newApp()
	app.Writer = &stdout
	if err := app.Run([]string{"gtfs", "diff-static", before, after}); err != nil {
		t.Fatal(err)
	}
	var got staticScheduleDiff
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("decode report %q: %v", stdout.String(), err)
	}
	want := staticScheduleDiff{
		Added: []string{"added"}, Removed: []string{"removed"},
		Changed: []changedTrip{
			{ID: "calendar-only", Fields: []string{"calendar"}},
			{ID: "frequencies", Fields: []string{"frequencies"}},
			{ID: "rerouted", Fields: []string{"trips"}},
			{ID: "shifted", Fields: []string{"stop_times"}},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("schedule comparison (-want +got):\n%s", diff)
	}
}

func TestStaticDiffDoesNotEmitPartialReport(t *testing.T) {
	before := writeStaticDiffFixture(t, false)
	after := filepath.Join(t.TempDir(), "missing.zip")
	var stdout bytes.Buffer
	app := newApp()
	app.Writer = &stdout
	err := app.Run([]string{"gtfs", "diff-static", before, after})
	if err == nil || !strings.Contains(err.Error(), "after feed") || stdout.Len() != 0 {
		t.Fatalf("command output = %q, error = %v", stdout.String(), err)
	}
}

func writeStaticDiffFixture(t *testing.T, candidate bool) string {
	t.Helper()
	const calendarHeader = "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date"
	trips := "R,S,removed\nR,S,stable\nR,S,shifted\nR,C,calendar-only\nR,S,rerouted\nR,S,frequencies"
	exceptions := "S,20261227,2\nS,20261228,2\nC,20261226,2"
	headway := "600"
	changedVisit := "08:05:00"
	addedOrRemoved := "removed"
	if candidate {
		trips = "R,S,frequencies\nQ,S,rerouted\nR,C,calendar-only\nR,S,shifted\nR,S,stable\nR,S,added"
		exceptions = "C,20261225,2\nS,20261228,2\nS,20261227,2"
		headway = "900"
		changedVisit = "08:06:00"
		addedOrRemoved = "added"
	}
	stopTimes := "trip_id,arrival_time,departure_time,stop_id,stop_sequence\n"
	for _, id := range []string{addedOrRemoved, "stable", "shifted", "calendar-only", "rerouted", "frequencies"} {
		end := "08:05:00"
		if id == "shifted" {
			end = changedVisit
		}
		stopTimes += id + ",08:00:00,08:00:00,A,1\n" + id + "," + end + "," + end + ",B,2\n"
	}

	path := filepath.Join(t.TempDir(), "schedule.zip")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, data := range map[string]string{
		"agency.txt":         "agency_id,agency_name,agency_url,agency_timezone\na,Transit,https://example.org,UTC",
		"routes.txt":         "route_id,route_type\nR,3\nQ,3",
		"stops.txt":          "stop_id,stop_name,stop_lat,stop_lon\nA,Start,40,-70\nB,End,40.1,-70.1",
		"calendar.txt":       calendarHeader + "\nS,1,1,1,1,1,1,1,20261201,20261231\nC,1,1,1,1,1,1,1,20261201,20261231",
		"calendar_dates.txt": "service_id,date,exception_type\n" + exceptions,
		"trips.txt":          "route_id,service_id,trip_id\n" + trips,
		"stop_times.txt":     stopTimes,
		"frequencies.txt":    "trip_id,start_time,end_time,headway_secs,exact_times\nfrequencies,08:00:00,09:00:00," + headway + ",1",
	} {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
