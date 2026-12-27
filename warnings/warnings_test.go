package warnings

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/google/go-cmp/cmp"
)

// Verify that StaticWarningKind satisfies the error interface.
var _ error = StaticWarningKind(nil)

func TestFlexWarningKindsHaveMessages(t *testing.T) {
	for _, tc := range []struct {
		kind StaticWarningKind
		want string
	}{
		{StopTimeInvalidReference{Reason: "r"}, "stop time has an invalid reference: r"},
		{StopTimeInvalidWindow{Reason: "r"}, "stop time has an invalid pickup/drop-off window: r"},
		{StopTimeInvalidTime{Column: "arrival_time", Value: "10:75:00"}, `stop time has invalid arrival_time "10:75:00"; read as unset`},
		{LocationGroupUnknownGroup{GroupID: "g", StopID: "s"}, `stop "s" references unknown location group "g"`},
		{LocationGroupUnknownStop{GroupID: "g", StopID: "s"}, `location group "g" references unknown stop "s"`},
		{LocationInvalidGeometry{LocationID: "l", Reason: "r"}, `location "l" has invalid geometry: r`},
		{BookingRuleInvalid{BookingRuleID: "b", Reason: "r"}, `booking rule "b" is invalid: r`},
		{LocationsFileInvalid{Reason: "r"}, "locations.geojson is invalid and was ignored: r"},
		{TransferMissingTrip{Column: "from_trip_id"}, "linked-trip transfer is missing from_trip_id"},
		{TransferUnknownReference{Column: "to_trip_id", ID: "t"}, `transfer references unknown to_trip_id "t"`},
		{TransferUnknownReference{Column: "from_route_id", ID: "r"}, `transfer references unknown from_route_id "r"`},
		{TransferTripNotOnRoute{TripColumn: "from_trip_id", TripID: "t", RouteID: "r"}, `transfer from_trip_id "t" does not run on route "r"`},
		{TransferStopNotAllowed{Column: "from_stop_id", StopID: "s", Allowed: "a stop (location_type 0)"}, `transfer from_stop_id "s" is not a stop (location_type 0)`},
		{TransferInvalidType{Value: "6"}, `transfer has invalid transfer_type "6"`},
		{TransferInvalidMinimumTime{Value: "abc"}, `min_transfer_time must be a non-negative integer, got "abc"`},
		{TransferMissingStop{Column: "from_stop_id"}, "transfer is missing from_stop_id"},
		{DuplicateRouteID{RouteID: "r"}, `duplicate route_id "r"; keeping first route`},
		{DuplicateStopID{StopID: "s"}, `duplicate stop_id "s"; keeping first stop`},
		{StopInvalidLocationType{StopID: "s", Value: "5"}, `stop "s" has invalid location_type "5"; read as a stop`},
		{FileUnreadable{Reason: "r"}, "file could not be fully read: r"},
		{StopUnknownLevel{StopID: "s", LevelID: "l"}, `stop "s" references unknown level "l"`},
		{LevelInvalid{LevelID: "l", Reason: "r"}, `level "l" is invalid: r`},
		{StopAccessInvalid{StopID: "s", Value: "2", Reason: "r"}, `stop "s" stop_access "2" is ignored: r`},
		{PathwayPlatformWithBoardingAreas{PathwayID: "p", StopID: "s"}, `pathway "p" connects to platform "s" with boarding areas; link to a boarding area instead`},
		{PathwayInvalid{PathwayID: "p", Reason: "r"}, `pathway "p" is invalid: r`},
		{TranslationInvalid{Reason: "r"}, "translation is invalid: r"},
		{AttributionInvalid{AttributionID: "a", Reason: "r"}, `attribution "a" is invalid: r`},
		{NetworksDefinedTwice{}, "routes.txt network_id is ignored because networks.txt or route_networks.txt is present"},
		{AreaInvalid{AreaID: "a", Reason: "r"}, `area "a" is invalid: r`},
		{FareAttributeInvalid{FareID: "f", Reason: "r"}, `fare "f" is invalid: r`},
		{FareAttributeInvalidValue{FareID: "f", Column: "c", Value: "v"}, `fare "f" has invalid c "v"; read as unset`},
		{FareAttributeAgencyAmbiguous{FareID: "f"}, `fare "f" has no agency_id but the feed has several agencies`},
		{FareRuleInvalid{FareID: "f", Reason: "r"}, `fare rule for fare "f" is invalid: r`},
		{RiderCategoryInvalid{RiderCategoryID: "c", Reason: "r"}, `rider category "c" is invalid: r`},
		{FareMediaInvalid{FareMediaID: "m", Reason: "r"}, `fare media "m" is invalid: r`},
		{FareProductInvalid{FareProductID: "p", Reason: "r"}, `fare product "p" is invalid: r`},
		{TimeframeInvalid{TimeframeGroupID: "g", Reason: "r"}, `timeframe in group "g" is invalid: r`},
		{TimeframeOverlap{TimeframeGroupID: "g", ServiceID: "s"}, `timeframe group "g" has overlapping intervals for service "s"`},
		{FareLegRuleInvalid{LegGroupID: "g", Reason: "r"}, `fare leg rule in group "g" is invalid: r`},
		{FareLegJoinRuleInvalid{Reason: "r"}, "fare leg join rule is invalid: r"},
		{FareTransferRuleInvalid{Reason: "r"}, "fare transfer rule is invalid: r"},
		{FareProductDefaultCategory{FareProductID: "p", Defaults: 2}, `fare product "p" has 2 default rider categories among its eligible ones; want exactly 1`},
		{StopAreaInvalid{AreaID: "a", StopID: "s", Reason: "r"}, `stop "s" in area "a" is skipped: r`},
		{NetworkInvalid{NetworkID: "n", Reason: "r"}, `network "n" is invalid: r`},
		{RouteNetworkInvalid{RouteID: "r", NetworkID: "n", Reason: "x"}, `route "r" in network "n" is skipped: x`},
		{AttributionWithoutRole{AttributionID: "a"}, `attribution "a" has no role; set is_producer, is_operator or is_authority`},
		{TranslationsWithoutFeedInfo{}, "translations.txt is present but feed_info.txt is missing or unusable"},
		{PathwayInvalidValue{PathwayID: "p", Column: "length", Value: "-1"}, `pathway "p" has invalid length "-1"; read as unset`},
		{FeedInfoExtraRow{}, "feed_info.txt has more than one row; only the first is read"},
		{FeedInfoMissingValues{Columns: []string{"feed_lang"}}, "feed info is missing values [feed_lang]"},
		{FeedInfoInvalidDate{Column: "feed_end_date", Value: "x"}, `feed info feed_end_date "x" is not a YYYYMMDD date`},
		{CalendarDateInvalidExceptionType{ServiceID: "s", Date: "20261228", Value: "3"}, `calendar service "s" on 20261228 has invalid exception_type "3"; row ignored`},
		{CalendarDateDuplicate{ServiceID: "S1", Date: "20261223", FirstExceptionType: "1", DuplicateExceptionType: "2", FirstRowNumber: 1}, `calendar_dates.txt has duplicate (service_id, date) pair ("S1", "20261223"): first row 1 has exception_type "1"; duplicate row has exception_type "2"`},
		{FrequencyInvalidExactTimes{TripID: "t", Value: "2"}, `frequency for trip "t" has invalid exact_times "2"; read as frequency-based`},
		{StopParentInvalid{StopID: "s", ParentID: "p"}, `stop "s" cannot use "p" as its parent_station because of their location types; link ignored`},
		{StopParentCycle{StopID: "s", ParentID: "p"}, `stop "s" has a cyclic parent_station link to "p"; link ignored`},
		{StopInvalidCoordinate{StopID: "s", Column: "stop_lat", Value: "91"}, `stop "s" has invalid stop_lat "91"; read as unset`},
		{FeedInfoInvertedDates{}, "feed_end_date is before feed_start_date; both bounds read as unset"},
		{LocationDuplicateID{LocationID: "l"}, `location "l" has a duplicate id; feature ignored`},
		{LocationGroupDuplicateStop{GroupID: "g", StopID: "s"}, `location group "g" already includes stop "s"; duplicate row ignored`},
		{FrequencyOverlappingWindow{TripID: "t", StartTime: "08:00:00", EndTime: "09:00:00"}, `frequency "08:00:00" to "09:00:00" for trip "t" overlaps an earlier window; row ignored`},
		{CalendarDuplicateServiceID{ServiceID: "s"}, `duplicate service_id "s" in calendar.txt; keeping first service`},
		{CalendarInvalidRange{ServiceID: "s", StartDate: "20261231", EndDate: "20260101"}, `calendar service "s" ends on 20260101 before its start on 20261231`},
		{CalendarInvalidWeekday{ServiceID: "s", Column: "monday", Value: "2"}, `calendar service "s" has invalid monday flag "2"; row ignored`},
		{PlaceIDConflict{ID: "s", OtherFile: constants.StopsFile}, `boarding location "s" is also defined in stops.txt`},
		{LicenseInvalid{TableName: "stops", Reason: "r"}, `license for table "stops" ignored: r`},
	} {
		if got := tc.kind.Error(); got != tc.want {
			t.Errorf("%T.Error() = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

func TestNewFileWarning(t *testing.T) {
	kind := LocationInvalidGeometry{LocationID: "l", Reason: "r"}
	got := NewFileWarning(constants.LocationsGeoJSONFile, kind)
	want := StaticWarning{Kind: kind, File: constants.LocationsGeoJSONFile}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("NewFileWarning() mismatch (-got +want):\n%s", diff)
	}
}
