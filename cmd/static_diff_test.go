package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OneBusAway/go-gtfs"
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
		BeforeRepeated: []string{}, AfterRepeated: []string{},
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

func TestCompareSchedulesFindsChangeInEachField(t *testing.T) {
	const (
		tripColumns = "wheelchair_accessible,bikes_allowed,cars_allowed,safe_duration_factor,safe_duration_offset"
		stopColumns = "shape_dist_traveled,pickup_booking_rule_id,drop_off_booking_rule_id,safe_duration_factor,safe_duration_offset"
	)
	for _, tc := range []struct {
		name, trip, stop string
		want             []changedTrip
	}{
		{"no change", "1,1,1,1.5,60", "2.5,X,X,1.5,60", []changedTrip{}},
		{"wheelchair_accessible", "2,1,1,1.5,60", "2.5,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"trips"}}}},
		{"bikes_allowed", "1,2,1,1.5,60", "2.5,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"trips"}}}},
		{"cars_allowed", "1,1,2,1.5,60", "2.5,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"trips"}}}},
		{"trip safe_duration_factor", "1,1,1,2,60", "2.5,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"trips"}}}},
		{"trip safe_duration_offset", "1,1,1,1.5,", "2.5,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"trips"}}}},
		{"shape_dist_traveled", "1,1,1,1.5,60", "2.6,X,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"stop_times"}}}},
		{"pickup_booking_rule_id", "1,1,1,1.5,60", "2.5,Y,X,1.5,60", []changedTrip{{ID: "T", Fields: []string{"stop_times"}}}},
		{"drop_off_booking_rule_id", "1,1,1,1.5,60", "2.5,X,,1.5,60", []changedTrip{{ID: "T", Fields: []string{"stop_times"}}}},
		{"stop time safe_duration_factor", "1,1,1,1.5,60", "2.5,X,X,2,60", []changedTrip{{ID: "T", Fields: []string{"stop_times"}}}},
		{"stop time safe_duration_offset", "1,1,1,1.5,60", "2.5,X,X,1.5,", []changedTrip{{ID: "T", Fields: []string{"stop_times"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			feed := func(trip, stop string) *gtfs.Static {
				return parseStaticDiffFeed(t, map[string]string{
					"booking_rules.txt": "booking_rule_id,booking_type\nX,0\nY,0",
					"trips.txt":         "route_id,service_id,trip_id," + tripColumns + "\nR,S,T," + trip,
					"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence," + stopColumns +
						"\nT,08:00:00,08:00:00,A,1,,,,,\nT,08:05:00,08:05:00,B,2," + stop,
				})
			}
			got := compareSchedules(feed("1,1,1,1.5,60", "2.5,X,X,1.5,60"), feed(tc.trip, tc.stop))
			if diff := cmp.Diff(tc.want, got.Changed); diff != "" {
				t.Errorf("changed trips (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCompareSchedulesListsRepeatedTrips(t *testing.T) {
	// The parser gives the stop times to the last trip with an ID, so that one
	// is compared.
	feed := func(trips string) *gtfs.Static {
		return parseStaticDiffFeed(t, map[string]string{
			"trips.txt": "route_id,service_id,trip_id,trip_headsign\n" + trips,
			"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\n" +
				"T,08:00:00,08:00:00,A,1\nT,08:05:00,08:05:00,B,2\nU,08:00:00,08:00:00,A,1\nU,08:05:00,08:05:00,B,2",
		})
	}
	once := feed("R,S,T,North\nR,S,U,North")
	repeated := feed("R,S,U,South\nR,S,T,East\nR,S,T,South\nR,S,U,North\nR,S,T,North")

	for _, tc := range []struct {
		name                          string
		before, after                 *gtfs.Static
		beforeRepeated, afterRepeated []string
	}{
		{"before", repeated, once, []string{"T", "U"}, []string{}},
		{"after", once, repeated, []string{}, []string{"T", "U"}},
		{"both", repeated, repeated, []string{"T", "U"}, []string{"T", "U"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compareSchedules(tc.before, tc.after)
			want := staticScheduleDiff{
				Added: []string{}, Removed: []string{}, Changed: []changedTrip{},
				BeforeWarnings: len(tc.before.Warnings), AfterWarnings: len(tc.after.Warnings),
				BeforeRepeated: tc.beforeRepeated, AfterRepeated: tc.afterRepeated,
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("schedule comparison (-want +got):\n%s", diff)
			}
		})
	}
}

func parseStaticDiffFeed(t *testing.T, files map[string]string) *gtfs.Static {
	t.Helper()
	all := map[string]string{
		"agency.txt":   "agency_id,agency_name,agency_url,agency_timezone\na,Transit,https://example.org,UTC",
		"routes.txt":   "route_id,route_type\nR,3",
		"stops.txt":    "stop_id,stop_name,stop_lat,stop_lon\nA,Start,40,-70\nB,End,40.1,-70.1",
		"calendar.txt": "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nS,1,1,1,1,1,1,1,20261201,20261231",
	}
	maps.Copy(all, files)
	feed, err := gtfs.ParseStatic(zipFiles(t, all), gtfs.ParseStaticOptions{SkipShapes: true})
	if err != nil {
		t.Fatal(err)
	}
	return feed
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
	archive := zipFiles(t, map[string]string{
		"agency.txt":         "agency_id,agency_name,agency_url,agency_timezone\na,Transit,https://example.org,UTC",
		"routes.txt":         "route_id,route_type\nR,3\nQ,3",
		"stops.txt":          "stop_id,stop_name,stop_lat,stop_lon\nA,Start,40,-70\nB,End,40.1,-70.1",
		"calendar.txt":       calendarHeader + "\nS,1,1,1,1,1,1,1,20261201,20261231\nC,1,1,1,1,1,1,1,20261201,20261231",
		"calendar_dates.txt": "service_id,date,exception_type\n" + exceptions,
		"trips.txt":          "route_id,service_id,trip_id\n" + trips,
		"stop_times.txt":     stopTimes,
		"frequencies.txt":    "trip_id,start_time,end_time,headway_secs,exact_times\nfrequencies,08:00:00,09:00:00," + headway + ",1",
	})
	if err := os.WriteFile(path, archive, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func zipFiles(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, data := range files {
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
	return archive.Bytes()
}
