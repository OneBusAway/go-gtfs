package gtfs

import (
	"slices"
	"testing"
)

func TestMatchingFaresV1ForRide(t *testing.T) {
	feed := parseFaresV1Feed(t, []string{
		"agency_id,agency_name,agency_url,agency_timezone", "a,Main,https://example.org,America/New_York", "b,Other,https://example.org,America/New_York",
	}, []string{
		"fare_id,price,currency_type,payment_method,transfers,agency_id", "standard,3.00,USD,0,0,a", "through,2.00,USD,0,0,a",
		"scoped,1.00,USD,0,0,a", "all-b,2.50,USD,0,0,b",
	}, []string{
		"fare_id,route_id,origin_id,destination_id,contains_id",
		"through,route_id,X,Y,bridge", "through,route_id,X,Y,tunnel",
		"scoped,route_id,X,Y,", "scoped,route_id,Y,X,",
	})
	if len(feed.FareAttributes) != 4 || len(feed.FareRules) != 4 {
		t.Fatalf("fare fixture did not load: got %d fares and %d rules", len(feed.FareAttributes), len(feed.FareRules))
	}
	trip := &ScheduledTrip{Route: &feed.Routes[0]}
	for _, zone := range []string{"X", "tunnel", "X", "bridge", "Y", "X"} {
		trip.StopTimes = append(trip.StopTimes, ScheduledStopTime{Stop: &Stop{ZoneId: zone}})
	}
	for _, tt := range []struct {
		name          string
		board, alight int
		want          []string
	}{
		{"all required zones occur on the ride", 0, 4, []string{"standard", "through", "scoped"}},
		{"a required zone was visited before boarding", 2, 4, []string{"standard", "scoped"}},
		{"second origin-destination combination", 4, 5, []string{"standard", "scoped"}},
		{"unmatched destination", 0, 3, []string{"standard"}},
		{"reversed indexes", 3, 2, nil},
		{"out of bounds", 3, 8, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, fare := range feed.MatchingFaresV1ForRide(trip, tt.board, tt.alight) {
				got = append(got, fare.Id)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("fare IDs = %v, want %v", got, tt.want)
			}
		})
	}
}
