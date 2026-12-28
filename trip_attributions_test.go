package gtfs

import (
	"slices"
	"testing"
)

func TestAttributionsForTripIncludesAllApplicableScopes(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone",
			"a,City Transit,https://example.org,UTC", "b,County Transit,https://example.net,UTC").
		add("routes.txt", "route_id,route_type,agency_id", "R,3,a", "Q,3,a", "U,3,b").
		add("trips.txt", "route_id,service_id,trip_id", "R,service_id,selected", "Q,service_id,other_route", "R,service_id,other_trip", "U,service_id,other_agency").
		add("attributions.txt", "attribution_id,agency_id,route_id,trip_id,organization_name,is_producer",
			"region,,,,Regional publisher,1", "county,b,,,County Transit,1", "city,a,,,City Transit,1",
			"other_line,,Q,,Night route operator,1", "route,,R,,Route authority,1",
			"trip,,,selected,Morning operator,1", "other_trip,,,other_trip,Evening operator,1").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, attribution := range feed.AttributionsForTrip(&feed.Trips[0]) {
		got = append(got, attribution.Id)
	}
	want := []string{"region", "city", "route", "trip"}
	if !slices.Equal(got, want) {
		t.Errorf("attributions = %v, want %v", got, want)
	}
}
