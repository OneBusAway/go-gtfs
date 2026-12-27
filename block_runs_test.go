package gtfs

import (
	"slices"
	"testing"
	"time"
)

func TestBlockRunsOnServiceDay(t *testing.T) {
	data := newZipBuilder().add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a,Transit,https://example.org,UTC").
		add("routes.txt", "route_id,route_type", "red,3", "blue,3").
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,End,40.1,-70.1").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"regular,1,1,1,1,1,1,1,20261201,20261231", "removed,1,1,1,1,1,1,1,20261201,20261231").
		add("calendar_dates.txt", "service_id,date,exception_type", "removed,20261226,2").
		add("trips.txt", "route_id,service_id,trip_id,block_id", "blue,regular,night,BUS", "red,regular,early,BUS", "red,removed,removed,BUS",
			"blue,regular,different,OTHER", "red,regular,exact,BUS", "red,regular,headway,BUS").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"night,24:10:00,24:10:00,A,1", "night,24:30:00,24:30:00,B,2", "early,22:00:00,22:00:00,A,1", "early,22:20:00,22:20:00,B,2",
			"removed,23:00:00,23:00:00,A,1", "removed,23:20:00,23:20:00,B,2", "different,23:00:00,23:00:00,A,1", "different,23:20:00,23:20:00,B,2",
			"exact,00:00:00,00:00:00,A,1", "exact,00:07:00,00:07:00,B,2", "headway,00:00:00,00:00:00,A,1", "headway,00:07:00,00:07:00,B,2").
		add("frequencies.txt", "trip_id,start_time,end_time,headway_secs,exact_times", "exact,24:40:00,25:00:00,600,1", "headway,25:00:00,25:20:00,600,0").build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	runs := feed.BlockRuns("BUS", date)
	var ids, starts, ends []string
	for _, run := range runs {
		ids = append(ids, run.Trip.ID)
		starts = append(starts, run.Start.Format("02 15:04"))
		ends = append(ends, run.End.Format("02 15:04"))
	}
	if !slices.Equal(ids, []string{"early", "night", "exact", "exact"}) ||
		!slices.Equal(starts, []string{"26 22:00", "27 00:10", "27 00:40", "27 00:50"}) ||
		!slices.Equal(ends, []string{"26 22:20", "27 00:30", "27 00:47", "27 00:57"}) {
		t.Fatalf("block order or time mismatch: %v, %v, %v", ids, starts, ends)
	}
	if got := feed.BlockRuns("BUS", date.AddDate(0, 1, 0)); len(got) != 0 {
		t.Fatalf("got runs outside the calendar: %+v", got)
	}
}
