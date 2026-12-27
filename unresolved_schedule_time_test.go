package gtfs

import (
	"testing"
	"time"
)

func TestScheduledDeparturesDoNotTreatUnresolvedTimesAsMidnight(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,End,40.1,-70.1").
		add("calendar_dates.txt", "service_id,date,exception_type", "service_id,20261227,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,service_id,untimed", "route_id,service_id,midnight").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"untimed,,,A,1", "untimed,00:10:00,00:10:00,B,2",
			"midnight,00:00:00,00:00:00,A,1", "midnight,00:15:00,00:15:00,B,2").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	got := feed.ScheduledDeparturesAt(&feed.Stops[0], date, 0, time.Minute)
	if len(got) != 1 || got[0].Trip.ID != "midnight" || !got[0].Time.Equal(date) {
		t.Fatalf("departures = %+v, want only the published midnight trip", got)
	}
}
