package gtfs

import (
	"fmt"
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/warnings"
	"github.com/google/go-cmp/cmp"
)

// parseTransfersFeed parses a feed with stops S1, S2, station ST and its
// entrance E, routes R1
// and R2, and trips T1 (on R1) and T2 (on R2), plus the given transfers.txt.
func parseTransfersFeed(t *testing.T, transfers ...string) *Static {
	t.Helper()
	feed := newZipBuilder().add(
		"agency.txt",
		"agency_id,agency_name,agency_url,agency_timezone",
		"a,b,c,d",
	).add(
		"routes.txt",
		"route_id,route_type",
		"R1,3",
		"R2,3",
	).add(
		"stops.txt",
		"stop_id,location_type,parent_station",
		"S1,0,ST",
		"S2,0,ST",
		"ST,1,",
		"E,2,ST",
	).add(
		"calendar.txt",
		"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
		"service_id,1,1,1,1,1,1,1,20220504,20220507",
	).add(
		"trips.txt",
		"route_id,service_id,trip_id",
		"R1,service_id,T1",
		"R2,service_id,T2",
	).add(
		"transfers.txt",
		transfers...,
	).build()
	static, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic: %s", err)
	}
	return static
}

// summarizeTransfers renders each transfer as one line of IDs, so a test can
// state the expected result without building linked Stop/Route/Trip values.
func summarizeTransfers(transfers []Transfer) []string {
	var s []string
	for _, tr := range transfers {
		min := "<nil>"
		if tr.MinTransferTime != nil {
			min = fmt.Sprint(*tr.MinTransferTime)
		}
		s = append(s, fmt.Sprintf("from=%s to=%s fromRoute=%s toRoute=%s fromTrip=%s toTrip=%s type=%s min=%s",
			stopID(tr.From), stopID(tr.To), routeID(tr.FromRoute), routeID(tr.ToRoute),
			tripID(tr.FromTrip), tripID(tr.ToTrip), tr.Type, min))
	}
	return s
}

func warningKinds(ws []warnings.StaticWarning) []warnings.StaticWarningKind {
	var kinds []warnings.StaticWarningKind
	for _, w := range ws {
		kinds = append(kinds, w.Kind)
	}
	return kinds
}

func TestParseTransfers(t *testing.T) {
	const header = "from_stop_id,to_stop_id,from_route_id,to_route_id,from_trip_id,to_trip_id,transfer_type,min_transfer_time"
	for _, tc := range []struct {
		desc         string
		transfers    []string
		wantSummary  []string
		wantWarnings []warnings.StaticWarningKind
	}{
		{
			desc:        "in-seat transfer without stop ids",
			transfers:   []string{header, ",,,,T1,T2,4,"},
			wantSummary: []string{"from= to= fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
		},
		{
			desc:        "in-seat transfer with stop ids",
			transfers:   []string{header, "S1,S2,,,T1,T2,4,"},
			wantSummary: []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
		},
		{
			desc:        "in-seat transfer with only to_stop_id",
			transfers:   []string{header, ",S2,,,T1,T2,4,"},
			wantSummary: []string{"from= to=S2 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
		},
		{
			desc:        "in-seat transfer not allowed",
			transfers:   []string{header, "S1,S2,,,T1,T2,5,"},
			wantSummary: []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT_NOT_ALLOWED min=<nil>"},
		},
		{
			desc:        "in-seat transfer not allowed without stop ids",
			transfers:   []string{header, ",,,,T1,T2,5,"},
			wantSummary: []string{"from= to= fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT_NOT_ALLOWED min=<nil>"},
		},
		{
			desc:        "linked trips file without stop id columns",
			transfers:   []string{"from_trip_id,to_trip_id,transfer_type", "T1,T2,4"},
			wantSummary: []string{"from= to= fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
		},
		{
			desc:         "in-seat transfer without from_trip_id",
			transfers:    []string{header, ",,,,,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferMissingTrip{Column: "from_trip_id"}},
		},
		{
			desc:         "in-seat transfer not allowed without to_trip_id",
			transfers:    []string{header, "S1,S2,,,T1,,5,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferMissingTrip{Column: "to_trip_id"}},
		},
		{
			desc:         "in-seat transfer with unknown from_trip_id",
			transfers:    []string{header, ",,,,UNKNOWN,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_trip_id", ID: "UNKNOWN"}},
		},
		{
			desc:         "in-seat transfer with unknown to_trip_id",
			transfers:    []string{header, ",,,,T1,UNKNOWN,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "to_trip_id", ID: "UNKNOWN"}},
		},
		{
			desc:        "timed transfer between routes at one stop",
			transfers:   []string{header, "S1,S1,R1,R2,,,1,"},
			wantSummary: []string{"from=S1 to=S1 fromRoute=R1 toRoute=R2 fromTrip= toTrip= type=TIMED min=<nil>"},
		},
		{
			desc:        "minimum time transfer at one stop",
			transfers:   []string{header, "S1,S1,,,,,2,180"},
			wantSummary: []string{"from=S1 to=S1 fromRoute= toRoute= fromTrip= toTrip= type=REQUIRES_TIME min=180"},
		},
		{
			desc:        "padded min_transfer_time is trimmed",
			transfers:   []string{header, "S1,S1,,,,,2, 5 "},
			wantSummary: []string{"from=S1 to=S1 fromRoute= toRoute= fromTrip= toTrip= type=REQUIRES_TIME min=5"},
		},
		{
			desc:        "minimum time transfer within one station",
			transfers:   []string{header, "ST,ST,,,,,2,300"},
			wantSummary: []string{"from=ST to=ST fromRoute= toRoute= fromTrip= toTrip= type=REQUIRES_TIME min=300"},
		},
		{
			desc:         "forbidden transfer with malformed optional minimum time",
			transfers:    []string{header, "S1,S2,,,,,3,abc"},
			wantSummary:  []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip= toTrip= type=NOT_POSSIBLE min=<nil>"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidMinimumTime{Value: "abc"}},
		},
		{
			desc:         "in-seat transfer with negative optional minimum time",
			transfers:    []string{header, "S1,S2,,,T1,T2,4,-1"},
			wantSummary:  []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidMinimumTime{Value: "-1"}},
		},
		{
			desc:         "in-seat transfer not allowed with malformed optional minimum time",
			transfers:    []string{header, "S1,S2,,,T1,T2,5,abc"},
			wantSummary:  []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT_NOT_ALLOWED min=<nil>"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidMinimumTime{Value: "abc"}},
		},
		{
			desc:        "transfer not possible between trips at one stop",
			transfers:   []string{header, "S1,S1,,,T1,T2,3,"},
			wantSummary: []string{"from=S1 to=S1 fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=NOT_POSSIBLE min=<nil>"},
		},
		{
			desc:        "transfer between routes and trips",
			transfers:   []string{header, "S1,S2,R1,R2,T1,T2,2,120"},
			wantSummary: []string{"from=S1 to=S2 fromRoute=R1 toRoute=R2 fromTrip=T1 toTrip=T2 type=REQUIRES_TIME min=120"},
		},
		{
			desc:         "transfer with unknown from_trip_id",
			transfers:    []string{header, "S1,S2,,,UNKNOWN,,3,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_trip_id", ID: "UNKNOWN"}},
		},
		{
			desc:         "transfer with unknown to_trip_id",
			transfers:    []string{header, "S1,S2,,,T1,UNKNOWN,3,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "to_trip_id", ID: "UNKNOWN"}},
		},
		{
			desc:         "transfer with unknown from_route_id",
			transfers:    []string{header, "S1,S2,UNKNOWN,R2,,,1,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_route_id", ID: "UNKNOWN"}},
		},
		{
			desc:         "transfer with unknown to_route_id",
			transfers:    []string{header, "S1,S2,R1,UNKNOWN,,,1,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "to_route_id", ID: "UNKNOWN"}},
		},
		{
			desc:      "transfer with two unknown ids warns for each",
			transfers: []string{header, "S1,S2,NOPE,R2,,GONE,2,60"},
			wantWarnings: []warnings.StaticWarningKind{
				warnings.TransferUnknownReference{Column: "from_route_id", ID: "NOPE"},
				warnings.TransferUnknownReference{Column: "to_trip_id", ID: "GONE"},
			},
		},
		{
			desc:         "in-seat transfer with unknown from_route_id",
			transfers:    []string{header, ",,UNKNOWN,,T1,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_route_id", ID: "UNKNOWN"}},
		},
		{
			desc:      "unknown id skips only its own row",
			transfers: []string{header, "S1,S2,,,UNKNOWN,,3,", "S1,S2,,,T1,,3,"},
			wantSummary: []string{
				"from=S1 to=S2 fromRoute= toRoute= fromTrip=T1 toTrip= type=NOT_POSSIBLE min=<nil>",
			},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_trip_id", ID: "UNKNOWN"}},
		},
		{
			desc:         "in-seat transfer from a station",
			transfers:    []string{header, "ST,S2,,,T1,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferStopNotAllowed{Column: "from_stop_id", StopID: "ST", Allowed: "a stop (location_type 0)"}},
		},
		{
			desc:         "in-seat transfer not allowed to a station",
			transfers:    []string{header, "S1,ST,,,T1,T2,5,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferStopNotAllowed{Column: "to_stop_id", StopID: "ST", Allowed: "a stop (location_type 0)"}},
		},
		{
			desc:         "transfer whose from_trip_id is not on from_route_id",
			transfers:    []string{header, "S1,S2,R2,,T1,,1,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferTripNotOnRoute{TripColumn: "from_trip_id", TripID: "T1", RouteID: "R2"}},
		},
		{
			desc:         "transfer whose to_trip_id is not on to_route_id",
			transfers:    []string{header, "S1,S2,,R1,,T2,1,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferTripNotOnRoute{TripColumn: "to_trip_id", TripID: "T2", RouteID: "R1"}},
		},
		{
			desc:         "in-seat transfer whose trip is not on its route",
			transfers:    []string{header, ",,R1,R1,T1,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferTripNotOnRoute{TripColumn: "to_trip_id", TripID: "T2", RouteID: "R1"}},
		},
		{
			desc:        "trip on a route in only the from direction",
			transfers:   []string{header, "S1,S2,R1,,T1,T2,2,60"},
			wantSummary: []string{"from=S1 to=S2 fromRoute=R1 toRoute= fromTrip=T1 toTrip=T2 type=REQUIRES_TIME min=60"},
		},
		{
			desc:         "transfer with unknown from_stop_id",
			transfers:    []string{header, "NOPE,S2,,,,,2,180"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "from_stop_id", ID: "NOPE"}},
		},
		{
			desc:         "in-seat transfer with unknown to_stop_id",
			transfers:    []string{header, "S1,NOPE,,,T1,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferUnknownReference{Column: "to_stop_id", ID: "NOPE"}},
		},
		{
			desc:         "transfer from an entrance",
			transfers:    []string{header, "E,S1,,,,,2,60"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferStopNotAllowed{Column: "from_stop_id", StopID: "E", Allowed: "a stop or station (location_type 0 or 1)"}},
		},
		{
			desc:         "timed transfer to an entrance",
			transfers:    []string{header, "S1,E,,,,,1,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferStopNotAllowed{Column: "to_stop_id", StopID: "E", Allowed: "a stop or station (location_type 0 or 1)"}},
		},
		{
			desc:         "in-seat transfer from an entrance",
			transfers:    []string{header, "E,S2,,,T1,T2,4,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferStopNotAllowed{Column: "from_stop_id", StopID: "E", Allowed: "a stop (location_type 0)"}},
		},
		{
			desc:        "transfer between a station and a stop",
			transfers:   []string{header, "ST,S1,,,,,2,60"},
			wantSummary: []string{"from=ST to=S1 fromRoute= toRoute= fromTrip= toTrip= type=REQUIRES_TIME min=60"},
		},
		{
			desc:         "minimum time transfer without from_stop_id is skipped",
			transfers:    []string{header, ",S2,,,,,2,180"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferMissingStop{Column: "from_stop_id"}},
		},
		{
			desc:         "recommended transfer without to_stop_id is skipped",
			transfers:    []string{header, "S1,,,,,,0,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferMissingStop{Column: "to_stop_id"}},
		},
		{
			desc:      "empty transfer_type without stop ids is skipped",
			transfers: []string{header, ",,,,T1,T2,,"},
			wantWarnings: []warnings.StaticWarningKind{
				warnings.TransferMissingStop{Column: "from_stop_id"},
				warnings.TransferMissingStop{Column: "to_stop_id"},
			},
		},
		{
			desc:      "file without stop id columns warns once for stop transfers",
			transfers: []string{"from_trip_id,to_trip_id,transfer_type", "T1,T2,2", "T2,T1,2"},
			wantWarnings: []warnings.StaticWarningKind{
				warnings.MissingColumns{Columns: []string{"from_stop_id", "to_stop_id"}},
			},
		},
		{
			desc:         "file without from_stop_id column warns once for stop transfers",
			transfers:    []string{"to_stop_id,transfer_type", "S1,2", "S2,1"},
			wantWarnings: []warnings.StaticWarningKind{warnings.MissingColumns{Columns: []string{"from_stop_id"}}},
		},
		{
			desc:        "file without stop id columns keeps linked trips",
			transfers:   []string{"from_trip_id,to_trip_id,transfer_type", "T1,T2,4", "T1,T2,2", "T2,T1,5"},
			wantSummary: []string{"from= to= fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>", "from= to= fromRoute= toRoute= fromTrip=T2 toTrip=T1 type=IN_SEAT_NOT_ALLOWED min=<nil>"},
			wantWarnings: []warnings.StaticWarningKind{
				warnings.MissingColumns{Columns: []string{"from_stop_id", "to_stop_id"}},
			},
		},
		{
			desc:        "empty transfer_type is a recommended transfer",
			transfers:   []string{header, "S1,S2,,,,,,"},
			wantSummary: []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip= toTrip= type=RECOMMENDED min=<nil>"},
		},
		{
			desc:        "transfer_type 0 is a recommended transfer",
			transfers:   []string{header, "S1,S2,,,,,0,"},
			wantSummary: []string{"from=S1 to=S2 fromRoute= toRoute= fromTrip= toTrip= type=RECOMMENDED min=<nil>"},
		},
		{
			desc:        "padded transfer_type is trimmed",
			transfers:   []string{header, ",,,,T1,T2, 4,"},
			wantSummary: []string{"from= to= fromRoute= toRoute= fromTrip=T1 toTrip=T2 type=IN_SEAT min=<nil>"},
		},
		{
			desc:         "out-of-range transfer_type is skipped",
			transfers:    []string{header, "S1,S2,,,,,6,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidType{Value: "6"}},
		},
		{
			desc:         "non-numeric transfer_type is skipped",
			transfers:    []string{header, "S1,S2,,,,,abc,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidType{Value: "abc"}},
		},
		{
			desc:         "invalid transfer_type is reported before missing trip ids",
			transfers:    []string{header, ",,,,,,9,"},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidType{Value: "9"}},
		},
		{
			desc:      "invalid transfer_type skips only its own row",
			transfers: []string{header, "S1,S2,,,,,-1,", "S1,S2,,,,,1,"},
			wantSummary: []string{
				"from=S1 to=S2 fromRoute= toRoute= fromTrip= toTrip= type=TIMED min=<nil>",
			},
			wantWarnings: []warnings.StaticWarningKind{warnings.TransferInvalidType{Value: "-1"}},
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			static := parseTransfersFeed(t, tc.transfers...)
			if diff := cmp.Diff(summarizeTransfers(static.Transfers), tc.wantSummary); diff != "" {
				t.Errorf("Transfers mismatch (-got +want):\n%s", diff)
			}
			if diff := cmp.Diff(warningKinds(static.Warnings), tc.wantWarnings); diff != "" {
				t.Errorf("Warnings mismatch (-got +want):\n%s", diff)
			}
		})
	}
}

func TestParseTransfers_WarningPointsAtRow(t *testing.T) {
	const header = "from_stop_id,to_stop_id,from_trip_id,to_trip_id,transfer_type"
	static := parseTransfersFeed(t, header, "S1,S2,T1,T2,4", ",,,T2,5")
	want := []warnings.StaticWarning{{
		Kind:          warnings.TransferMissingTrip{Column: "from_trip_id"},
		File:          constants.TransfersFile,
		RowNumber:     2,
		RowContent:    []string{"", "", "", "T2", "5"},
		HeaderContent: []string{"from_stop_id", "to_stop_id", "from_trip_id", "to_trip_id", "transfer_type"},
	}}
	if diff := cmp.Diff(static.Warnings, want); diff != "" {
		t.Errorf("Warnings mismatch (-got +want):\n%s", diff)
	}
}

func TestParseTransferType(t *testing.T) {
	for _, tc := range []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"", "RECOMMENDED", true},
		{"0", "RECOMMENDED", true},
		{"1", "TIMED", true},
		{"2", "REQUIRES_TIME", true},
		{"3", "NOT_POSSIBLE", true},
		{"4", "IN_SEAT", true},
		{"5", "IN_SEAT_NOT_ALLOWED", true},
		{" 4", "IN_SEAT", true},
		{"2 ", "REQUIRES_TIME", true},
		{" ", "RECOMMENDED", true},
		{"6", "RECOMMENDED", false},
		{"-1", "RECOMMENDED", false},
		{"1.0", "RECOMMENDED", false},
		{"abc", "RECOMMENDED", false},
	} {
		got, ok := parseTransferType(tc.in)
		if got.String() != tc.want || ok != tc.wantOK {
			t.Errorf("parseTransferType(%q) = %s, %t, want %s, %t", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}
