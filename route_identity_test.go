package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestDuplicateRouteUsesFirstValidAgency(t *testing.T) {
	file := newZipBuilderWithDefaults().
		add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone",
			"city,City Bus,https://example.org,UTC", "rail,Rail,https://example.org,UTC").
		add("routes.txt", "route_id,agency_id,route_type,route_long_name,network_id",
			"route_id,missing,3,Invalid route,invalid", "route_id,city,3,City Bus,city",
			"route_id,rail,2,Commuter Rail,rail").
		build()
	feed, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Routes) != 1 || len(feed.Trips) != 1 {
		t.Fatalf("got %d routes and %d trips, want one of each", len(feed.Routes), len(feed.Trips))
	}
	route := feed.Trips[0].Route
	if route != &feed.Routes[0] || route.Agency.Id != "city" || route.Network == nil || route.Network.Id != "city" {
		t.Fatalf("want the trip on the City Bus route and city network, got %+v", route)
	}
	if len(feed.Warnings) != 2 {
		t.Fatalf("got %d warnings, want 2: %+v", len(feed.Warnings), feed.Warnings)
	}

	skipped, ok := feed.Warnings[0].Kind.(warnings.RecordSkipped)
	if !ok ||
		skipped.Entity != "route" ||
		skipped.ID != "route_id" ||
		feed.Warnings[0].RowNumber != 1 {
		t.Errorf("first warning = %+v, want skipped route at row 1", feed.Warnings[0])
	}

	duplicate, ok := feed.Warnings[1].Kind.(warnings.DuplicateRouteID)
	if !ok ||
		duplicate.RouteID != "route_id" ||
		feed.Warnings[1].RowNumber != 3 {
		t.Errorf("second warning = %+v, want duplicate route at row 3", feed.Warnings[1])
	}
}
