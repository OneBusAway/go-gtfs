package gtfs

import (
	"testing"
	"time"
)

func TestTripServiceCoverageUsesActualOperatingDates(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a,Transit,https://example.org,America/Los_Angeles").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"regular,1,0,0,0,0,0,0,20261201,20261231", "unused,1,1,1,1,1,1,1,20261101,20270228").
		add("calendar_dates.txt", "service_id,date,exception_type", "regular,20261207,2", "charter,20270102,1", "unused,20270301,1").
		add("trips.txt", "route_id,service_id,trip_id", "route_id,regular,local", "route_id,charter,charter").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{StopTimes: StopTimesNone})
	if err != nil {
		t.Fatal(err)
	}
	first, last, ok := feed.TripServiceCoverage()
	if !ok || first.Format("20060102") != "20261214" || last.Format("20060102") != "20270102" ||
		first.Location().String() != "America/Los_Angeles" || last.Location().String() != "America/Los_Angeles" {
		t.Fatalf("coverage = %s through %s, %t; want Dec 14 through Jan 2 in agency time", first, last, ok)
	}
	if _, _, ok := (&Static{Services: feed.Services}).TripServiceCoverage(); ok {
		t.Fatal("unused services created a coverage interval")
	}
	loc := first.Location()
	feed.Trips = append(feed.Trips, ScheduledTrip{Service: &Service{
		Id: "suspended", StartDate: time.Date(2026, 12, 1, 0, 0, 0, 0, loc), EndDate: time.Date(2027, 2, 28, 0, 0, 0, 0, loc),
	}})
	if start, end, ok := feed.TripServiceCoverage(); !ok || !start.Equal(first) || !end.Equal(last) {
		t.Fatalf("service without operating weekdays changed bounds to %s through %s, %t", start, end, ok)
	}
}
