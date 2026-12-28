package gtfs

import (
	"testing"
	"time"
)

func TestExactFrequencyDepartureAtMidnightWithFirstStopDwell(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,End,40.1,-70.1").
		add("calendar_dates.txt", "service_id,date,exception_type", "serv,20261227,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,serv,run").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"run,07:58:00,08:00:00,A,1", "run,08:10:00,08:10:00,B,2").
		add("frequencies.txt", "trip_id,start_time,end_time,headway_secs,exact_times", "run,00:00:00,00:20:00,600,1").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	anchor := ServiceTime(date, 0)
	got := feed.ScheduledDeparturesAt(&feed.Stops[0], date, 0, 20*time.Minute)
	if len(got) != 2 {
		t.Fatalf("departures = %+v, want 00:00 and 00:10", got)
	}
	for i, departure := range got {
		want := anchor.Add(time.Duration(i) * 10 * time.Minute)
		if !departure.Time.Equal(want) || !departure.TripStart.Equal(want) {
			t.Errorf("departure #%d = %+v, want start at %v", i, departure, want)
		}
	}
}
