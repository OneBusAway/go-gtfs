package gtfs

import (
	"testing"
	"time"
)

func TestHeadwayWindowsAtDownstreamStop(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,Loop,40.1,-70.1", "C,End,40.2,-70.2").
		add("calendar_dates.txt", "service_id,date,exception_type", "serv,20261227,1", "only_monday,20261228,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,serv,headway", "route_id,serv,exact", "route_id,only_monday,other").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence,pickup_type",
			"headway,06:00:00,06:00:00,A,1,0", "headway,06:08:00,06:10:00,B,2,0", "headway,06:22:00,06:22:00,B,3,1",
			"headway,06:30:00,06:30:00,C,4,0", "exact,06:00:00,06:00:00,B,1,0", "exact,06:05:00,06:05:00,C,2,0",
			"other,06:00:00,06:00:00,B,1,0", "other,06:05:00,06:05:00,C,2,0").
		add("frequencies.txt", "trip_id,start_time,end_time,headway_secs,exact_times",
			"headway,23:55:00,25:00:00,600,0", "exact,23:55:00,25:00:00,600,1", "other,23:55:00,25:00:00,600,0").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	anchor := ServiceTime(day, 0)
	loop := &feed.Stops[1]
	got := feed.HeadwayWindowsAt(loop, day)
	if len(got) != 1 {
		t.Fatalf("windows = %+v, want one boardable headway-only window", got)
	}
	w := got[0]
	if w.Trip.ID != "headway" || w.Visit.StopSequence != 2 || w.Headway != 10*time.Minute ||
		!w.Start.Equal(anchor.Add(24*time.Hour+5*time.Minute)) ||
		!w.End.Equal(anchor.Add(25*time.Hour+10*time.Minute)) {
		t.Errorf("window = %+v, want the shifted December 27 overnight window", w)
	}
	if terminal := feed.HeadwayWindowsAt(&feed.Stops[2], day); len(terminal) != 0 {
		t.Errorf("terminal windows = %+v, want none", terminal)
	}
}

func TestHeadwayWindowsAtSkipsUnresolvedTimes(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,Boarding,40.1,-70.1", "C,End,40.2,-70.2").
		add("calendar_dates.txt", "service_id,date,exception_type", "serv,20261227,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,serv,untimed-first", "route_id,serv,untimed-visit", "route_id,serv,midnight").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"untimed-first,,,A,1", "untimed-first,06:10:00,06:10:00,B,2", "untimed-first,06:30:00,06:30:00,C,3",
			"untimed-visit,00:00:00,00:00:00,A,1", "untimed-visit,,,B,2", "untimed-visit,,,C,3",
			"midnight,00:00:00,00:00:00,A,1", "midnight,00:01:00,00:01:00,B,2", "midnight,00:30:00,00:30:00,C,3").
		add("frequencies.txt", "trip_id,start_time,end_time,headway_secs,exact_times",
			"untimed-first,08:00:00,09:00:00,600,0", "untimed-visit,08:00:00,09:00:00,600,0", "midnight,08:00:00,09:00:00,600,0").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	windows := feed.HeadwayWindowsAt(&feed.Stops[1], date)
	wantStart := time.Date(2026, 12, 27, 8, 1, 0, 0, time.UTC)
	if len(windows) != 1 || windows[0].Trip.ID != "midnight" || !windows[0].Start.Equal(wantStart) {
		t.Fatalf("boarding windows = %+v, want only the window from the published midnight template at %v", windows, wantStart)
	}
}
