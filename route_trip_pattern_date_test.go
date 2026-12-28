package gtfs

import (
	"testing"
	"time"
)

func TestRouteTripPatternsApplyCalendarExceptions(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon",
			"A,Start,40,-70", "B,Middle,40.1,-70.1", "C,End,40.2,-70.2").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"weekday,1,1,1,1,1,0,0,20261201,20261231").
		add("calendar_dates.txt", "service_id,date,exception_type", "weekday,20261228,2", "holiday,20261228,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,weekday,local", "route_id,holiday,express").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"local,08:00:00,08:00:00,A,1", "local,08:05:00,08:05:00,B,2", "local,08:10:00,08:10:00,C,3",
			"express,09:00:00,09:00:00,A,1", "express,09:10:00,09:10:00,C,2").
		build()
	for _, mode := range []StopTimesMode{StopTimesFull, StopTimesStopsOnly} {
		feed, err := ParseStatic(data, ParseStaticOptions{StopTimes: mode})
		if err != nil {
			t.Fatal(err)
		}
		route := &feed.Routes[0]
		if all := feed.RouteTripPatterns(route); len(all) != 2 {
			t.Errorf("mode %d all patterns = %+v, want two", mode, all)
		}
		for day, want := range map[int]string{28: "express", 29: "local"} {
			date := time.Date(2026, time.December, day, 0, 0, 0, 0, time.UTC)
			got := feed.RouteTripPatternsOn(route, date)
			if len(got) != 1 || len(got[0].Trips) != 1 || got[0].Trips[0].ID != want {
				t.Errorf("mode %d date %s patterns = %+v, want only %s", mode, date, got, want)
			}
		}
	}
}
