package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/warnings"
	"github.com/google/go-cmp/cmp"
)

func shortRowsFeed() *zipBuilder {
	return newZipBuilderWithDefaults().add(
		"stops.txt", "stop_id,stop_name,zone_id", "s1,One,", "s2,Two,", "s3,Three,z",
	).add(
		"trips.txt", "route_id,service_id,trip_id,shape_id", "route_id,service_id,t1,sh1",
	).add(
		"stop_times.txt", "trip_id,stop_id,arrival_time,departure_time,stop_sequence,stop_headsign",
		"t1,s1,08:00:00,08:00:00,1,", "t1,s2,,,2,", "t1,s3,08:20:00,08:20:00,3,Downtown",
	).add(
		"shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
		"sh1,47.1,-122.1,1,", "sh1,47.2,-122.2,2,",
	)
}

func TestParseStatic_ShortRows(t *testing.T) {
	want, err := ParseStatic(shortRowsFeed().build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// The same feed without the empty fields at the end of some rows.
	feed := shortRowsFeed().add(
		"stops.txt", "stop_id,stop_name,zone_id", "s1,One,", "s2,Two", "s3,Three,z",
	).add(
		"stop_times.txt", "trip_id,stop_id,arrival_time,departure_time,stop_sequence,stop_headsign",
		"t1,s1,08:00:00,08:00:00,1", "t1,s2,,,2", "t1,s3,08:20:00,08:20:00,3,Downtown",
	).add(
		"shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
		"sh1,47.1,-122.1,1,", "sh1,47.2,-122.2,2",
	).build()
	got, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want.Stops, got.Stops); diff != "" {
		t.Errorf("stops (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want.Trips, got.Trips); diff != "" {
		t.Errorf("trips (-want +got):\n%s", diff)
	}
	wantWarnings := map[constants.StaticFile]warnings.StaticWarningKind{
		constants.StopsFile:     warnings.ShortRows{Count: 1, FirstRowNumber: 2},
		constants.StopTimesFile: warnings.ShortRows{Count: 2, FirstRowNumber: 1},
		constants.ShapesFile:    warnings.ShortRows{Count: 1, FirstRowNumber: 2},
	}
	gotWarnings := map[constants.StaticFile]warnings.StaticWarningKind{}
	for _, w := range got.Warnings {
		gotWarnings[w.File] = w.Kind
	}
	if diff := cmp.Diff(wantWarnings, gotWarnings); diff != "" || len(got.Warnings) != len(wantWarnings) {
		t.Errorf("got %d warnings (-want +got):\n%s", len(got.Warnings), diff)
	}

	streamed := streamedStatic(t, feed, ParseStaticOptions{})
	if diff := cmp.Diff(got.Trips[0].StopTimes, streamed.Trips[0].StopTimes); diff != "" {
		t.Errorf("streamed stop times (-parsed +streamed):\n%s", diff)
	}
	if diff := cmp.Diff(got.Shapes, streamed.Shapes); diff != "" {
		t.Errorf("streamed shapes (-parsed +streamed):\n%s", diff)
	}
	if diff := cmp.Diff(got.Warnings, streamed.Warnings); diff != "" {
		t.Errorf("streamed warnings (-parsed +streamed):\n%s", diff)
	}
}

func TestParseStatic_ShortRowWithoutRequiredField(t *testing.T) {
	feed := shortRowsFeed().add(
		"stop_times.txt", "trip_id,stop_id,arrival_time,departure_time,stop_sequence",
		"t1,s1,08:00:00,08:00:00,1", "t1,s2", "t1,s3,08:20:00,08:20:00,3",
	).build()
	got, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Without a stop_sequence, the second row cannot be used.
	if n := len(got.Trips[0].StopTimes); n != 2 {
		t.Errorf("got %d stop times, want 2", n)
	}
}

func TestParseStatic_RowsStillRejected(t *testing.T) {
	for name, row := range map[string]string{
		"too many fields": "s2,Two,,",
		"only spaces":     "  ",
	} {
		t.Run(name, func(t *testing.T) {
			feed := shortRowsFeed().add("stops.txt", "stop_id,stop_name,zone_id", "s1,One,", row, "s3,Three,z").build()
			_, err := ParseStatic(feed, ParseStaticOptions{})
			want := `failed to read "stops.txt": record on line 3: wrong number of fields`
			if err == nil || err.Error() != want {
				t.Errorf("got error %v, want %s", err, want)
			}
		})
	}
}
