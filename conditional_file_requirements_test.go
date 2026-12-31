package gtfs

import (
	"bytes"
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func hasWarningKind[T warnings.StaticWarningKind](static *Static) bool {
	for _, warning := range static.Warnings {
		if _, ok := warning.Kind.(T); ok {
			return true
		}
	}
	return false
}

func TestParseStatic_ConditionalServiceCalendarFiles(t *testing.T) {
	t.Run("both files missing", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			remove("calendar.txt").
			remove("calendar_dates.txt").
			build()

		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ServiceDatesMissing](static) {
			t.Fatalf("warnings = %+v, want ServiceDatesMissing", static.Warnings)
		}
	})

	t.Run("calendar only", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().remove("calendar_dates.txt").build()
		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.ServiceDatesMissing](static) {
			t.Fatalf("warnings = %+v, unexpected ServiceDatesMissing", static.Warnings)
		}
	})

	t.Run("calendar dates only", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			remove("calendar.txt").
			add("calendar_dates.txt", "service_id,date,exception_type", "service_id,20220505,1").
			build()
		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.ServiceDatesMissing](static) {
			t.Fatalf("warnings = %+v, unexpected ServiceDatesMissing", static.Warnings)
		}
	})

	t.Run("both files empty", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("calendar.txt", "").
			add("calendar_dates.txt", "").
			build()
		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ServiceDatesMissing](static) {
			t.Fatalf("warnings = %+v, want ServiceDatesMissing", static.Warnings)
		}
	})
}

func continuousBehaviorFeed(routePickup, routeDropOff, stopPickup, stopDropOff string) []byte {
	return newZipBuilderWithDefaults().
		add("routes.txt", "route_id,route_type,continuous_pickup,continuous_drop_off", "route_id,3,"+routePickup+","+routeDropOff).
		add("stop_times.txt",
			"trip_id,stop_id,arrival_time,departure_time,stop_sequence,continuous_pickup,continuous_drop_off",
			"trip_id,stop_id,08:00:00,08:00:00,1,"+stopPickup+","+stopDropOff).
		build()
}

func TestParseStatic_RequiresShapesForContinuousBehavior(t *testing.T) {
	t.Run("route policy inherited by stop times", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("0", "", "", ""), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, want ShapesRequired", static.Warnings)
		}
	})

	t.Run("stop time enables continuous pickup", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("", "", "0", ""), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, want ShapesRequired", static.Warnings)
		}
	})

	t.Run("stop time enables continuous drop-off", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("", "", "", "2"), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, want ShapesRequired", static.Warnings)
		}
	})

	t.Run("stop time overrides route policy to no continuous pickup", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("0", "", "1", ""), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, unexpected ShapesRequired", static.Warnings)
		}
	})

	t.Run("shapes file is present", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("routes.txt", "route_id,route_type,continuous_pickup", "route_id,3,0").
			add("stop_times.txt",
				"trip_id,stop_id,arrival_time,departure_time,stop_sequence",
				"trip_id,stop_id,08:00:00,08:00:00,1").
			add("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence", "shape,47.0,-122.0,1").
			build()
		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, unexpected ShapesRequired", static.Warnings)
		}
	})

	t.Run("SkipShapes does not hide a shapes file in the archive", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("routes.txt", "route_id,route_type,continuous_pickup", "route_id,3,0").
			add("stop_times.txt",
				"trip_id,stop_id,arrival_time,departure_time,stop_sequence",
				"trip_id,stop_id,08:00:00,08:00:00,1").
			add("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence", "shape,47.0,-122.0,1").
			build()
		static, err := ParseStatic(feed, ParseStaticOptions{SkipShapes: true})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, unexpected ShapesRequired", static.Warnings)
		}
	})

	t.Run("stop times stops-only mode detects continuous behavior", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("", "", "0", ""), ParseStaticOptions{StopTimes: StopTimesStopsOnly})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, want ShapesRequired", static.Warnings)
		}
	})

	t.Run("stream mode matches full parser", func(t *testing.T) {
		feed := continuousBehaviorFeed("", "", "0", "")
		want, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseStaticStream(bytes.NewReader(feed), int64(len(feed)), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](want) {
			t.Errorf("ParseStatic warnings = %+v, want ShapesRequired", want.Warnings)
		}
		if !hasWarningKind[warnings.ShapesRequired](got.Static) {
			t.Errorf("ParseStaticStream warnings = %+v, want ShapesRequired", got.Static.Warnings)
		}
	})

	t.Run("StopTimesNone can still inspect route-level behavior", func(t *testing.T) {
		static, err := ParseStatic(continuousBehaviorFeed("0", "", "", ""), ParseStaticOptions{StopTimes: StopTimesNone})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.ShapesRequired](static) {
			t.Fatalf("warnings = %+v, want ShapesRequired", static.Warnings)
		}
	})
}

func elevatorPathwayFeed(withLevels bool, pathwayMode string) []byte {
	builder := newZipBuilderWithDefaults().
		add("stops.txt",
			"stop_id,location_type,parent_station,stop_access",
			"station,1,,",
			"entrance,2,station,",
			"node,3,station,").
		add("pathways.txt",
			"pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional",
			"pathway,entrance,node,"+pathwayMode+",1")
	if withLevels {
		builder.add("levels.txt", "level_id,level_index", "street,0")
	}
	return builder.build()
}

func TestParseStatic_RequiresLevelsForElevatorPathways(t *testing.T) {
	t.Run("elevator pathway without levels", func(t *testing.T) {
		static, err := ParseStatic(elevatorPathwayFeed(false, "5"), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.LevelsRequired](static) {
			t.Fatalf("warnings = %+v, want LevelsRequired", static.Warnings)
		}
	})

	t.Run("elevator pathway with levels", func(t *testing.T) {
		static, err := ParseStatic(elevatorPathwayFeed(true, "5"), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.LevelsRequired](static) {
			t.Fatalf("warnings = %+v, unexpected LevelsRequired", static.Warnings)
		}
	})

	t.Run("invalid elevator pathway still requires levels", func(t *testing.T) {
		feed := newZipBuilderWithDefaults().
			add("stops.txt", "stop_id,location_type,parent_station,stop_access", "station,1,,", "entrance,2,station,").
			add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional", "pathway,entrance,missing,5,1").
			build()
		static, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !hasWarningKind[warnings.LevelsRequired](static) {
			t.Fatalf("warnings = %+v, want LevelsRequired", static.Warnings)
		}
	})

	t.Run("non-elevator pathway without levels", func(t *testing.T) {
		static, err := ParseStatic(elevatorPathwayFeed(false, "1"), ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if hasWarningKind[warnings.LevelsRequired](static) {
			t.Fatalf("warnings = %+v, unexpected LevelsRequired", static.Warnings)
		}
	})
}

// A file with a header but no rows provides nothing, so it does not satisfy a
// conditional requirement.
func TestParseStatic_HeaderOnlyConditionalFiles(t *testing.T) {
	const (
		calendarHeader      = "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date"
		calendarDatesHeader = "service_id,date,exception_type"
		shapesHeader        = "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence"
	)
	continuousFeed := func(shapes ...string) []byte {
		return newZipBuilderWithDefaults().
			add("routes.txt", "route_id,route_type,continuous_pickup", "route_id,3,0").
			add("stop_times.txt",
				"trip_id,stop_id,arrival_time,departure_time,stop_sequence",
				"trip_id,stop_id,08:00:00,08:00:00,1").
			add("shapes.txt", shapes...).
			build()
	}
	elevatorFeed := func(levels ...string) []byte {
		return newZipBuilderWithDefaults().
			add("stops.txt", "stop_id,location_type,parent_station", "station,1,", "entrance,2,station", "node,3,station").
			add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional", "pathway,entrance,node,5,1").
			add("levels.txt", levels...).
			build()
	}

	for _, tc := range []struct {
		name string
		feed []byte
		opts ParseStaticOptions
		has  func(*Static) bool
		want bool
	}{
		{
			name: "both calendar files header-only",
			feed: newZipBuilderWithDefaults().
				add("calendar.txt", calendarHeader).
				add("calendar_dates.txt", calendarDatesHeader, "").
				build(),
			has:  hasWarningKind[warnings.ServiceDatesMissing],
			want: true,
		},
		{
			name: "calendar.txt header-only, calendar_dates.txt absent",
			feed: newZipBuilderWithDefaults().add("calendar.txt", calendarHeader).build(),
			has:  hasWarningKind[warnings.ServiceDatesMissing],
			want: true,
		},
		{
			name: "calendar.txt header-only, calendar_dates.txt has rows",
			feed: newZipBuilderWithDefaults().
				add("calendar.txt", calendarHeader).
				add("calendar_dates.txt", calendarDatesHeader, "service_id,20220505,1").
				build(),
			has: hasWarningKind[warnings.ServiceDatesMissing],
		},
		{
			name: "calendar.txt has only an invalid row",
			feed: newZipBuilderWithDefaults().
				add("calendar.txt", calendarHeader, "service_id,1,1,1,1,1,1,1,bad,20220507").
				build(),
			has: hasWarningKind[warnings.ServiceDatesMissing],
		},
		{
			name: "shapes.txt header-only",
			feed: continuousFeed(shapesHeader),
			has:  hasWarningKind[warnings.ShapesRequired],
			want: true,
		},
		{
			name: "shapes.txt header-only with SkipShapes",
			feed: continuousFeed(shapesHeader),
			opts: ParseStaticOptions{SkipShapes: true},
			has:  hasWarningKind[warnings.ShapesRequired],
			want: true,
		},
		{
			name: "shapes.txt first row is short",
			feed: continuousFeed(shapesHeader, "shape,47.0"),
			has:  hasWarningKind[warnings.ShapesRequired],
		},
		{
			name: "levels.txt header-only",
			feed: elevatorFeed("level_id,level_index"),
			has:  hasWarningKind[warnings.LevelsRequired],
			want: true,
		},
		{
			name: "levels.txt first row is unreadable",
			feed: elevatorFeed("level_id,level_index", "street"),
			has:  hasWarningKind[warnings.LevelsRequired],
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			static, err := ParseStatic(tc.feed, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := tc.has(static); got != tc.want {
				t.Errorf("warning present = %t, want %t; warnings = %+v", got, tc.want, static.Warnings)
			}
		})
	}
}
