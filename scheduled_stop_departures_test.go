package gtfs

import (
	"slices"
	"testing"
	"time"
)

func TestScheduledStopDepartures(t *testing.T) {
	data := newZipBuilder().add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a,Transit,https://example.org,America/New_York").
		add("routes.txt", "route_id,route_type", "loop,3").
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "P,Platform,40.1,-70.1").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"running,1,1,1,1,1,1,1,20261001,20261130", "excepted,1,1,1,1,1,1,1,20261001,20261130").
		add("calendar_dates.txt", "service_id,date,exception_type", "excepted,20261101,2").
		add("trips.txt", "route_id,service_id,trip_id", "loop,running,fixed", "loop,running,exact", "loop,running,headway", "loop,excepted,removed", "loop,running,drop-off").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence,pickup_type",
			"fixed,00:00:00,00:00:00,A,1,0", "fixed,24:20:00,24:20:00,P,2,0", "fixed,24:21:00,24:21:00,P,3,0",
			"exact,00:00:00,00:00:00,A,1,0", "exact,00:04:00,00:04:00,P,2,0", "exact,00:08:00,00:08:00,P,3,0",
			"headway,00:00:00,00:00:00,A,1,0", "headway,00:09:00,00:09:00,P,2,0", "headway,00:15:00,00:15:00,A,3,0",
			"removed,24:25:00,24:25:00,P,1,0", "removed,24:31:00,24:31:00,A,2,0",
			"drop-off,24:15:00,24:15:00,P,1,1", "drop-off,24:30:00,24:30:00,A,2,0").
		add("frequencies.txt", "trip_id,start_time,end_time,headway_secs,exact_times",
			"exact,24:00:00,24:30:00,600,1", "headway,24:00:00,25:00:00,600,0").build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var platform *Stop
	for i := range feed.Stops {
		if feed.Stops[i].Id == "P" {
			platform = &feed.Stops[i]
		}
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 11, 1, 12, 0, 0, 0, loc)
	got := feed.ScheduledDeparturesAt(platform, day, 24*time.Hour+14*time.Minute, 24*time.Hour+28*time.Minute)
	var trips []string
	var minutes []int
	for _, departure := range got {
		trips = append(trips, departure.Trip.ID)
		minutes = append(minutes, departure.Time.Minute())
	}
	if !slices.Equal(trips, []string{"exact", "fixed", "exact"}) || !slices.Equal(minutes, []int{14, 20, 24}) {
		t.Fatalf("departures = %v at %v, want three sorted boardable visits", trips, minutes)
	}
	if want := time.Date(2026, 11, 2, 0, 14, 0, 0, loc); !got[0].Time.Equal(want) {
		t.Errorf("first departure = %v, want %v", got[0].Time, want)
	}
	if got[0].Visit.StopSequence != 2 || got[2].Visit.StopSequence != 2 || got[2].TripStart.Sub(got[0].TripStart) != 10*time.Minute {
		t.Fatalf("exact departures lost their run identity: %+v", got)
	}
}
