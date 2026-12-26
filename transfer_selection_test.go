package gtfs

import (
	"slices"
	"testing"
)

const transferHeader = "from_stop_id,to_stop_id,from_route_id,to_route_id,from_trip_id,to_trip_id,transfer_type,min_transfer_time"

func TestMostSpecificTransfers(t *testing.T) {
	rows := []string{
		"ST,ST,,,,,3,",
		"S1,S2,R1,,,,0,",
		"S1,S2,R1,R2,,,2,180",
		"S1,S2,R1,,T1,,2,90",
		"S1,S2,,,T1,T2,1,",
		"S1,S2,,R2,T1,,2,60",
	}
	for _, tt := range []struct {
		name   string
		rows   []string
		winner int
	}{
		{"station applies to child platforms", rows[:1], 0},
		{"single route overrides station rule", rows[:2], 1},
		{"two routes override one route", rows[:3], 2},
		{"a trip overrides two routes even with a redundant route", rows[:4], 3},
		{"a trip and opposite route override one trip", []string{rows[3], rows[5]}, 1},
		{"two trips override a trip and opposite route", rows, 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			feed := parseTransfersFeed(t, append([]string{transferHeader}, tt.rows...)...)
			from := &feed.Stops[slices.IndexFunc(feed.Stops, func(stop Stop) bool { return stop.Id == "S1" })]
			to := &feed.Stops[slices.IndexFunc(feed.Stops, func(stop Stop) bool { return stop.Id == "S2" })]
			fromTrip := &feed.Trips[slices.IndexFunc(feed.Trips, func(trip ScheduledTrip) bool { return trip.ID == "T1" })]
			toTrip := &feed.Trips[slices.IndexFunc(feed.Trips, func(trip ScheduledTrip) bool { return trip.ID == "T2" })]
			got := feed.MostSpecificTransfers(fromTrip, toTrip, from, to)
			if len(got) != 1 || got[0] != &feed.Transfers[tt.winner] {
				t.Fatalf("most specific transfers = %v, want row %q", summarizeTransferMatches(got), tt.rows[tt.winner])
			}
		})
	}
}

func TestMostSpecificTransfers_LinkedAndAmbiguous(t *testing.T) {
	feed := parseTransfersFeed(t, transferHeader,
		"S1,S2,,,,,0,",
		"S1,S2,R1,,T1,,2,60",
		"S1,S2,,,,T2,3,",
		",,,,T1,T2,4,",
	)
	from, to := feed.Transfers[0].From, feed.Transfers[0].To
	link := &feed.Transfers[3]
	if got := feed.MostSpecificTransfers(link.FromTrip, link.ToTrip, nil, nil); len(got) != 1 || got[0] != link {
		t.Fatalf("linked transfer = %v, want transfer 4", summarizeTransferMatches(got))
	}
	if got := feed.MostSpecificTransfers(link.ToTrip, link.FromTrip, to, from); len(got) != 0 {
		t.Fatalf("reverse transfer = %v, want no matches", summarizeTransferMatches(got))
	}
	fromTrip, toTrip := link.FromTrip, link.ToTrip
	feed.Transfers = feed.Transfers[:3]
	got := feed.MostSpecificTransfers(fromTrip, toTrip, from, to)
	if !slices.Equal(got, []*Transfer{&feed.Transfers[1], &feed.Transfers[2]}) {
		t.Fatalf("equally specific transfers = %v, want the two trip-level rows", summarizeTransferMatches(got))
	}
}

func summarizeTransferMatches(matches []*Transfer) []string {
	rows := make([]Transfer, 0, len(matches))
	for _, match := range matches {
		rows = append(rows, *match)
	}
	return summarizeTransfers(rows)
}
