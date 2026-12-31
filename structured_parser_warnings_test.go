package gtfs

import (
	"bytes"
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/warnings"
)

func warningOfKind[T warnings.StaticWarningKind](static *Static) (warnings.StaticWarning, T, bool) {
	for _, warning := range static.Warnings {
		if kind, ok := warning.Kind.(T); ok {
			return warning, kind, true
		}
	}
	var zero T
	return warnings.StaticWarning{}, zero, false
}

func TestParseStatic_ReportsMissingRequiredColumnsAcrossTables(t *testing.T) {
	tests := []struct {
		name       string
		file       constants.StaticFile
		lines      []string
		wantColumn string
	}{
		{name: "routes", file: constants.RoutesFile, lines: []string{"route_id", "route"}, wantColumn: "route_type"},
		{name: "stops", file: constants.StopsFile, lines: []string{"stop_name", "Stop"}, wantColumn: "stop_id"},
		{name: "calendar", file: constants.CalendarFile, lines: []string{"service_id,monday", "service_id,1"}, wantColumn: "tuesday"},
		{name: "calendar dates", file: constants.CalendarDatesFile, lines: []string{"service_id,date", "service_id,20220505"}, wantColumn: "exception_type"},
		{name: "trips", file: constants.TripsFile, lines: []string{"route_id,service_id", "route_id,service_id"}, wantColumn: "trip_id"},
		{name: "stop times", file: constants.StopTimesFile, lines: []string{"trip_id,stop_id", "trip_id,stop_id"}, wantColumn: "stop_sequence"},
		{name: "shapes", file: constants.ShapesFile, lines: []string{"shape_id,shape_pt_lat,shape_pt_lon", "shape,47,-122"}, wantColumn: "shape_pt_sequence"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed := newZipBuilderWithDefaults().add(string(tc.file), tc.lines...).build()
			static, err := ParseStatic(feed, ParseStaticOptions{})
			if err != nil {
				t.Fatal(err)
			}
			for _, warning := range static.Warnings {
				if warning.File != tc.file {
					continue
				}
				kind, ok := warning.Kind.(warnings.MissingColumns)
				if !ok {
					continue
				}
				for _, column := range kind.Columns {
					if column == tc.wantColumn {
						return
					}
				}
			}
			t.Fatalf("warnings = %+v, want MissingColumns for %s containing %q", static.Warnings, tc.file, tc.wantColumn)
		})
	}
}

func TestParseStatic_ReportsSkippedStopAndLocationGroupRows(t *testing.T) {
	feed := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name", ",Missing ID").
		add("location_groups.txt", "location_group_id,location_group_name", ",Missing group ID").
		build()

	static, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	foundStop, foundGroup := false, false
	for _, warning := range static.Warnings {
		kind, ok := warning.Kind.(warnings.RecordSkipped)
		if !ok {
			continue
		}
		switch {
		case warning.File == constants.StopsFile && kind.Entity == "stop":
			foundStop = true
		case warning.File == constants.LocationGroupsFile && kind.Entity == "location group":
			foundGroup = true
		}
	}
	if !foundStop || !foundGroup {
		t.Fatalf("warnings = %+v, want skipped stop and location group rows", static.Warnings)
	}
}

func TestParseStatic_ReportsSkippedRoutesAsWarnings(t *testing.T) {
	feed := newZipBuilderWithDefaults().add(
		"routes.txt",
		"route_id,route_type,agency_id",
		"missing-agency,3,unknown",
	).build()

	static, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	warning, kind, ok := warningOfKind[warnings.RecordSkipped](static)
	if !ok {
		t.Fatalf("warnings = %+v, want RecordSkipped", static.Warnings)
	}
	if warning.File != constants.RoutesFile || warning.RowNumber != 1 {
		t.Errorf("warning location = %s row %d, want routes.txt row 1", warning.File, warning.RowNumber)
	}
	if kind.Entity != "route" || kind.ID != "missing-agency" {
		t.Errorf("warning kind = %+v, want skipped route missing-agency", kind)
	}
	if len(static.Routes) != 0 {
		t.Errorf("got %d routes, want skipped route", len(static.Routes))
	}
}

func TestParseStatic_ReportsMissingRouteColumnsAsWarning(t *testing.T) {
	feed := newZipBuilderWithDefaults().
		add("routes.txt", "route_id", "route").
		build()

	static, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	warning, kind, ok := warningOfKind[warnings.MissingColumns](static)
	if !ok {
		t.Fatalf("warnings = %+v, want MissingColumns", static.Warnings)
	}
	if warning.File != constants.RoutesFile || len(kind.Columns) != 1 || kind.Columns[0] != "route_type" {
		t.Errorf("warning = %+v, want missing route_type in routes.txt", warning)
	}
}

func TestParseStatic_ReportsSkippedTripsAndMissingShapeReferences(t *testing.T) {
	t.Run("unknown route is reported and trip is skipped", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("trips.txt", "route_id,service_id,trip_id", "unknown-route,service_id,trip-x").
			build()

		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		warning, kind, ok := warningOfKind[warnings.RecordSkipped](static)
		if !ok {
			t.Fatalf("warnings = %+v, want RecordSkipped", static.Warnings)
		}
		if warning.File != constants.TripsFile || kind.Entity != "trip" || kind.ID != "trip-x" {
			t.Errorf("warning = %+v, want skipped trip trip-x in trips.txt", warning)
		}
		if len(static.Trips) != 0 {
			t.Errorf("got %d trips, want 0", len(static.Trips))
		}
	})

	t.Run("unknown shape is reported while trip is retained", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence").
			add("trips.txt", "route_id,service_id,trip_id,shape_id", "route_id,service_id,trip-x,missing-shape").
			build()

		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		warning, kind, ok := warningOfKind[warnings.ReferenceNotFound](static)
		if !ok {
			t.Fatalf("warnings = %+v, want ReferenceNotFound", static.Warnings)
		}
		if warning.File != constants.TripsFile || warning.RowNumber != 1 {
			t.Errorf("warning location = %s row %d, want trips.txt row 1", warning.File, warning.RowNumber)
		}
		if kind.Entity != "trip" || kind.ID != "trip-x" || kind.Field != "shape_id" || kind.ReferenceID != "missing-shape" {
			t.Errorf("warning kind = %+v, want missing shape_id missing-shape", kind)
		}
		if len(static.Trips) != 1 || static.Trips[0].Shape != nil {
			t.Errorf("trip should be retained without a shape: %+v", static.Trips)
		}
	})
}

func TestParseStatic_ReportsInvalidStopSequenceInFullAndStopsOnlyModes(t *testing.T) {
	feed := newZipBuilderWithDefaults().add(
		"stop_times.txt",
		"trip_id,stop_id,stop_sequence",
		"trip_id,stop_id,not-an-integer",
	).build()

	for _, mode := range []StopTimesMode{StopTimesFull, StopTimesStopsOnly} {
		t.Run(map[StopTimesMode]string{StopTimesFull: "full", StopTimesStopsOnly: "stops-only"}[mode], func(t *testing.T) {
			static, err := ParseStatic(feed, ParseStaticOptions{StopTimes: mode})
			if err != nil {
				t.Fatal(err)
			}
			warning, kind, ok := warningOfKind[warnings.RecordSkipped](static)
			if !ok {
				t.Fatalf("warnings = %+v, want RecordSkipped", static.Warnings)
			}
			if warning.File != constants.StopTimesFile || warning.RowNumber != 1 || kind.Entity != "stop time" {
				t.Errorf("warning = %+v, want skipped stop time in stop_times.txt row 1", warning)
			}
		})
	}

	stream, err := ParseStaticStream(bytes.NewReader(feed), int64(len(feed)), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := warningOfKind[warnings.RecordSkipped](stream.Static); !ok {
		t.Fatalf("stream warnings = %+v, want RecordSkipped", stream.Static.Warnings)
	}
	warningCount := len(stream.Static.Warnings)
	if err := stream.EachTripStopTimes(func(int, []ScheduledStopTime) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got := len(stream.Static.Warnings); got != warningCount {
		t.Errorf("EachTripStopTimes added %d warnings on its second pass; want none", got-warningCount)
	}
}

func TestParseStatic_ReportsInvalidAndDuplicateShapePoints(t *testing.T) {
	feed := newZipBuilderWithDefaults().add(
		"shapes.txt",
		"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
		"shape-a,47.0,-122.0,1",
		"shape-a,48.0,-122.0,1",
		"shape-a,not-a-number,-122.0,2",
		"shape-a,91.0,-122.0,3",
	).build()

	for _, streamMode := range []bool{false, true} {
		name := "static"
		if streamMode {
			name = "stream"
		}
		t.Run(name, func(t *testing.T) {
			var static *Static
			if streamMode {
				stream, err := ParseStaticStream(bytes.NewReader(feed), int64(len(feed)), ParseStaticOptions{})
				if err != nil {
					t.Fatal(err)
				}
				static = stream.Static
				if _, _, ok := warningOfKind[warnings.ShapeDuplicateSequence](static); ok {
					t.Fatal("duplicate shape warning should be deferred until EachShape reads the points")
				}
				if err := stream.EachShape(func(Shape) error { return nil }); err != nil {
					t.Fatal(err)
				}
				afterFirstRead := len(static.Warnings)
				if _, _, ok := warningOfKind[warnings.ShapeDuplicateSequence](static); !ok {
					t.Fatalf("stream warnings = %+v, want ShapeDuplicateSequence after EachShape", static.Warnings)
				}
				if err := stream.EachShape(func(Shape) error { return nil }); err != nil {
					t.Fatal(err)
				}
				if got := len(static.Warnings); got != afterFirstRead {
					t.Errorf("second EachShape added %d duplicate warnings; want none", got-afterFirstRead)
				}
			} else {
				var err error
				static, err = ParseStatic(feed, ParseStaticOptions{})
				if err != nil {
					t.Fatal(err)
				}
			}

			var duplicateFound, invalidFound bool
			for _, warning := range static.Warnings {
				if duplicate, ok := warning.Kind.(warnings.ShapeDuplicateSequence); ok {
					duplicateFound = true
					if warning.File != constants.ShapesFile || warning.RowNumber != 0 || duplicate.ShapeID != "shape-a" || duplicate.Sequence != 1 {
						t.Errorf("duplicate warning = %+v, want file-level shapes.txt warning for shape-a sequence 1", warning)
					}
				}
				if skipped, ok := warning.Kind.(warnings.RecordSkipped); ok && skipped.Entity == "shape point" {
					invalidFound = true
				}
			}
			if !duplicateFound || !invalidFound {
				t.Errorf("warnings = %+v, want duplicate and invalid shape point warnings", static.Warnings)
			}
		})
	}
}

func TestParseStatic_ReportsInvalidFrequencyRows(t *testing.T) {
	feed := newZipBuilderWithDefaults().add(
		"frequencies.txt",
		"trip_id,start_time,end_time,headway_secs",
		"trip_id,08:00:00,09:00:00,0",
		"unknown-trip,08:00:00,09:00:00,600",
		"trip_id,invalid,09:00:00,600",
	).build()

	static, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got int
	for _, warning := range static.Warnings {
		if skipped, ok := warning.Kind.(warnings.RecordSkipped); ok && skipped.Entity == "frequency" {
			got++
			if warning.File != constants.FrequenciesFile || warning.RowNumber == 0 {
				t.Errorf("frequency warning missing row location: %+v", warning)
			}
		}
	}
	if got != 3 {
		t.Fatalf("got %d skipped-frequency warnings, want 3; warnings=%+v", got, static.Warnings)
	}
}
