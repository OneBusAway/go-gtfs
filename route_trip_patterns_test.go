package gtfs

import (
	"slices"
	"strings"
	"testing"
)

func TestRouteTripPatterns(t *testing.T) {
	data := newZipBuilder().add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a,Transit,https://example.org,UTC").
		add("routes.txt", "route_id,route_type", "loop,3", "other,3").
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon", "A,Start,40,-70", "B,Mid,40.1,-70.1", "C,End,40.2,-70.2").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date", "active,1,1,1,1,1,1,1,20261201,20261231").
		add("trips.txt", "route_id,service_id,trip_id,direction_id", "loop,active,out1,0", "loop,active,out2,0", "loop,active,in,1", "loop,active,express,0", "other,active,other,0").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"out1,08:00:00,08:00:00,A,1", "out1,08:03:00,08:03:00,B,5", "out1,08:06:00,08:06:00,A,6", "out1,08:08:00,08:08:00,C,8",
			"out2,09:00:00,09:00:00,A,1", "out2,09:03:00,09:03:00,B,2", "out2,09:06:00,09:06:00,A,3", "out2,09:08:00,09:08:00,C,4",
			"in,08:00:00,08:00:00,A,1", "in,08:03:00,08:03:00,B,2", "in,08:06:00,08:06:00,A,3", "in,08:08:00,08:08:00,C,4",
			"express,08:00:00,08:00:00,A,1", "express,08:08:00,08:08:00,C,2", "other,08:00:00,08:00:00,A,1", "other,08:08:00,08:08:00,C,2").build()
	for _, mode := range []StopTimesMode{0, StopTimesStopsOnly} {
		feed, err := ParseStatic(data, ParseStaticOptions{StopTimes: mode})
		if err != nil {
			t.Fatal(err)
		}
		var route *Route
		for i := range feed.Routes {
			if feed.Routes[i].Id == "loop" {
				route = &feed.Routes[i]
			}
		}
		patterns := feed.RouteTripPatterns(route)
		if len(patterns) != 3 {
			t.Fatalf("mode %d got %d patterns, want 3", mode, len(patterns))
		}
		var groups []string
		for _, pattern := range patterns {
			var ids []string
			for _, trip := range pattern.Trips {
				ids = append(ids, trip.ID)
			}
			slices.Sort(ids)
			groups = append(groups, strings.Join(ids, ","))
		}
		slices.Sort(groups)
		if want := []string{"express", "in", "out1,out2"}; !slices.Equal(groups, want) {
			t.Errorf("mode %d groups = %v, want %v", mode, groups, want)
		}
	}
}

func TestRouteTripPatternsDistinguishesFlexVisitKinds(t *testing.T) {
	route := &Route{Id: "flex"}
	fixed := ScheduledStopTime{Stop: &Stop{Id: "A"}}
	group := ScheduledStopTime{Flex: &FlexStopTime{LocationGroup: &LocationGroup{Id: "same-id"}}}
	zone := ScheduledStopTime{Flex: &FlexStopTime{Location: &Location{Id: "same-id"}}}
	feed := &Static{Trips: []ScheduledTrip{
		{ID: "zone", Route: route, StopTimes: []ScheduledStopTime{fixed, zone}},
		{ID: "group", Route: route, StopTimes: []ScheduledStopTime{fixed, group}},
		{ID: "missing", Route: route},
	}}
	if got := feed.RouteTripPatterns(route); len(got) != 2 {
		t.Fatalf("got %v, want one location and one group pattern", got)
	}
}
