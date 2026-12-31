package warnings

import (
	"fmt"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/csv"
)

type StaticWarning struct {
	// Kind of warning
	Kind StaticWarningKind
	// File in the warning comes from
	File constants.StaticFile
	// Row number of the problematic row
	//
	// This is not necessarily the line number in the file.
	// For example, if the CSV file contains empty lines these won't be
	// counted towards the row number.
	RowNumber int
	// Content of the problematic row
	RowContent []string
	// Content of the header of the csv file.
	// If the warning is for the header this will be identical to LineContent.
	HeaderContent []string
}

func NewStaticWarning(csvFile *csv.File, kind StaticWarningKind) StaticWarning {
	return StaticWarning{
		Kind:          kind,
		File:          csvFile.Name(),
		RowNumber:     csvFile.RowNumber(),
		RowContent:    copyRow(csvFile.RowContent()),
		HeaderContent: csvFile.HeaderContent(),
	}
}

// NewHeaderWarning builds a warning pointing to the CSV header.
func NewHeaderWarning(csvFile *csv.File, kind StaticWarningKind) StaticWarning {
	header := csvFile.HeaderContent()
	return StaticWarning{
		Kind:          kind,
		File:          csvFile.Name(),
		RowContent:    copyRow(header),
		HeaderContent: header,
	}
}

// copyRow detaches a row from the csv.File, which reuses its row storage
// when it reads the next row.
func copyRow(row []string) []string {
	if row == nil {
		return nil
	}
	copied := make([]string, len(row))
	copy(copied, row)
	return copied
}

// NewFileWarning builds a warning for a file that is not CSV, such as
// locations.geojson, where there is no row to point at.
func NewFileWarning(file constants.StaticFile, kind StaticWarningKind) StaticWarning {
	return StaticWarning{
		Kind: kind,
		File: file,
	}
}

// StaticWarningKind represents the kind of warning raised during GTFS static parsing.
//
// StaticWarningKind satisfies the error interface.
type StaticWarningKind interface {
	// Text of the warning message.
	Error() string // TODO: Message()

	// TODO: Fatal() ? And convert all parsing errors into warnings
}

// DuplicateRouteID reports a route ignored because a previous valid row has its ID.
type DuplicateRouteID struct {
	RouteID string
}

func (w DuplicateRouteID) Error() string {
	return fmt.Sprintf("duplicate route_id %q; keeping first route", w.RouteID)
}

// StopParentCycle reports a parent station link removed because it forms a cycle.
type StopParentCycle struct {
	StopID   string
	ParentID string
}

func (w StopParentCycle) Error() string {
	return fmt.Sprintf("stop %q has a cyclic parent_station link to %q; link ignored", w.StopID, w.ParentID)
}

// StopParentInvalid reports a parent_station link removed because the
// stop and parent location types cannot form that relationship.
type StopParentInvalid struct {
	StopID   string
	ParentID string
}

func (w StopParentInvalid) Error() string {
	return fmt.Sprintf("stop %q cannot use %q as its parent_station because of their location types; link ignored", w.StopID, w.ParentID)
}

type MissingColumns struct {
	Columns []string
}

func (w MissingColumns) Error() string {
	return fmt.Sprintf("csv file is missing columns %s", w.Columns)
}

// DuplicateColumns reports ambiguous headings that the parser reads using the first occurrence.
type DuplicateColumns struct {
	Columns []string
}

func (w DuplicateColumns) Error() string {
	return fmt.Sprintf("csv file has duplicate columns %v; using the first occurrence", w.Columns)
}

type AgencyMissingValues struct {
	AgencyID string
	Columns  []string
}

func (w AgencyMissingValues) Error() string {
	return fmt.Sprintf("agency %q is missing values %s", w.AgencyID, w.Columns)
}

// CalendarDuplicateServiceID reports an ignored calendar.txt row that
// repeats the service_id of an earlier valid row.
type CalendarDuplicateServiceID struct {
	ServiceID string
}

func (w CalendarDuplicateServiceID) Error() string {
	return fmt.Sprintf("duplicate service_id %q in calendar.txt; keeping first service", w.ServiceID)
}

// CalendarInvalidRange reports a weekly service row ending before it starts.
type CalendarInvalidRange struct{ ServiceID, StartDate, EndDate string }

func (w CalendarInvalidRange) Error() string {
	return fmt.Sprintf("calendar service %q ends on %s before its start on %s", w.ServiceID, w.EndDate, w.StartDate)
}

// CalendarInvalidWeekday reports a weekday flag outside the allowed values 0 and 1.
type CalendarInvalidWeekday struct {
	ServiceID string
	Column    string
	Value     string
}

func (w CalendarInvalidWeekday) Error() string {
	return fmt.Sprintf("calendar service %q has invalid %s flag %q; row ignored", w.ServiceID, w.Column, w.Value)
}

// CalendarInvalidDate reports a row ignored because one of its service
// dates is not a valid YYYYMMDD date in the feed timezone.
type CalendarInvalidDate struct {
	ServiceID string
	Column    string
	Value     string
}

func (w CalendarInvalidDate) Error() string {
	return fmt.Sprintf("calendar service %q has invalid %s %q; row ignored", w.ServiceID, w.Column, w.Value)
}

// CalendarDateInvalidExceptionType reports a row ignored because its
// exception_type is neither 1 (add service) nor 2 (remove service).
type CalendarDateInvalidExceptionType struct{ ServiceID, Date, Value string }

func (w CalendarDateInvalidExceptionType) Error() string {
	return fmt.Sprintf("calendar service %q on %s has invalid exception_type %q; row ignored", w.ServiceID, w.Date, w.Value)
}

// CalendarDateDuplicate is raised when a calendar_dates.txt row has the
// same (service_id, date) pair as an earlier row.
//
// All rows are kept in the parsed service data. The warning reports the
// duplicate without choosing precedence between their exception types.
type CalendarDateDuplicate struct {
	ServiceID              string
	Date                   string
	FirstExceptionType     string
	DuplicateExceptionType string
	FirstRowNumber         int
}

func (w CalendarDateDuplicate) Error() string {
	return fmt.Sprintf(
		"calendar_dates.txt has duplicate (service_id, date) pair (%q, %q): first row %d has exception_type %q; duplicate row has exception_type %q",
		w.ServiceID,
		w.Date,
		w.FirstRowNumber,
		w.FirstExceptionType,
		w.DuplicateExceptionType,
	)
}

// ShortRows is raised once for a file with rows that have fewer fields than the
// header. Their missing last fields are read as empty.
type ShortRows struct {
	Count          int
	FirstRowNumber int
}

func (w ShortRows) Error() string {
	return fmt.Sprintf("%d row(s) have fewer fields than the header, first at row %d; the missing fields are read as empty", w.Count, w.FirstRowNumber)
}

// FileUnreadable is raised when an optional file that only adds to the feed,
// such as feed_info.txt, cannot be read as CSV, for example because a row has
// the wrong number of fields. Rows after the error are ignored, and the rest
// of the feed is parsed as usual.
type FileUnreadable struct {
	Reason string
}

func (w FileUnreadable) Error() string {
	return fmt.Sprintf("file could not be fully read: %s", w.Reason)
}

// LicenseInvalid reports an unusable or duplicate licensing declaration.
type LicenseInvalid struct {
	TableName string
	Reason    string
}

func (w LicenseInvalid) Error() string {
	return fmt.Sprintf("license for table %q ignored: %s", w.TableName, w.Reason)
}

// FeedInfoExtraRow is raised for each feed_info.txt row after the first.
// GTFS allows one row. The extra rows are ignored.
type FeedInfoExtraRow struct{}

func (w FeedInfoExtraRow) Error() string {
	return "feed_info.txt has more than one row; only the first is read"
}

// FeedInfoMissingValues is raised when the feed_info.txt row leaves required
// values empty. The row is still read.
type FeedInfoMissingValues struct {
	Columns []string
}

func (w FeedInfoMissingValues) Error() string {
	return fmt.Sprintf("feed info is missing values %s", w.Columns)
}

// FeedInfoInvalidDate is raised when feed_start_date or feed_end_date is not
// a YYYYMMDD date. The date is read as unset.
type FeedInfoInvalidDate struct {
	Column string
	Value  string
}

func (w FeedInfoInvalidDate) Error() string {
	return fmt.Sprintf("feed info %s %q is not a YYYYMMDD date", w.Column, w.Value)
}

// FeedInfoInvertedDates reports a coverage end date before the start date.
type FeedInfoInvertedDates struct {
}

func (w FeedInfoInvertedDates) Error() string {
	return "feed_end_date is before feed_start_date; both bounds read as unset"
}

// StopTimeInvalidReference is raised when a stop_times.txt row does not
// reference exactly one of stop_id, location_id and location_group_id, or
// references an id (including a booking rule id) that does not resolve.
type StopTimeInvalidReference struct {
	Reason string
}

func (w StopTimeInvalidReference) Error() string {
	return fmt.Sprintf("stop time has an invalid reference: %s", w.Reason)
}

// StopTimeInvalidWindow is raised when a stop_times.txt row's
// start/end_pickup_drop_off_window pair violates the GTFS presence rules.
type StopTimeInvalidWindow struct {
	Reason string
}

func (w StopTimeInvalidWindow) Error() string {
	return fmt.Sprintf("stop time has an invalid pickup/drop-off window: %s", w.Reason)
}

// StopTimeInvalidTime is raised when a stop_times.txt row has a non-empty
// arrival_time or departure_time that cannot be parsed as a GTFS time.
// The cell is read as unset.
type StopTimeInvalidTime struct {
	Column string
	Value  string
}

func (w StopTimeInvalidTime) Error() string {
	return fmt.Sprintf("stop time has invalid %s %q; read as unset", w.Column, w.Value)
}

// LocationGroupDuplicateStop reports a repeated stop in the same location group.
type LocationGroupDuplicateStop struct {
	GroupID string
	StopID  string
}

func (w LocationGroupDuplicateStop) Error() string {
	return fmt.Sprintf("location group %q already includes stop %q; duplicate row ignored", w.GroupID, w.StopID)
}

// LocationGroupUnknownGroup reports a membership row naming an unknown group.
type LocationGroupUnknownGroup struct{ GroupID, StopID string }

func (w LocationGroupUnknownGroup) Error() string {
	return fmt.Sprintf("stop %q references unknown location group %q", w.StopID, w.GroupID)
}

// LocationGroupUnknownStop is raised when location_group_stops.txt names a
// stop that stops.txt does not define.
type LocationGroupUnknownStop struct {
	GroupID string
	StopID  string
}

func (w LocationGroupUnknownStop) Error() string {
	return fmt.Sprintf("location group %q references unknown stop %q", w.GroupID, w.StopID)
}

// LocationInvalidGeometry is raised when a locations.geojson Feature cannot be
// used: no id, no geometry, an unsupported geometry type or malformed
// coordinates.
type LocationInvalidGeometry struct {
	LocationID string
	Reason     string
}

func (w LocationInvalidGeometry) Error() string {
	return fmt.Sprintf("location %q has invalid geometry: %s", w.LocationID, w.Reason)
}

// LocationDuplicateID reports a Feature whose location ID was already used.
type LocationDuplicateID struct {
	LocationID string
}

func (w LocationDuplicateID) Error() string {
	return fmt.Sprintf("location %q has a duplicate id; feature ignored", w.LocationID)
}

// LocationsFileInvalid is raised when locations.geojson as a whole cannot be
// used (malformed JSON, or not a FeatureCollection). The file is ignored.
type LocationsFileInvalid struct {
	Reason string
}

func (w LocationsFileInvalid) Error() string {
	return fmt.Sprintf("locations.geojson is invalid and was ignored: %s", w.Reason)
}

// BookingRuleInvalid is raised when a booking_rules.txt row is skipped, or when
// a same-day rule is kept without its unusable prior notice durations.
type BookingRuleInvalid struct {
	BookingRuleID string
	Reason        string
}

func (w BookingRuleInvalid) Error() string {
	return fmt.Sprintf("booking rule %q is invalid: %s", w.BookingRuleID, w.Reason)
}

// TransferMissingTrip is raised when a transfers.txt row links trips
// (transfer_type 4 or 5) but leaves from_trip_id or to_trip_id empty. GTFS
// requires both for linked trips. The row is skipped.
type TransferMissingTrip struct {
	Column string
}

func (w TransferMissingTrip) Error() string {
	return fmt.Sprintf("linked-trip transfer is missing %s", w.Column)
}

// DuplicateStopID reports a later definition of a stop already read.
type DuplicateStopID struct{ StopID string }

func (w DuplicateStopID) Error() string {
	return fmt.Sprintf("duplicate stop_id %q; keeping first stop", w.StopID)
}

// StopInvalidLocationType is raised when a stops.txt row has a location_type
// that GTFS does not define. Only empty and 0 through 4 are valid. The stop is
// kept and read as a stop (location_type 0).
type StopInvalidLocationType struct {
	StopID string
	Value  string
}

func (w StopInvalidLocationType) Error() string {
	return fmt.Sprintf("stop %q has invalid location_type %q; read as a stop", w.StopID, w.Value)
}

// StopInvalidCoordinate reports an out-of-range or non-finite stop coordinate.
type StopInvalidCoordinate struct {
	StopID string
	Column string
	Value  string
}

func (w StopInvalidCoordinate) Error() string {
	return fmt.Sprintf("stop %q has invalid %s %q; read as unset", w.StopID, w.Column, w.Value)
}

// StopUnknownLevel is raised when a stops.txt row names a level_id that
// levels.txt does not define. The stop is kept without a level.
type StopUnknownLevel struct {
	StopID  string
	LevelID string
}

func (w StopUnknownLevel) Error() string {
	return fmt.Sprintf("stop %q references unknown level %q", w.StopID, w.LevelID)
}

// LevelInvalid is raised when a levels.txt row is skipped.
type LevelInvalid struct {
	LevelID string
	Reason  string
}

func (w LevelInvalid) Error() string {
	return fmt.Sprintf("level %q is invalid: %s", w.LevelID, w.Reason)
}

// StopAccessInvalid is raised when a stops.txt row sets a stop_access that
// is not a valid value, or sets one where GTFS forbids it. The stop is kept
// with no stop_access.
type StopAccessInvalid struct {
	StopID string
	Value  string
	Reason string
}

func (w StopAccessInvalid) Error() string {
	return fmt.Sprintf("stop %q stop_access %q is ignored: %s", w.StopID, w.Value, w.Reason)
}

// PathwayInvalid is raised when a pathways.txt row is skipped.
type PathwayInvalid struct {
	PathwayID string
	Reason    string
}

func (w PathwayInvalid) Error() string {
	return fmt.Sprintf("pathway %q is invalid: %s", w.PathwayID, w.Reason)
}

// PathwayPlatformWithBoardingAreas reports a graph edge that touches a
// platform with boarding areas instead of one of the boarding areas.
// The edge stays available for consumers of existing station graphs.
type PathwayPlatformWithBoardingAreas struct {
	PathwayID string
	StopID    string
}

func (w PathwayPlatformWithBoardingAreas) Error() string {
	return fmt.Sprintf("pathway %q connects to platform %q with boarding areas; link to a boarding area instead", w.PathwayID, w.StopID)
}

// PathwayInvalidValue is raised when an optional pathways.txt value does not
// parse or is out of the range GTFS gives for it. The pathway is kept and
// the value is read as unset.
type PathwayInvalidValue struct {
	PathwayID string
	Column    string
	Value     string
}

func (w PathwayInvalidValue) Error() string {
	return fmt.Sprintf("pathway %q has invalid %s %q; read as unset", w.PathwayID, w.Column, w.Value)
}

// TranslationInvalid is raised when a translations.txt row is skipped.
type TranslationInvalid struct {
	Reason string
}

func (w TranslationInvalid) Error() string {
	return fmt.Sprintf("translation is invalid: %s", w.Reason)
}

// TranslationsWithoutFeedInfo is raised when a feed has translations.txt but
// no usable feed_info.txt, which GTFS requires alongside it. The translations
// are still read.
type TranslationsWithoutFeedInfo struct{}

func (w TranslationsWithoutFeedInfo) Error() string {
	return "translations.txt is present but feed_info.txt is missing or unusable"
}

// AttributionInvalid is raised when an attributions.txt row is skipped.
type AttributionInvalid struct {
	AttributionID string
	Reason        string
}

func (w AttributionInvalid) Error() string {
	return fmt.Sprintf("attribution %q is invalid: %s", w.AttributionID, w.Reason)
}

// AttributionWithoutRole is raised when an attributions.txt row sets none
// of is_producer, is_operator and is_authority to 1, which GTFS recommends.
// The attribution is kept.
type AttributionWithoutRole struct {
	AttributionID string
}

func (w AttributionWithoutRole) Error() string {
	return fmt.Sprintf("attribution %q has no role; set is_producer, is_operator or is_authority", w.AttributionID)
}

// NetworksDefinedTwice is raised when routes.txt sets network_id and the
// feed also has networks.txt or route_networks.txt, which GTFS forbids. The
// network files are used and routes.txt network_id is ignored.
type NetworksDefinedTwice struct{}

func (w NetworksDefinedTwice) Error() string {
	return "routes.txt network_id is ignored because networks.txt or route_networks.txt is present"
}

// NetworkInvalid is raised when a networks.txt row is skipped.
type NetworkInvalid struct {
	NetworkID string
	Reason    string
}

func (w NetworkInvalid) Error() string {
	return fmt.Sprintf("network %q is invalid: %s", w.NetworkID, w.Reason)
}

// RouteNetworkInvalid is raised when a route_networks.txt row is skipped.
type RouteNetworkInvalid struct {
	RouteID   string
	NetworkID string
	Reason    string
}

func (w RouteNetworkInvalid) Error() string {
	return fmt.Sprintf("route %q in network %q is skipped: %s", w.RouteID, w.NetworkID, w.Reason)
}

// AreaInvalid is raised when an areas.txt row is skipped.
type AreaInvalid struct {
	AreaID string
	Reason string
}

func (w AreaInvalid) Error() string {
	return fmt.Sprintf("area %q is invalid: %s", w.AreaID, w.Reason)
}

// StopAreaInvalid is raised when a stop_areas.txt row is skipped.
type StopAreaInvalid struct {
	AreaID string
	StopID string
	Reason string
}

func (w StopAreaInvalid) Error() string {
	return fmt.Sprintf("stop %q in area %q is skipped: %s", w.StopID, w.AreaID, w.Reason)
}

// FareAttributeInvalid is raised when a fare_attributes.txt row is skipped.
type FareAttributeInvalid struct {
	FareID string
	Reason string
}

func (w FareAttributeInvalid) Error() string {
	return fmt.Sprintf("fare %q is invalid: %s", w.FareID, w.Reason)
}

// FareAttributeInvalidValue is raised when an optional fare_attributes.txt
// value is invalid. The fare is kept and the value is read as unset.
type FareAttributeInvalidValue struct {
	FareID string
	Column string
	Value  string
}

func (w FareAttributeInvalidValue) Error() string {
	return fmt.Sprintf("fare %q has invalid %s %q; read as unset", w.FareID, w.Column, w.Value)
}

// FareAttributeAgencyAmbiguous is raised when a fare_attributes.txt row gives
// no agency_id in a feed with several agencies, where GTFS requires one. The
// fare is kept with no agency.
type FareAttributeAgencyAmbiguous struct {
	FareID string
}

func (w FareAttributeAgencyAmbiguous) Error() string {
	return fmt.Sprintf("fare %q has no agency_id but the feed has several agencies", w.FareID)
}

// FareRuleInvalid is raised when a fare_rules.txt row is skipped.
type FareRuleInvalid struct {
	FareID string
	Reason string
}

func (w FareRuleInvalid) Error() string {
	return fmt.Sprintf("fare rule for fare %q is invalid: %s", w.FareID, w.Reason)
}

// RiderCategoryInvalid is raised when a rider_categories.txt row is skipped.
type RiderCategoryInvalid struct {
	RiderCategoryID string
	Reason          string
}

func (w RiderCategoryInvalid) Error() string {
	return fmt.Sprintf("rider category %q is invalid: %s", w.RiderCategoryID, w.Reason)
}

// FareMediaInvalid is raised when a fare_media.txt row is skipped.
type FareMediaInvalid struct {
	FareMediaID string
	Reason      string
}

func (w FareMediaInvalid) Error() string {
	return fmt.Sprintf("fare media %q is invalid: %s", w.FareMediaID, w.Reason)
}

// FareProductInvalid is raised when a fare_products.txt row is skipped.
type FareProductInvalid struct {
	FareProductID string
	Reason        string
}

func (w FareProductInvalid) Error() string {
	return fmt.Sprintf("fare product %q is invalid: %s", w.FareProductID, w.Reason)
}

// FareProductDefaultCategory is raised when several rider categories are
// eligible for a fare product but Defaults of them, not exactly one, are the
// default, which GTFS requires. The product is kept.
type FareProductDefaultCategory struct {
	FareProductID string
	Defaults      int
}

func (w FareProductDefaultCategory) Error() string {
	return fmt.Sprintf("fare product %q has %d default rider categories among its eligible ones; want exactly 1", w.FareProductID, w.Defaults)
}

// TimeframeInvalid is raised when a timeframes.txt row is skipped.
type TimeframeInvalid struct {
	TimeframeGroupID string
	Reason           string
}

func (w TimeframeInvalid) Error() string {
	return fmt.Sprintf("timeframe in group %q is invalid: %s", w.TimeframeGroupID, w.Reason)
}

// TimeframeOverlap is raised when two timeframes.txt rows with the same
// timeframe_group_id and service_id overlap, which GTFS forbids. Both are
// kept.
type TimeframeOverlap struct {
	TimeframeGroupID string
	ServiceID        string
}

func (w TimeframeOverlap) Error() string {
	return fmt.Sprintf("timeframe group %q has overlapping intervals for service %q", w.TimeframeGroupID, w.ServiceID)
}

// FareLegRuleInvalid is raised when a fare_leg_rules.txt row is skipped.
// Since an unset field in a leg rule matches what the other rules leave out,
// a skipped rule can change what the remaining rules match.
type FareLegRuleInvalid struct {
	LegGroupID string
	Reason     string
}

func (w FareLegRuleInvalid) Error() string {
	return fmt.Sprintf("fare leg rule in group %q is invalid: %s", w.LegGroupID, w.Reason)
}

// FareLegJoinRuleInvalid is raised when a fare_leg_join_rules.txt row is
// skipped.
type FareLegJoinRuleInvalid struct {
	Reason string
}

func (w FareLegJoinRuleInvalid) Error() string {
	return fmt.Sprintf("fare leg join rule is invalid: %s", w.Reason)
}

// FareTransferRuleInvalid is raised when a fare_transfer_rules.txt row is
// skipped. Since an empty leg group matches the groups other rules leave
// out, a skipped rule can change what the remaining rules match.
type FareTransferRuleInvalid struct {
	Reason string
}

func (w FareTransferRuleInvalid) Error() string {
	return fmt.Sprintf("fare transfer rule is invalid: %s", w.Reason)
}

// TransferMissingStop is raised when a transfers.txt row that does not link
// trips (transfer_type empty or 0 to 3) leaves from_stop_id or to_stop_id
// empty. GTFS requires both for these types. The row is skipped.
type TransferMissingStop struct {
	Column string
}

func (w TransferMissingStop) Error() string {
	return fmt.Sprintf("transfer is missing %s", w.Column)
}

// TransferInvalidMinimumTime reports a transfer with an unusable minimum duration.
type TransferInvalidMinimumTime struct {
	Value string
}

func (w TransferInvalidMinimumTime) Error() string {
	return fmt.Sprintf("min_transfer_time must be a non-negative integer, got %q", w.Value)
}

// TransferInvalidType is raised when a transfers.txt row has a transfer_type
// that GTFS does not define. Only empty and 0 through 5 are valid. The row is
// skipped, because reading the value as some other type could change what
// the rule means.
type TransferInvalidType struct {
	Value string
}

func (w TransferInvalidType) Error() string {
	return fmt.Sprintf("transfer has invalid transfer_type %q", w.Value)
}

// TransferUnknownReference is raised when a transfers.txt row names a stop,
// route or trip that is not in the parsed feed: either stops.txt, routes.txt
// or trips.txt does not define it, or its row there was skipped. The
// transfer row is skipped too. Reading an unknown route or trip ID as unset
// would make the rule apply more widely than the feed says.
type TransferUnknownReference struct {
	Column string
	ID     string
}

func (w TransferUnknownReference) Error() string {
	return fmt.Sprintf("transfer references unknown %s %q", w.Column, w.ID)
}

// TransferStopNotAllowed is raised when a transfers.txt row names a
// from_stop_id or to_stop_id whose location_type the transfer does not allow.
// GTFS allows a stop or a station (location_type 0 or 1), and only a stop for
// linked trips (transfer_type 4 or 5). Allowed describes what the row needed.
// The row is skipped.
type TransferStopNotAllowed struct {
	Column  string
	StopID  string
	Allowed string
}

func (w TransferStopNotAllowed) Error() string {
	return fmt.Sprintf("transfer %s %q is not %s", w.Column, w.StopID, w.Allowed)
}

// TransferTripNotOnRoute is raised when a transfers.txt row sets a trip and a
// route on the same side (from_ or to_) but the trip runs on a different
// route. GTFS requires the trip to belong to the route. The row is skipped.
type TransferTripNotOnRoute struct {
	TripColumn string
	TripID     string
	RouteID    string
}

func (w TransferTripNotOnRoute) Error() string {
	return fmt.Sprintf("transfer %s %q does not run on route %q", w.TripColumn, w.TripID, w.RouteID)
}

// FrequencyInvalidWindow reports a frequency window with no departures.
type FrequencyInvalidWindow struct {
	TripID    string
	StartTime string
	EndTime   string
}

func (w FrequencyInvalidWindow) Error() string {
	return fmt.Sprintf("frequency for trip %q starts at %q and must end after it, got %q", w.TripID, w.StartTime, w.EndTime)
}

// FrequencyOverlappingWindow reports a frequency window overlapping an earlier one for the trip.
type FrequencyOverlappingWindow struct {
	TripID    string
	StartTime string
	EndTime   string
}

func (w FrequencyOverlappingWindow) Error() string {
	return fmt.Sprintf("frequency %q to %q for trip %q overlaps an earlier window; row ignored", w.StartTime, w.EndTime, w.TripID)
}

// FrequencyInvalidExactTimes is raised when a frequencies.txt row
// contains an unsupported exact_times value. The frequency is kept
// and exact_times is read as FrequencyBased.
type FrequencyInvalidExactTimes struct {
	TripID string
	Value  string
}

func (w FrequencyInvalidExactTimes) Error() string {
	return fmt.Sprintf(
		"frequency for trip %q has invalid exact_times %q; read as frequency-based",
		w.TripID,
		w.Value,
	)
}

// PlaceIDConflict reports a boarding location ID shared across place tables.
type PlaceIDConflict struct {
	ID        string
	OtherFile constants.StaticFile
}

func (w PlaceIDConflict) Error() string {
	return fmt.Sprintf("boarding location %q is also defined in %s", w.ID, w.OtherFile)
}

// RecordSkipped reports a static GTFS record that was ignored while parsing.
// The surrounding StaticWarning retains the source file and row contents.
type RecordSkipped struct {
	Entity string
	ID     string
	Reason string
}

func (w RecordSkipped) Error() string {
	if w.ID == "" {
		return fmt.Sprintf("%s row was skipped: %s", w.Entity, w.Reason)
	}
	return fmt.Sprintf("%s %q was skipped: %s", w.Entity, w.ID, w.Reason)
}

// ReferenceNotFound reports an unresolved optional reference on a record
// that is otherwise retained by the parser.
type ReferenceNotFound struct {
	Entity      string
	ID          string
	Field       string
	ReferenceID string
}

func (w ReferenceNotFound) Error() string {
	return fmt.Sprintf("%s %q references unknown %s %q", w.Entity, w.ID, w.Field, w.ReferenceID)
}

// ShapeDuplicateSequence reports a later shape point with a sequence number
// already used by the same shape. The first point is retained.
type ShapeDuplicateSequence struct {
	ShapeID  string
	Sequence int32
}

func (w ShapeDuplicateSequence) Error() string {
	return fmt.Sprintf("shape %q has duplicate shape_pt_sequence %d; keeping first point", w.ShapeID, w.Sequence)
}
