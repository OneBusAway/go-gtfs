// Package gtfs contains parsers for GTFS static and realtime feeds.
package gtfs

import (
	"archive/zip"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"iter"
	"log"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/csv"
	"github.com/OneBusAway/go-gtfs/warnings"
)

// Static contains the parsed content for a single GTFS static message.
type Static struct {
	Agencies  []Agency
	Routes    []Route
	Networks  []Network
	Stops     []Stop
	Levels    []Level
	Areas     []Area
	Pathways  []Pathway
	Transfers []Transfer
	Services  []Service
	Trips     []ScheduledTrip
	Shapes    []Shape

	// Locations is nil when locations.geojson is absent.
	Locations []Location
	// LocationGroups is nil when location_groups.txt is absent.
	LocationGroups []LocationGroup
	// BookingRules is nil when booking_rules.txt is absent.
	BookingRules []BookingRule
	// Translations is nil when translations.txt is absent. Use NewTranslator
	// to look them up.
	Translations []Translation
	// FareAttributes and FareRules are GTFS-Fares V1. Both are nil if either
	// file cannot be read as CSV, since a fare with no rules applies to
	// every trip.
	FareAttributes []FareAttribute
	FareRules      []FareRule
	// RiderCategories, FareMedia and FareProducts are GTFS-Fares V2, which
	// GTFS recommends using instead of V1 when a feed has both.
	RiderCategories []RiderCategory
	FareMedia       []FareMedia
	FareProducts    []FareProduct
	// Timeframes and FareLegRules are dropped entirely if their file cannot
	// be read as CSV: an unset field in a leg rule matches what the other
	// rules leave out, so a partial set would change what the rest match.
	Timeframes   []Timeframe
	FareLegRules []FareLegRule
	// FareLegJoinRules and FareTransferRules are likewise dropped if their
	// file cannot be read. FareTransferRules is also dropped when the leg
	// rules are, since its leg groups refer to them.
	FareLegJoinRules  []FareLegJoinRule
	FareTransferRules []FareTransferRule
	// Attributions with no Agency, Route or Trip apply to the whole feed.
	Attributions []Attribution

	// FeedInfo is nil when the feed has no feed_info.txt, or when that file
	// lacks a required column or has no data row that can be read.
	FeedInfo *FeedInfo

	// Licenses contains the usable declarations in licenses.txt.
	Licenses []License
	// UnusableLicenseTables lists names with a declaration in licenses.txt
	// but no usable license. These tables cannot inherit the feed-wide license.
	// An empty name represents an unusable feed-wide declaration.
	UnusableLicenseTables []string

	// Warnings raised during GTFS static parsing.
	Warnings []warnings.StaticWarning
}

// Agency corresponds to a single row in the agency.txt file.
type Agency struct {
	Id       string
	Name     string
	Url      string
	Timezone string
	Language string
	Phone    string
	FareUrl  string
	Email    string

	// CemvSupport says whether riders can use a contactless EMV card or
	// mobile device as fare media on this agency's trips (the cemv_support
	// column of agency.txt).
	CemvSupport CemvSupport
}

// Route corresponds to a single row in the routes.txt file.
type Route struct {
	Id                string
	Agency            *Agency
	Color             string
	TextColor         string
	ShortName         string
	LongName          string
	Description       string
	Type              RouteType
	Url               string
	SortOrder         *int32
	ContinuousPickup  PickupDropOffPolicy
	ContinuousDropOff PickupDropOffPolicy
	// Network is nil when the route is in no network.
	Network *Network

	// CemvSupport is the route's own cemv_support value from routes.txt.
	// Use EffectiveCemvSupport to also take the agency's value into account.
	CemvSupport CemvSupport
}

// EffectiveCemvSupport returns the route's cemv_support if it is specified.
// Otherwise it returns the agency's value, because GTFS says the route's
// value takes precedence when both are given.
func (r *Route) EffectiveCemvSupport() CemvSupport {
	if r.CemvSupport != CemvSupport_NotSpecified {
		return r.CemvSupport
	}
	if r.Agency != nil {
		return r.Agency.CemvSupport
	}
	return CemvSupport_NotSpecified
}

type Stop struct {
	Id                 string
	Code               string
	Name               string
	TtsName            string
	Description        string
	ZoneId             string
	Longitude          *float64
	Latitude           *float64
	Url                string
	Type               StopType
	Parent             *Stop
	Timezone           string
	WheelchairBoarding WheelchairBoarding
	PlatformCode       string
	// Direction is the stop's direction from the optional stops.txt direction
	// column, as written (for example "North" or a bearing in degrees). It is
	// a OneBusAway extension, not part of the GTFS reference, and is empty
	// when the column is absent.
	Direction string
	// Level is nil when stops.txt gives no level_id or names an unknown one.
	Level  *Level
	Access StopAccess
	// Areas are the areas stop_areas.txt lists the stop in. A platform not
	// listed in any is also in its station's areas; see Area.Contains.
	Areas []*Area
}

// Root returns the root stop.
func (stop *Stop) Root() *Stop {
	for {
		if stop.Parent == nil {
			return stop
		}
		stop = stop.Parent
	}
}

// EffectiveWheelchairBoarding returns the stop's explicit value, or its
// parent station's value when the stop does not specify one.
func (stop Stop) EffectiveWheelchairBoarding() WheelchairBoarding {
	if stop.WheelchairBoarding == WheelchairBoarding_NotSpecified &&
		stop.Parent != nil && stop.Parent.Type == StopType_Station {
		return stop.Parent.WheelchairBoarding
	}
	return stop.WheelchairBoarding
}

// EffectiveTimezone returns the root station's timezone for a child stop.
// When the relevant stop has no timezone, use the supplied agency timezone.
func (stop *Stop) EffectiveTimezone(agencyTimezone string) string {
	if timezone := stop.Root().Timezone; timezone != "" {
		return timezone
	}
	return agencyTimezone
}

type Transfer struct {
	// From and To are nil when a linked-trip transfer (TransferType_InSeat
	// or TransferType_InSeatNotAllowed) omits from_stop_id or to_stop_id.
	From            *Stop
	To              *Stop
	Type            TransferType
	MinTransferTime *int32

	FromRoute *Route
	ToRoute   *Route

	FromTrip *ScheduledTrip
	ToTrip   *ScheduledTrip
}

// Service is a set of dates on which trips run. StartDate and EndDate are the
// service's start_date and end_date from calendar.txt. For a service defined
// only in calendar_dates.txt, they span its earliest and latest dates there.
type Service struct {
	Id           string
	Monday       bool
	Tuesday      bool
	Wednesday    bool
	Thursday     bool
	Friday       bool
	Saturday     bool
	Sunday       bool
	StartDate    time.Time
	EndDate      time.Time
	AddedDates   []time.Time
	RemovedDates []time.Time
}

// ServiceTime converts a GTFS scheduled offset, including times beyond 24:00,
// to an instant on the given service date. Supply the date in the agency
// timezone. The service clock starts twelve elapsed hours before local noon.
func ServiceTime(date time.Time, offset time.Duration) time.Time {
	if date.IsZero() {
		return date.Add(offset)
	}
	year, month, day := date.Date()
	return time.Date(year, month, day, 12, 0, 0, 0, date.Location()).Add(-12 * time.Hour).Add(offset)
}

// utcDate keeps the local calendar date and uses UTC midnight as a comparison
// key. Converting the instant to UTC first could change the day.
func utcDate(date time.Time) time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// ActiveOn reports whether service runs on the calendar date represented
// by date. The clock time and timezone offset do not affect the comparison.
func (service Service) ActiveOn(date time.Time) bool {
	day := utcDate(date)
	for _, removed := range service.RemovedDates {
		if utcDate(removed).Equal(day) {
			return false
		}
	}
	for _, added := range service.AddedDates {
		if utcDate(added).Equal(day) {
			return true
		}
	}
	if service.StartDate.IsZero() || service.EndDate.IsZero() ||
		day.Before(utcDate(service.StartDate)) || day.After(utcDate(service.EndDate)) {
		return false
	}
	week := [...]bool{service.Sunday, service.Monday, service.Tuesday, service.Wednesday, service.Thursday, service.Friday, service.Saturday}
	return week[date.Weekday()]
}

type ScheduledTrip struct {
	Route                *Route
	Service              *Service
	ID                   string
	Headsign             string
	ShortName            string
	DirectionId          DirectionID
	BlockID              string
	WheelchairAccessible WheelchairBoarding
	BikesAllowed         BikesAllowed
	CarsAllowed          CarsAllowed
	StopTimes            []ScheduledStopTime
	Shape                *Shape
	Frequencies          []Frequency

	// Stops lists the stops the trip visits, in stop_sequence order. It is
	// populated only when ParseStaticOptions.StopTimes is StopTimesStopsOnly,
	// which leaves StopTimes empty; otherwise use StopTimes[i].Stop.
	Stops []*Stop

	// SafeDurationFactor and SafeDurationOffset (GTFS-Flex) scale the
	// scheduled travel time into a rider-facing upper bound. Nil when absent.
	SafeDurationFactor *float64
	SafeDurationOffset *float64
}

// TimesAtDeparture returns arrival and departure offsets at stopIndex for a
// run that leaves the template's first stop at firstDeparture. It reports
// false for windowed visits, invalid indices, or an offset outside
// the range of non-negative durations. Times use the parsed template values;
// a zero offset represents service midnight.
func (trip ScheduledTrip) TimesAtDeparture(stopIndex int, firstDeparture time.Duration) (arrival, departure time.Duration, ok bool) {
	if stopIndex < 0 || stopIndex >= len(trip.StopTimes) || firstDeparture < 0 {
		return 0, 0, false
	}
	first, stop := trip.StopTimes[0], trip.StopTimes[stopIndex]
	if first.TimesMissing || stop.TimesMissing {
		return 0, 0, false
	}
	if (stopIndex > 0 && stop.ArrivalTime < first.DepartureTime) || first.DepartureTime < 0 || stop.ArrivalTime < 0 || stop.DepartureTime < stop.ArrivalTime ||
		(first.Flex != nil && first.Flex.StartPickupDropOffWindow != nil) || (stop.Flex != nil && stop.Flex.StartPickupDropOffWindow != nil) {
		return 0, 0, false
	}
	shift := firstDeparture - first.DepartureTime
	if shift < 0 && stop.ArrivalTime < -shift || shift > 0 && stop.DepartureTime > time.Duration(math.MaxInt64)-shift {
		return 0, 0, false
	}
	return stop.ArrivalTime + shift, stop.DepartureTime + shift, true
}

// SafeTravelDuration applies this trip's GTFS-Flex duration parameters to
// the estimated driving time. It reports false when either parameter is
// absent or the result cannot be represented as a non-negative duration.
func (trip ScheduledTrip) SafeTravelDuration(driving time.Duration) (time.Duration, bool) {
	if driving < 0 || trip.SafeDurationFactor == nil || trip.SafeDurationOffset == nil {
		return 0, false
	}
	factor, offset := *trip.SafeDurationFactor, *trip.SafeDurationOffset
	if factor < 0 || offset < 0 {
		return 0, false
	}
	nanos := float64(driving)*factor + offset*float64(time.Second)
	if math.IsNaN(nanos) || nanos >= float64(math.MaxInt64) {
		return 0, false
	}
	return time.Duration(nanos), true
}

type ScheduledStopTime struct {
	Trip                  *ScheduledTrip
	Stop                  *Stop // nil on GTFS-Flex rows that reference a Location or LocationGroup
	ArrivalTime           time.Duration
	DepartureTime         time.Duration
	StopSequence          int
	Headsign              string
	PickupType            PickupDropOffPolicy
	DropOffType           PickupDropOffPolicy
	ContinuousPickup      PickupDropOffPolicy
	ContinuousDropOff     PickupDropOffPolicy
	ShapeDistanceTraveled *float64
	ExactTimes            bool
	// TimesMissing marks a fixed visit whose schedule is still unknown
	// after interpolation. Its zero offsets do not represent midnight.
	TimesMissing bool
	// Flex holds the row's GTFS-Flex columns, or is nil when it sets none.
	// Most feeds have no Flex rows, so keeping these fields out of line saves
	// memory on every stop time.
	Flex *FlexStopTime
}

// FlexStopTime holds the GTFS-Flex columns of a stop_times.txt row. Exactly
// one of ScheduledStopTime.Stop, Location and LocationGroup is set.
type FlexStopTime struct {
	Location                 *Location
	LocationGroup            *LocationGroup
	StartPickupDropOffWindow *time.Duration
	EndPickupDropOffWindow   *time.Duration
	PickupBookingRule        *BookingRule
	DropOffBookingRule       *BookingRule
	// Draft-era placement tolerated for real feeds; the adopted spec puts
	// these on trips.txt (see ScheduledTrip).
	SafeDurationFactor *float64
	SafeDurationOffset *float64
}

// IsWindowed reports whether the record carries a pickup/drop-off window
// instead of arrival/departure times.
func (st ScheduledStopTime) IsWindowed() bool {
	return st.StartPickupDropOffWindow() != nil && st.EndPickupDropOffWindow() != nil
}

// IsFlex reports whether the record is an on-demand (GTFS-Flex) record.
func (st ScheduledStopTime) IsFlex() bool {
	return st.IsWindowed() || st.Location() != nil || st.LocationGroup() != nil
}

// The accessors below return a GTFS-Flex field, or nil when the record has
// no Flex columns.

// Location returns the GTFS-Flex zone the record serves, or nil.
func (st ScheduledStopTime) Location() *Location {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.Location
}

// LocationGroup returns the location group the record serves, or nil.
func (st ScheduledStopTime) LocationGroup() *LocationGroup {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.LocationGroup
}

// StartPickupDropOffWindow returns the start of the record's pickup/drop-off
// window, or nil.
func (st ScheduledStopTime) StartPickupDropOffWindow() *time.Duration {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.StartPickupDropOffWindow
}

// EndPickupDropOffWindow returns the end of the record's pickup/drop-off
// window, or nil.
func (st ScheduledStopTime) EndPickupDropOffWindow() *time.Duration {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.EndPickupDropOffWindow
}

// PickupBookingRule returns the booking rule for boarding, or nil.
func (st ScheduledStopTime) PickupBookingRule() *BookingRule {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.PickupBookingRule
}

// DropOffBookingRule returns the booking rule for alighting, or nil.
func (st ScheduledStopTime) DropOffBookingRule() *BookingRule {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.DropOffBookingRule
}

// SafeDurationFactor returns the draft-era stop_times.txt
// safe_duration_factor, or nil.
func (st ScheduledStopTime) SafeDurationFactor() *float64 {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.SafeDurationFactor
}

// SafeDurationOffset returns the draft-era stop_times.txt
// safe_duration_offset, or nil.
func (st ScheduledStopTime) SafeDurationOffset() *float64 {
	if st.Flex == nil {
		return nil
	}
	return st.Flex.SafeDurationOffset
}

type ShapePoint struct {
	Latitude  float64
	Longitude float64
	Distance  *float64
}

type Shape struct {
	ID     string
	Points []ShapePoint
}

type Frequency struct {
	StartTime  time.Duration
	EndTime    time.Duration
	Headway    time.Duration
	ExactTimes ExactTimes
}

// ExactDepartures yields scheduled departure offsets from StartTime through
// the last one before EndTime. Headway-based or invalid windows yield none.
func (f Frequency) ExactDepartures() iter.Seq[time.Duration] {
	return func(yield func(time.Duration) bool) {
		if f.ExactTimes != ScheduleBased || f.Headway <= 0 || f.StartTime < 0 || f.StartTime >= f.EndTime {
			return
		}
		for departure := f.StartTime; ; departure += f.Headway {
			if !yield(departure) || f.Headway >= f.EndTime-departure {
				return
			}
		}
	}
}

// BookingRule corresponds to a single row in the booking_rules.txt file.
//
// Fields that GTFS marks conditionally required are pointers and stay nil when
// the feed omits them; real feeds do omit them, and consumers decide how to
// treat the gap. An invalid prior notice duration on a same-day rule is also
// cleared to nil, with a BookingRuleInvalid warning.
type BookingRule struct {
	Id                     string
	Type                   BookingType
	PriorNoticeDurationMin *int32 // minutes
	PriorNoticeDurationMax *int32 // minutes
	PriorNoticeLastDay     *int32
	PriorNoticeLastTime    *time.Duration
	PriorNoticeStartDay    *int32
	PriorNoticeStartTime   *time.Duration
	PriorNoticeServiceId   string
	Message                string
	PickupMessage          string
	DropOffMessage         string
	PhoneNumber            string
	InfoUrl                string
	BookingUrl             string
}

// LocationGroup corresponds to a single row in the location_groups.txt file
// with its location_group_stops.txt members resolved.
type LocationGroup struct {
	Id    string
	Name  string
	Stops []*Stop // resolved members; unknown stop ids are skipped with a warning
}

type ParseStaticOptions struct {
	// DefaultAgencyID replaces the name-derived ID for a single agency that
	// omits agency_id. An explicit agency_id always takes precedence.
	DefaultAgencyID string

	// If true, wheelchair boarding information is inherited from parent station
	// when unspecified for a child stop/platform, entrance, or exit.
	InheritWheelchairBoarding bool

	// If true, shapes.txt is not parsed: Static.Shapes and every
	// ScheduledTrip.Shape are nil.
	SkipShapes bool

	// StopTimes controls how much of stop_times.txt is kept. Stop times
	// dominate the memory of a parsed feed, so callers that do not need
	// arrival and departure times can save most of it. StopTimesNone also
	// prevents checking continuous behavior declared only in stop_times.txt
	// when determining whether shapes.txt is required.
	StopTimes StopTimesMode

	// PreserveRawRouteColors keeps route_color and route_text_color values
	// exactly as they appear in routes.txt. Empty cells and missing columns
	// remain empty, and whitespace is preserved.
	//
	// When false, the parser trims whitespace and applies GTFS defaults:
	// FFFFFF for route_color and 000000 for route_text_color.
	PreserveRawRouteColors bool
}

// StopTimesMode controls how ParseStatic loads stop_times.txt.
type StopTimesMode int

const (
	// StopTimesFull populates ScheduledTrip.StopTimes. This is the default.
	StopTimesFull StopTimesMode = iota

	// StopTimesStopsOnly populates ScheduledTrip.Stops, the trip's stops in
	// stop_sequence order, and leaves ScheduledTrip.StopTimes nil. It keeps
	// one pointer per stop time instead of a full ScheduledStopTime.
	StopTimesStopsOnly

	// StopTimesNone skips stop_times.txt entirely, which then need not exist.
	StopTimesNone
)

// ParseStatic parses the content as a GTFS static feed.
func ParseStatic(content []byte, opts ParseStaticOptions) (*Static, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, err
	}
	return parseStatic(staticZipFiles(reader), opts, nil)
}

// staticZipFiles indexes the files of a GTFS zip by name.
func staticZipFiles(reader *zip.Reader) map[constants.StaticFile]*zip.File {
	fileNameToFile := map[constants.StaticFile]*zip.File{}
	for _, file := range reader.File {
		fileNameToFile[constants.StaticFile(file.Name)] = file
	}
	return fileNameToFile
}

// parseStatic parses the feed's files. When stream is non-nil, it only counts
// the rows of shapes.txt and stop_times.txt, for stream to read later.
func parseStatic(fileNameToFile map[constants.StaticFile]*zip.File, opts ParseStaticOptions, stream *StaticStream) (*Static, error) {
	result := &Static{}
	locationsPresent, err := parseLocationsFile(fileNameToFile[constants.LocationsGeoJSONFile], result)
	if err != nil {
		return nil, err
	}
	serviceIdToService := map[string]Service{}
	// With SkipShapes the map stays nil, which tells parseScheduledTrips not
	// to look up (and warn about) shape IDs that were never loaded.
	var shapeIdToShape map[string]*Shape
	if !opts.SkipShapes {
		shapeIdToShape = map[string]*Shape{}
	}
	tripIdToScheduledTrip := map[string]*ScheduledTrip{}
	// Each is built right after its file is read and shared by the parsers
	// that resolve stop or route IDs. stopIdToStop stays nil when stops.txt
	// is absent.
	var stopIdToStop map[string]*Stop
	var routeIdToRoute map[string]*Route
	// GTFS forbids routes.txt network_id when either network file exists.
	networkFilesPresent := !isAbsentOrEmpty(fileNameToFile[constants.NetworksFile]) || !isAbsentOrEmpty(fileNameToFile[constants.RouteNetworksFile])
	// Timeframe groups that lost a row, which leg rules naming them cannot
	// be kept without.
	var lostTimeframes map[string]bool
	// Set when timeframes.txt or fare_leg_rules.txt cannot be read or lacks
	// a required column, so the leg rules, and the transfer rules that refer
	// to them, are dropped.
	legRulesLost := false
	// Set when a Fares V1 file cannot be read or lacks a required column, so
	// that both are dropped.
	faresV1Unreadable := false
	// Set when a stop_times row declares effective continuous pickup or drop-off.
	hasContinuousBehavior := false
	// Set when pathways.txt declares an elevator pathway, even if another
	// field on that pathway causes the row to be skipped.
	hasElevatorPathway := false
	dropFaresV1 := func() {
		faresV1Unreadable = true
		result.FareAttributes, result.FareRules = nil, nil
	}
	timezone := time.UTC
	for _, table := range []struct {
		File        constants.StaticFile
		Action      func(file *csv.File) []warnings.StaticWarning
		PostProcess func()
		Optional    bool
		Skip        bool
		// Discard, when set, makes an unreadable file a warning rather than
		// an error. It runs when reading stops at a malformed row, and must
		// undo whatever Action stored that the missing rows make unreliable.
		// Use it for files that only add to the feed, whose problems should
		// not stop the rest from parsing.
		Discard func()
	}{
		{
			File: constants.AgencyFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Agencies, w = parseAgencies(file, opts.DefaultAgencyID)
				if len(result.Agencies) > 0 {
					var err error
					timezone, err = time.LoadLocation(result.Agencies[0].Timezone)
					if err != nil {
						timezone = time.UTC
					}
				}
				return
			},
		},
		{
			File: constants.LicensesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Licenses, result.UnusableLicenseTables, w = parseLicenses(file)
				return
			},
			Optional: true,
			// A partial set of table overrides could make the default
			// declaration appear to apply to a differently licensed table.
			Discard: func() {
				result.Licenses = nil
				result.UnusableLicenseTables = nil
			},
		},
		{
			File: constants.FeedInfoFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.FeedInfo, w = parseFeedInfo(file, timezone)
				return
			},
			Optional: true,
			// Only the first row is used, and any row read before the
			// error parsed cleanly, so there is nothing to undo.
			Discard: func() {},
		},
		{
			File: constants.RoutesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				var networkIDs []string
				result.Routes, networkIDs, w = parseRoutes(file, result.Agencies, opts.PreserveRawRouteColors)
				routeIdToRoute = routesByID(result.Routes)
				if !networkFilesPresent {
					result.Networks = networksFromRoutes(result.Routes, networkIDs)
				} else if slices.ContainsFunc(networkIDs, func(id string) bool { return id != "" }) {
					w = append(w, warnings.NewFileWarning(constants.RoutesFile, warnings.NetworksDefinedTwice{}))
				}
				return
			},
		},
		{
			File: constants.NetworksFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Networks, w = parseNetworks(file)
				return
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.FareAttributesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				var ok bool
				result.FareAttributes, w, ok = parseFareAttributes(file, result.Agencies)
				if !ok {
					dropFaresV1()
				}
				return
			},
			Optional: true,
			Discard:  dropFaresV1,
		},
		{
			File: constants.FareRulesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				// Without usable fares, every rule would only report an
				// unknown fare_id.
				if faresV1Unreadable {
					return
				}
				var ok bool
				result.FareAttributes, result.FareRules, w, ok = parseFareRules(file, result.FareAttributes, routeIdToRoute)
				if !ok {
					// With no rules, every fare would apply everywhere.
					dropFaresV1()
				}
				return
			},
			Optional: true,
			Discard:  dropFaresV1,
		},
		{
			File: constants.RiderCategoriesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.RiderCategories, w = parseRiderCategories(file)
				return
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.FareMediaFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.FareMedia, w = parseFareMedia(file)
				return
			},
			Optional: true,
			Discard:  func() {},
		},
		{
			File: constants.FareProductsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.FareProducts, w = parseFareProducts(file, result.RiderCategories, result.FareMedia)
				return
			},
			Optional: true,
			Discard:  func() {},
		},
		{
			File: constants.RouteNetworksFile,
			Action: func(file *csv.File) []warnings.StaticWarning {
				return parseRouteNetworks(file, result.Networks, routeIdToRoute)
			},
			Optional: true,
			// Each row stands alone, so assignments made before the error
			// are kept.
			Discard: func() {},
		},
		{
			File: constants.LevelsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Levels, w = parseLevels(file)
				return
			},
			Optional: true,
			// Levels read before the error parsed cleanly. Keeping them
			// spares stops on those levels an unknown-level warning.
			Discard: func() {},
		},
		{
			File: constants.StopsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Stops, w = parseStops(file, opts.InheritWheelchairBoarding, levelsByID(result.Levels))
				stopIdToStop = stopsByID(result.Stops)
				return
			},
			// GTFS makes stops.txt optional when locations.geojson defines zones.
			Optional: locationsPresent,
		},
		{
			File: constants.PathwaysFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Pathways, hasElevatorPathway, w = parsePathways(file, stopIdToStop)
				return
			},
			Optional: true,
			// Pathways describe a station's whole access graph, so part of
			// it would mislead routing.
			Discard: func() {
				result.Pathways = nil
				hasElevatorPathway = false
			},
		},
		{
			File: constants.AreasFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Areas, w = parseAreas(file)
				return
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.StopAreasFile,
			Action: func(file *csv.File) []warnings.StaticWarning {
				return parseStopAreas(file, result.Areas, stopIdToStop)
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.LocationGroupsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.LocationGroups, w = parseLocationGroups(file)
				return
			},
			Optional: true,
		},
		{
			File: constants.LocationGroupStopsFile,
			Action: func(file *csv.File) []warnings.StaticWarning {
				return parseLocationGroupStops(file, result.LocationGroups, stopIdToStop)
			},
			Optional: true,
		},
		{
			File: constants.CalendarFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				w = parseCalendar(file, serviceIdToService, timezone)
				return
			},
			Optional: true,
		},
		{
			File: constants.CalendarDatesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				w = parseCalendarDates(file, serviceIdToService, timezone)
				return
			},
			PostProcess: func() {
				for _, service := range serviceIdToService {
					result.Services = append(result.Services, service)
				}
				slices.SortFunc(result.Services, func(a, b Service) int { return cmp.Compare(a.Id, b.Id) })
			},
			Optional: true,
		},
		{
			File: constants.TimeframesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Timeframes, lostTimeframes, w = parseTimeframes(file, servicesByID(result.Services))
				// A missing required column leaves no timeframes at all.
				if len(file.MissingRequiredColumns()) > 0 {
					legRulesLost = true
				}
				return
			},
			Optional: true,
			Discard: func() {
				result.Timeframes = nil
				legRulesLost = true
			},
		},
		{
			File: constants.FareLegRulesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				// Without the timeframes, rules naming them would be
				// skipped and the rest would match more than they should.
				if !legRulesLost {
					result.FareLegRules, w = parseFareLegRules(file, result.Networks, result.Areas, result.Timeframes, lostTimeframes, result.FareProducts)
					// Without its leg groups, transfer rules with an empty
					// group would match every leg.
					if len(file.MissingRequiredColumns()) > 0 {
						legRulesLost = true
					}
				}
				return
			},
			Optional: true,
			Discard: func() {
				result.FareLegRules = nil
				legRulesLost = true
			},
		},
		{
			File: constants.FareLegJoinRulesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.FareLegJoinRules, w = parseFareLegJoinRules(file, result.Networks, stopIdToStop)
				return
			},
			Optional: true,
			Discard:  func() { result.FareLegJoinRules = nil },
		},
		{
			File: constants.FareTransferRulesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				// An empty leg group matches the groups the other rules
				// leave out, so these cannot be read without the leg rules.
				if !legRulesLost {
					result.FareTransferRules, w = parseFareTransferRules(file, result.FareLegRules, result.FareProducts)
				}
				return
			},
			Optional: true,
			Discard:  func() { result.FareTransferRules = nil },
		},
		{
			File: constants.ShapesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				if stream != nil {
					stream.countShapeRows(file)
					for shapeID := range stream.shapeRowCounts {
						shapeIdToShape[shapeID] = &Shape{ID: shapeID}
					}
					return
				}
				result.Shapes = parseShapes(file)
				for idx, shape := range result.Shapes {
					shapeIdToShape[shape.ID] = &result.Shapes[idx]
				}
				return
			},
			Optional: true,
			Skip:     opts.SkipShapes,
		},
		{
			File: constants.BookingRulesFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.BookingRules, w = parseBookingRules(file)
				return
			},
			Optional: true,
		},
		{
			File: constants.TripsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Trips = parseScheduledTrips(file, routeIdToRoute, result.Services, shapeIdToShape)
				for idx, trip := range result.Trips {
					tripIdToScheduledTrip[trip.ID] = &result.Trips[idx]
				}
				return
			},
		},
		{
			File: constants.TransfersFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Transfers, w = parseTransfers(file, stopIdToStop, routeIdToRoute, tripIdToScheduledTrip)
				return
			},
			Optional: true,
		},
		{
			File: constants.AttributionsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Attributions, w = parseAttributions(file, result.Agencies, routeIdToRoute, tripIdToScheduledTrip)
				return
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.FrequenciesFile,
			Action: func(file *csv.File) []warnings.StaticWarning {
				return parseFrequencies(file, tripIdToScheduledTrip)
			},
			Optional: true,
		},
		{
			File: constants.TranslationsFile,
			Action: func(file *csv.File) (w []warnings.StaticWarning) {
				result.Translations, w = parseTranslations(file)
				// GTFS requires feed_info.txt alongside translations.txt,
				// since feed_lang says what language the originals are in.
				// feed_info.txt is read earlier, so a nil FeedInfo also
				// covers a file that is present but has no usable row.
				if result.FeedInfo == nil {
					w = append(w, warnings.NewFileWarning(constants.TranslationsFile, warnings.TranslationsWithoutFeedInfo{}))
				}
				return
			},
			Optional: true,
			// Each row stands alone, so rows read before the error are kept.
			Discard: func() {},
		},
		{
			File: constants.StopTimesFile,
			Action: func(file *csv.File) []warnings.StaticWarning {
				if stream != nil {
					return stream.countStopTimeRows(file, result, stopIdToStop)
				}
				if opts.StopTimes == StopTimesStopsOnly {
					hasContinuousBehavior = parseTripStops(file, result, stopIdToStop)
					return nil
				}
				w, hasContinuous := parseScheduledStopTimes(file, result, stopIdToStop)
				hasContinuousBehavior = hasContinuous
				return w
			},
			Skip: opts.StopTimes == StopTimesNone,
		},
	} {
		if table.Skip {
			continue
		}
		if table.PostProcess == nil {
			table.PostProcess = func() {}
		}
		zipFile := fileNameToFile[table.File]
		if table.Optional && isAbsentOrEmpty(zipFile) {
			table.PostProcess()
			continue
		}
		if zipFile == nil {
			return nil, fmt.Errorf("no %q file in GTFS static feed", table.File)
		}
		file, err := openCsvFile(table.File, zipFile)
		if err != nil {
			if table.Discard != nil {
				// Discard can undo state shared with other tables, such as
				// the Fares V1 pair, so it runs here too.
				table.Discard()
				result.Warnings = append(result.Warnings, warnings.NewFileWarning(table.File, warnings.FileUnreadable{Reason: err.Error()}))
				table.PostProcess()
				continue
			}
			return nil, fmt.Errorf("failed to read %q: %w", table.File, err)
		}
		if table.Discard == nil {
			// An error here would reject the whole feed.
			file.PadShortRows()
		}
		w := table.Action(file)
		if count, first := file.ShortRows(); count > 0 {
			w = append(w, warnings.NewFileWarning(table.File, warnings.ShortRows{Count: count, FirstRowNumber: first}))
		}
		if columns := file.UsedDuplicateColumns(); len(columns) > 0 {
			w = append(w, warnings.NewHeaderWarning(file, warnings.DuplicateColumns{Columns: columns}))
		}
		if err := file.Close(); err != nil {
			if table.Discard == nil {
				return nil, fmt.Errorf("failed to read %q: %w", table.File, err)
			}
			table.Discard()
			w = append(w, warnings.NewFileWarning(table.File, warnings.FileUnreadable{Reason: err.Error()}))
		}
		table.PostProcess()
		result.Warnings = append(result.Warnings, w...)
	}
	result.Warnings = append(result.Warnings, placeIDConflicts(result, stopIdToStop)...)

	// StopTimesNone deliberately avoids reading stop_times.txt. In that mode,
	// route-level continuous behavior is the only information available to
	// decide whether shapes.txt is required.
	if opts.StopTimes == StopTimesNone {
		hasContinuousBehavior = hasRouteContinuousBehavior(result.Trips)
	} else if stream != nil {
		hasContinuousBehavior = stream.hasContinuousBehavior
	}

	// calendar.txt and calendar_dates.txt are conditional alternatives. The
	// parser cannot infer which dates are intentionally absent from a
	// calendar_dates-only feed, but it can report when neither file has any rows.
	if hasNoRows(fileNameToFile, constants.CalendarFile) &&
		hasNoRows(fileNameToFile, constants.CalendarDatesFile) {
		result.Warnings = append(result.Warnings, warnings.NewFileWarning(
			constants.CalendarFile, warnings.ServiceDatesMissing{},
		))
	}

	if hasContinuousBehavior && hasNoRows(fileNameToFile, constants.ShapesFile) {
		result.Warnings = append(result.Warnings, warnings.NewFileWarning(
			constants.ShapesFile, warnings.ShapesRequired{},
		))
	}

	if hasElevatorPathway && hasNoRows(fileNameToFile, constants.LevelsFile) {
		result.Warnings = append(result.Warnings, warnings.NewFileWarning(
			constants.LevelsFile, warnings.LevelsRequired{},
		))
	}

	return result, nil
}

// placeIDConflicts checks the namespace shared by stops, Flex polygons and
// location groups. References already resolved using their table remain usable.
func placeIDConflicts(feed *Static, stops map[string]*Stop) []warnings.StaticWarning {
	if len(feed.Locations) == 0 && len(feed.LocationGroups) == 0 {
		return nil
	}
	var found []warnings.StaticWarning
	zones := make(map[string]bool, len(feed.Locations))
	for _, zone := range feed.Locations {
		zones[zone.Id] = true
		if stops[zone.Id] != nil {
			found = append(found, warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.PlaceIDConflict{ID: zone.Id, OtherFile: constants.StopsFile}))
		}
	}
	for _, group := range feed.LocationGroups {
		var other constants.StaticFile
		switch {
		case stops[group.Id] != nil:
			other = constants.StopsFile
		case zones[group.Id]:
			other = constants.LocationsGeoJSONFile
		default:
			continue
		}
		found = append(found, warnings.NewFileWarning(constants.LocationGroupsFile, warnings.PlaceIDConflict{ID: group.Id, OtherFile: other}))
	}
	return found
}

func openCsvFile(file constants.StaticFile, zipFile *zip.File) (*csv.File, error) {
	content, err := zipFile.Open()
	if err != nil {
		return nil, err
	}
	f, err := csv.New(file, content)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// isAbsentOrEmpty reports whether an optional feed file should be treated as
// not provided. A zero-byte file has no header row and is meaningless.
func isAbsentOrEmpty(zipFile *zip.File) bool {
	return zipFile == nil || zipFile.UncompressedSize64 == 0
}

// hasNoRows reports whether a feed file is absent, empty, or has a header but
// no rows. It reads the file itself, up to the first row, so it also works for
// files the options skip. A file that cannot be read is not reported as having
// no rows: its problem is a different one.
func hasNoRows(files map[constants.StaticFile]*zip.File, name constants.StaticFile) bool {
	zipFile := files[name]
	if isAbsentOrEmpty(zipFile) {
		return true
	}
	file, err := openCsvFile(name, zipFile)
	if err != nil {
		return false
	}
	hasRow := file.NextRow()
	return file.Close() == nil && !hasRow
}

// parseLocationsFile reads locations.geojson, when present and non-empty, into
// result. It runs before the CSV files because its presence decides whether
// stops.txt is required. Only the exact name locations.geojson is read. A file
// that cannot be used at all is reported as a warning and treated as absent.
func parseLocationsFile(zipFile *zip.File, result *Static) (present bool, err error) {
	if isAbsentOrEmpty(zipFile) {
		return false, nil
	}
	content, err := readZipFile(zipFile)
	if err != nil {
		return false, fmt.Errorf("failed to read %q: %w", constants.LocationsGeoJSONFile, err)
	}
	locations, w, err := parseLocations(content)
	if err != nil {
		// Zones are optional service; an unusable file must not also take
		// down the feed's fixed-route data, so it is reported and ignored.
		result.Warnings = append(result.Warnings, warnings.NewFileWarning(constants.LocationsGeoJSONFile,
			warnings.LocationsFileInvalid{Reason: err.Error()}))
		return false, nil
	}
	result.Locations = locations
	result.Warnings = append(result.Warnings, w...)
	return true, nil
}

func readZipFile(zipFile *zip.File) ([]byte, error) {
	reader, err := zipFile.Open()
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(reader)
	return b, firstError(err, reader.Close())
}

func parseAgencies(csv *csv.File, defaultID string) ([]Agency, []warnings.StaticWarning) {
	var w []warnings.StaticWarning
	idColumn := csv.OptionalColumn("agency_id")
	nameColumn := csv.RequiredColumn("agency_name")
	urlColumn := csv.RequiredColumn("agency_url")
	timezoneColumn := csv.RequiredColumn("agency_timezone")
	languageColumn := csv.OptionalColumn("agency_lang")
	phoneColumn := csv.OptionalColumn("agency_phone")
	fareUrlColumn := csv.OptionalColumn("agency_fare_url")
	emailColumn := csv.OptionalColumn("agency_email")
	cemvSupportColumn := csv.OptionalColumn("cemv_support")

	if warnings := checkForMissingColumns(csv); len(warnings) > 0 {
		return nil, warnings
	}

	var agencies []Agency
	var missingID bool
	for csv.NextRow() {
		name := nameColumn.Read()
		id := idColumn.Read()
		agency := Agency{
			Id:       cmp.Or(id, name+"_id"),
			Name:     name,
			Url:      urlColumn.Read(),
			Timezone: timezoneColumn.Read(),
			Language: languageColumn.Read(),
			Phone:    phoneColumn.Read(),
			FareUrl:  fareUrlColumn.Read(),
			Email:    emailColumn.Read(),

			CemvSupport: parseCemvSupport(cemvSupportColumn.Read()),
		}
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			w = append(w, warnings.NewStaticWarning(csv, warnings.AgencyMissingValues{
				AgencyID: agency.Id,
				Columns:  missingKeys,
			}))
			continue
		}
		missingID = id == ""
		agencies = append(agencies, agency)
	}
	if len(agencies) == 1 && missingID && defaultID != "" {
		agencies[0].Id = defaultID
	}
	return agencies, w
}

// parseRoutes reads routes.txt. networkIDs holds each returned route's
// network_id, or is nil when routes.txt has no network_id column.
func parseRoutes(csv *csv.File, agencies []Agency, preserveRawRouteColors bool) (routes []Route, networkIDs []string, w []warnings.StaticWarning) {
	idColumn := csv.RequiredColumn("route_id")
	agencyIDColumn := csv.OptionalColumn("agency_id")
	colorColumn := csv.OptionalColumn("route_color")
	textColorColumn := csv.OptionalColumn("route_text_color")
	shortNameColumn := csv.OptionalColumn("route_short_name")
	longNameColumn := csv.OptionalColumn("route_long_name")
	descriptionColumn := csv.OptionalColumn("route_desc")
	routeTypeColumn := csv.RequiredColumn("route_type")
	urlColumn := csv.OptionalColumn("route_url")
	sortOrderColumn := csv.OptionalColumn("route_sort_order")
	continuousPickupColumn := csv.OptionalColumn("continuous_pickup")
	continuousDropOffColumn := csv.OptionalColumn("continuous_drop_off")
	cemvSupportColumn := csv.OptionalColumn("cemv_support")
	networkIDColumn := csv.OptionalColumn("network_id")
	if err := csv.MissingRequiredColumns(); err != nil {
		fmt.Println(err)
		return nil, nil, nil
	}

	agencyIdToAgency := agenciesByID(agencies)
	seen := make(map[string]struct{})
	for csv.NextRow() {
		routeID := idColumn.Read()
		agencyID := agencyIDColumn.Read()
		var agency *Agency
		if agencyID != "" {
			if agency = agencyIdToAgency[agencyID]; agency == nil {
				log.Printf("skipping route %s: no match for agency ID %s", routeID, agencyID)
				continue
			}
		} else if len(agencies) == 1 {
			// In GTFS static if there is a single agency, a route's agency ID field can be omitted in
			// which case the route's agency is the unique agency in the feed.
			agency = &agencies[0]
		} else {
			log.Printf("skipping route %s: no agency ID provided but no unique agency", routeID)
			continue
		}
		routeColor := colorColumn.Read()
		routeTextColor := textColorColumn.Read()

		if !preserveRawRouteColors {
			routeColor = cmp.Or(strings.TrimSpace(routeColor), "FFFFFF")
			routeTextColor = cmp.Or(strings.TrimSpace(routeTextColor), "000000")
		}

		route := Route{
			Id:                routeID,
			Agency:            agency,
			Color:             routeColor,
			TextColor:         routeTextColor,
			ShortName:         shortNameColumn.Read(),
			LongName:          longNameColumn.Read(),
			Description:       descriptionColumn.Read(),
			Type:              parseRouteType_GTFSStatic(routeTypeColumn.Read()),
			Url:               urlColumn.Read(),
			SortOrder:         parseInt32(sortOrderColumn.Read()),
			ContinuousPickup:  parsePickupDropOffPolicy(continuousPickupColumn.ReadOr("")),
			ContinuousDropOff: parsePickupDropOffPolicy(continuousDropOffColumn.ReadOr("")),
			CemvSupport:       parseCemvSupport(cemvSupportColumn.Read()),
		}
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping route %+v because of missing keys %s", route, missingKeys)
			continue
		}
		if _, exists := seen[routeID]; exists {
			w = append(w, warnings.NewStaticWarning(csv, warnings.DuplicateRouteID{RouteID: routeID}))
			continue
		}
		seen[routeID] = struct{}{}
		routes = append(routes, route)
		if networkIDColumn.Exists() {
			networkIDs = append(networkIDs, networkIDColumn.Read())
		}
	}
	return routes, networkIDs, w
}

func parseStops(csv *csv.File, inheritWheelchairBoarding bool, levelIdToLevel map[string]*Level) ([]Stop, []warnings.StaticWarning) {
	idColumn := csv.RequiredColumn("stop_id")
	codeColumn := csv.OptionalColumn("stop_code")
	nameColumn := csv.OptionalColumn("stop_name")
	ttsNameColumn := csv.OptionalColumn("tts_stop_name")
	descriptionColumn := csv.OptionalColumn("stop_desc")
	zoneIdColumn := csv.OptionalColumn("zone_id")
	longitudeColumn := csv.OptionalColumn("stop_lon")
	latitudeColumn := csv.OptionalColumn("stop_lat")
	urlColumn := csv.OptionalColumn("stop_url")
	typeColumn := csv.OptionalColumn("location_type")
	timezoneColumn := csv.OptionalColumn("stop_timezone")
	wheelchairBoardingColumn := csv.OptionalColumn("wheelchair_boarding")
	platformCodeColumn := csv.OptionalColumn("platform_code")
	parentStationColumn := csv.OptionalColumn("parent_station")
	levelIDColumn := csv.OptionalColumn("level_id")
	accessColumn := csv.OptionalColumn("stop_access")
	directionColumn := csv.OptionalColumn("direction")

	if err := csv.MissingRequiredColumns(); err != nil {
		fmt.Println(err)
		return nil, nil
	}

	var stops []Stop
	var w []warnings.StaticWarning
	stopIdToIndex := map[string]int{}
	stopIdToParent := map[string]string{}
	for csv.NextRow() {
		stopID := idColumn.Read()
		if _, exists := stopIdToIndex[stopID]; exists {
			w = append(w, warnings.NewStaticWarning(csv, warnings.DuplicateStopID{StopID: stopID}))
			continue
		}
		parentStopId := parentStationColumn.Read()
		rawType := typeColumn.Read()
		stopType, ok := parseStopType(rawType)
		coordinate := func(column, value string, limit float64) *float64 {
			if strings.TrimSpace(value) == "" {
				return nil
			}
			number := parseFiniteFloat64(value)
			if number == nil || math.Abs(*number) > limit {
				w = append(w, warnings.NewStaticWarning(csv, warnings.StopInvalidCoordinate{
					StopID: stopID, Column: column, Value: value,
				}))
				return nil
			}
			return number
		}
		stop := Stop{
			Id:                 stopID,
			Code:               codeColumn.Read(),
			Name:               nameColumn.Read(),
			TtsName:            ttsNameColumn.Read(),
			Description:        descriptionColumn.Read(),
			ZoneId:             zoneIdColumn.Read(),
			Longitude:          coordinate("stop_lon", longitudeColumn.Read(), 180),
			Latitude:           coordinate("stop_lat", latitudeColumn.Read(), 90),
			Url:                urlColumn.Read(),
			Type:               stopType,
			Timezone:           timezoneColumn.Read(),
			WheelchairBoarding: parseWheelchairBoarding(wheelchairBoardingColumn.Read()),
			PlatformCode:       platformCodeColumn.Read(),
			Direction:          directionColumn.Read(),
		}
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping stop %+v because of missing keys %s", stop, missingKeys)
			continue
		}
		if parentStopId != "" {
			stopIdToParent[stopID] = parentStopId
		}
		if !ok {
			w = append(w, warnings.NewStaticWarning(csv, warnings.StopInvalidLocationType{StopID: stopID, Value: rawType}))
		}
		if rawAccess := accessColumn.Read(); strings.TrimSpace(rawAccess) != "" {
			access, ok := parseStopAccess(rawAccess)
			// GTFS forbids stop_access on anything but a stop in a station.
			reason := ""
			switch {
			case !ok:
				reason = "not a valid value"
			case stop.Type != StopType_Stop:
				reason = "only a stop (location_type 0) may set it"
			case parentStopId == "":
				reason = "the stop has no parent_station"
			default:
				stop.Access = access
			}
			if reason != "" {
				w = append(w, warnings.NewStaticWarning(csv, warnings.StopAccessInvalid{StopID: stopID, Value: rawAccess, Reason: reason}))
			}
		}
		if levelID := levelIDColumn.Read(); levelID != "" {
			stop.Level = levelIdToLevel[levelID]
			if stop.Level == nil {
				w = append(w, warnings.NewStaticWarning(csv, warnings.StopUnknownLevel{StopID: stopID, LevelID: levelID}))
			}
		}
		stopIdToIndex[stop.Id] = len(stops)
		stops = append(stops, stop)
	}
	for stopId, parentStopId := range stopIdToParent {
		parentStopIndex, ok := stopIdToIndex[parentStopId]
		if !ok {
			continue
		}
		stops[stopIdToIndex[stopId]].Parent = &stops[parentStopIndex]
	}

	w = append(w, removeStopParentCycles(stops)...)
	for i := range stops {
		stop := &stops[i]
		parent := stop.Parent
		if parent == nil {
			continue
		}
		expected := StopType_Station
		if stop.Type == StopType_BoardingArea {
			expected = StopType_Stop
		}
		if stop.Type == StopType_Station || parent.Type != expected {
			stop.Parent = nil
			stop.Access = StopAccess_NotSpecified
			w = append(w, warnings.NewFileWarning(constants.StopsFile, warnings.StopParentInvalid{
				StopID: stop.Id, ParentID: parent.Id,
			}))
		}
	}

	// Inherit wheelchair boarding from parent stops if specified.
	if inheritWheelchairBoarding {
		for i := range stops {
			stop := &stops[i]
			stop.WheelchairBoarding = stop.EffectiveWheelchairBoarding()
		}
	}

	return stops, w
}

// removeStopParentCycles disconnects the cycle itself while preserving
// the parent relationships of stops that only lead to it.
func removeStopParentCycles(stops []Stop) []warnings.StaticWarning {
	var result []warnings.StaticWarning
	walk := make(map[*Stop]int)
	for i := range stops {
		for stop := &stops[i]; stop.Parent != nil; stop = stop.Parent {
			if first, seen := walk[stop]; seen {
				if first == i {
					for member := stop; ; {
						parent := member.Parent
						member.Parent = nil
						result = append(result, warnings.NewFileWarning(constants.StopsFile, warnings.StopParentCycle{
							StopID:   member.Id,
							ParentID: parent.Id,
						}))
						if parent == stop {
							break
						}
						member = parent
					}
				}
				break
			}
			walk[stop] = i
		}
	}
	return result
}

func parseLocationGroups(csv *csv.File) ([]LocationGroup, []warnings.StaticWarning) {
	idColumn := csv.RequiredColumn("location_group_id")
	nameColumn := csv.OptionalColumn("location_group_name")

	if w := checkForMissingColumns(csv); len(w) > 0 {
		return nil, w
	}

	var groups []LocationGroup
	for csv.NextRow() {
		id := idColumn.Read()
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping location group because of missing keys %s", missingKeys)
			continue
		}
		groups = append(groups, LocationGroup{Id: id, Name: nameColumn.Read()})
	}
	return groups, nil
}

// parseLocationGroupStops appends each row's stop to its group's Stops.
// A row naming an unknown group or stop is skipped with a warning.
func parseLocationGroupStops(csv *csv.File, groups []LocationGroup, stopIdToStop map[string]*Stop) []warnings.StaticWarning {
	groupIDColumn := csv.RequiredColumn("location_group_id")
	stopIDColumn := csv.RequiredColumn("stop_id")

	if w := checkForMissingColumns(csv); len(w) > 0 {
		return w
	}

	type membership struct{ groupID, stopID string }
	seen := make(map[membership]bool)
	idToGroup := map[string]*LocationGroup{}
	for i := range groups {
		idToGroup[groups[i].Id] = &groups[i]
	}
	var w []warnings.StaticWarning
	for csv.NextRow() {
		groupID := groupIDColumn.Read()
		stopID := stopIDColumn.Read()
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping location group stop because of missing keys %s", missingKeys)
			continue
		}
		group := idToGroup[groupID]
		if group == nil {
			w = append(w, warnings.NewStaticWarning(csv, warnings.LocationGroupUnknownGroup{
				GroupID: groupID,
				StopID:  stopID,
			}))
			continue
		}
		stop := stopIdToStop[stopID]
		if stop == nil {
			w = append(w, warnings.NewStaticWarning(csv, warnings.LocationGroupUnknownStop{
				GroupID: groupID,
				StopID:  stopID,
			}))
			continue
		}
		key := membership{groupID, stopID}
		if seen[key] {
			w = append(w, warnings.NewStaticWarning(csv, warnings.LocationGroupDuplicateStop{GroupID: groupID, StopID: stopID}))
			continue
		}
		seen[key] = true
		group.Stops = append(group.Stops, stop)
	}
	return w
}

func parseFloat64(s string) *float64 {
	if s == "" {
		return nil
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return nil
	}
	return &f
}

// parseTransfers reads transfers.txt. from_stop_id and to_stop_id are required
// unless the row links trips (transfer_type 4 or 5), in which case
// from_trip_id and to_trip_id are required instead and a linked trip's stop
// may be nil.
func parseTransfers(csv *csv.File, stopIdToStop map[string]*Stop, routeIdToRoute map[string]*Route, tripIdToTrip map[string]*ScheduledTrip) ([]Transfer, []warnings.StaticWarning) {
	fromStopIDColumn := csv.OptionalColumn("from_stop_id")
	toStopIDColumn := csv.OptionalColumn("to_stop_id")
	fromRouteIDColumn := csv.OptionalColumn("from_route_id")
	toRouteIDColumn := csv.OptionalColumn("to_route_id")
	fromTripIDColumn := csv.OptionalColumn("from_trip_id")
	toTripIDColumn := csv.OptionalColumn("to_trip_id")
	typeColumn := csv.OptionalColumn("transfer_type")
	transferTimeColumn := csv.OptionalColumn("min_transfer_time")

	// The stop columns are optional for linked trips only. If one is absent,
	// a single warning is added on the first row that needs it.
	var missingStopColumns []string
	if !fromStopIDColumn.Exists() {
		missingStopColumns = append(missingStopColumns, "from_stop_id")
	}
	if !toStopIDColumn.Exists() {
		missingStopColumns = append(missingStopColumns, "to_stop_id")
	}
	reportedMissingStopColumns := false

	var transfers []Transfer
	var w []warnings.StaticWarning
	// resolveStop looks up an optional stop id. ok is false, and a warning is
	// added, if the id is given but unknown.
	resolveStop := func(column, id string) (stop *Stop, ok bool) {
		if id == "" {
			return nil, true
		}
		stop = stopIdToStop[id]
		if stop == nil {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferUnknownReference{Column: column, ID: id}))
			return nil, false
		}
		return stop, true
	}
	// checkTripOnRoute warns if a trip and a route are both given on one side
	// of the transfer but the trip runs on another route. GTFS requires the
	// trip to belong to the route.
	checkTripOnRoute := func(tripColumn string, trip *ScheduledTrip, route *Route) {
		if trip != nil && route != nil && trip.Route.Id != route.Id {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferTripNotOnRoute{
				TripColumn: tripColumn,
				TripID:     trip.ID,
				RouteID:    route.Id,
			}))
		}
	}
	// checkStopType warns if a transfer names a stop whose location_type GTFS
	// does not allow: only a stop or a station, and only a stop for linked
	// trips, which run on one vehicle.
	checkStopType := func(column string, stop *Stop, linkedTrips bool) {
		switch {
		case stop == nil, stop.Type == StopType_Stop:
		case linkedTrips:
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferStopNotAllowed{Column: column, StopID: stop.Id, Allowed: "a stop (location_type 0)"}))
		case stop.Type != StopType_Station:
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferStopNotAllowed{Column: column, StopID: stop.Id, Allowed: "a stop or station (location_type 0 or 1)"}))
		}
	}
	for csv.NextRow() {
		rawType := typeColumn.Read()
		transferType, ok := parseTransferType(rawType)
		if !ok {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferInvalidType{Value: rawType}))
			continue
		}
		linkedTrips := transferType == TransferType_InSeat || transferType == TransferType_InSeatNotAllowed

		fromStopID := fromStopIDColumn.Read()
		toStopID := toStopIDColumn.Read()
		fromRouteID := fromRouteIDColumn.Read()
		toRouteID := toRouteIDColumn.Read()
		fromTripID := fromTripIDColumn.Read()
		toTripID := toTripIDColumn.Read()
		fromRoute := routeIdToRoute[fromRouteID]
		toRoute := routeIdToRoute[toRouteID]
		fromTrip := tripIdToTrip[fromTripID]
		toTrip := tripIdToTrip[toTripID]
		// An unknown route or trip cannot be treated as unset: that would turn
		// the rule into a less specific one that applies to more trips.
		warningsBefore := len(w)
		for _, ref := range []struct {
			column   string
			id       string
			known    bool
			required bool
		}{
			{"from_route_id", fromRouteID, fromRoute != nil, false},
			{"to_route_id", toRouteID, toRoute != nil, false},
			{"from_trip_id", fromTripID, fromTrip != nil, linkedTrips},
			{"to_trip_id", toTripID, toTrip != nil, linkedTrips},
		} {
			switch {
			case ref.id == "":
				if ref.required {
					w = append(w, warnings.NewStaticWarning(csv, warnings.TransferMissingTrip{Column: ref.column}))
				}
			case !ref.known:
				w = append(w, warnings.NewStaticWarning(csv, warnings.TransferUnknownReference{Column: ref.column, ID: ref.id}))
			}
		}
		if len(w) > warningsBefore {
			continue
		}
		checkTripOnRoute("from_trip_id", fromTrip, fromRoute)
		checkTripOnRoute("to_trip_id", toTrip, toRoute)
		if len(w) > warningsBefore {
			continue
		}

		if !linkedTrips {
			if len(missingStopColumns) > 0 {
				if !reportedMissingStopColumns {
					w = append(w, missingColumnsWarning(csv, missingStopColumns)...)
					reportedMissingStopColumns = true
				}
				continue
			}
			for _, ref := range []struct{ column, id string }{
				{"from_stop_id", fromStopID},
				{"to_stop_id", toStopID},
			} {
				if ref.id == "" {
					w = append(w, warnings.NewStaticWarning(csv, warnings.TransferMissingStop{Column: ref.column}))
				}
			}
			if len(w) > warningsBefore {
				continue
			}
		}
		fromStop, ok := resolveStop("from_stop_id", fromStopID)
		if !ok {
			continue
		}
		toStop, ok := resolveStop("to_stop_id", toStopID)
		if !ok {
			continue
		}
		checkStopType("from_stop_id", fromStop, linkedTrips)
		checkStopType("to_stop_id", toStop, linkedTrips)
		if len(w) > warningsBefore {
			continue
		}
		rawTime := transferTimeColumn.Read()
		minTime := parseInt32(rawTime)
		if (transferType == TransferType_RequiresTime || strings.TrimSpace(rawTime) != "") &&
			(minTime == nil || *minTime < 0) {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TransferInvalidMinimumTime{Value: rawTime}))
			if transferType == TransferType_RequiresTime {
				continue
			}
			minTime = nil
		}
		transfers = append(transfers, Transfer{
			From:            fromStop,
			To:              toStop,
			Type:            transferType,
			MinTransferTime: minTime,
			FromRoute:       fromRoute,
			ToRoute:         toRoute,
			FromTrip:        fromTrip,
			ToTrip:          toTrip,
		})
	}
	return transfers, w
}

// parseFiniteFloat64 is parseFloat64 that also rejects NaN and infinities,
// which strconv accepts but GTFS float fields do not allow.
func parseFiniteFloat64(s string) *float64 {
	f := parseFloat64(s)
	if f == nil || math.IsNaN(*f) || math.IsInf(*f, 0) {
		return nil
	}
	return f
}

func parseInt32(s string) *int32 {
	if s == "" {
		return nil
	}
	i, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	if err != nil {
		return nil
	}
	i32 := int32(i)
	return &i32
}

func parseCalendar(f *csv.File, m map[string]Service, timezone *time.Location) []warnings.StaticWarning {
	startDateColumn := f.RequiredColumn("start_date")
	endDateColumn := f.RequiredColumn("end_date")
	serviceIDColumn := f.RequiredColumn("service_id")
	var dayColumns [7]csv.RequiredColumn
	weekdayColumns := [...]string{
		"monday",
		"tuesday",
		"wednesday",
		"thursday",
		"friday",
		"saturday",
		"sunday",
	}
	for i, days := range weekdayColumns {
		dayColumns[i] = f.RequiredColumn(days)
	}

	if w := checkForMissingColumns(f); len(w) > 0 {
		return w
	}

	var w []warnings.StaticWarning
rows:
	for f.NextRow() {
		serviceId := serviceIDColumn.Read()
		var operates [7]bool
		for i, column := range dayColumns {
			raw := strings.TrimSpace(column.Read())
			switch raw {
			case "0":
			case "1":
				operates[i] = true
			default:
				w = append(w, warnings.NewStaticWarning(f, warnings.CalendarInvalidWeekday{
					ServiceID: serviceId, Column: weekdayColumns[i], Value: raw,
				}))
				continue rows
			}
		}
		startDate, err := parseTime(startDateColumn.Read(), timezone)
		if err != nil {
			log.Printf("Skipping calendar.txt row because of invalid start_date: %v (service_id %q)", err, serviceId)
			w = append(w, warnings.NewStaticWarning(f, warnings.CalendarInvalidDate{
				ServiceID: serviceId, Column: "start_date", Value: startDateColumn.Read(),
			}))
			continue
		}
		endDate, err := parseTime(endDateColumn.Read(), timezone)
		if err != nil {
			log.Printf("Skipping calendar.txt row because of invalid end_date: %v (service_id %q)", err, serviceId)
			w = append(w, warnings.NewStaticWarning(f, warnings.CalendarInvalidDate{
				ServiceID: serviceId, Column: "end_date", Value: endDateColumn.Read(),
			}))
			continue
		}
		if endDate.Before(startDate) {
			w = append(w, warnings.NewStaticWarning(f, warnings.CalendarInvalidRange{
				ServiceID: serviceId, StartDate: startDateColumn.Read(), EndDate: endDateColumn.Read(),
			}))
			continue
		}
		service := Service{
			Id:        serviceId,
			Monday:    operates[0],
			Tuesday:   operates[1],
			Wednesday: operates[2],
			Thursday:  operates[3],
			Friday:    operates[4],
			Saturday:  operates[5],
			Sunday:    operates[6],
			StartDate: startDate,
			EndDate:   endDate,
		}
		if missingKeys := f.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping calendar because of missing keys %s", missingKeys)
			continue
		}
		if _, exists := m[service.Id]; exists {
			w = append(w, warnings.NewStaticWarning(f, warnings.CalendarDuplicateServiceID{ServiceID: service.Id}))
			continue
		}
		m[service.Id] = service
	}
	return w
}

func parseCalendarDates(
	csv *csv.File,
	m map[string]Service,
	timezone *time.Location,
) (w []warnings.StaticWarning) {
	serviceIDColumn := csv.RequiredColumn("service_id")
	dateColumn := csv.RequiredColumn("date")
	exceptionTypeColumn := csv.RequiredColumn("exception_type")

	if err := csv.MissingRequiredColumns(); err != nil {
		fmt.Println(err)
		return
	}

	// calendar.txt is parsed first, so services already here came from it.
	fromCalendar := map[string]bool{}
	for id := range m {
		fromCalendar[id] = true
	}

	// Track the first valid occurrence of each primary key.
	type calendarDateKey struct {
		serviceID string
		date      string
	}

	type calendarDateOccurrence struct {
		exceptionType string
		rowNumber     int
	}

	seen := make(map[calendarDateKey]calendarDateOccurrence)

	for csv.NextRow() {
		serviceId := serviceIDColumn.Read()

		date, err := parseTime(dateColumn.Read(), timezone)
		if err != nil {
			log.Printf(
				"Skipping calendar_dates.txt row because of invalid date: %v (service_id %q)",
				err,
				serviceId,
			)
			w = append(w, warnings.NewStaticWarning(csv, warnings.CalendarInvalidDate{
				ServiceID: serviceId, Column: "date", Value: dateColumn.Read(),
			}))
			continue
		}

		exceptionType := strings.TrimSpace(exceptionTypeColumn.Read())

		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf(
				"Skipping calendar because of missing keys %s",
				missingKeys,
			)
			continue
		}

		// Only exception types 1 and 2 are valid calendar exceptions.
		if exceptionType != "1" && exceptionType != "2" {
			w = append(w, warnings.NewStaticWarning(csv, warnings.CalendarDateInvalidExceptionType{
				ServiceID: serviceId,
				Date:      date.Format("20060102"),
				Value:     exceptionType,
			}))
			continue
		}

		// GTFS defines (service_id, date) as the primary key.
		key := calendarDateKey{
			serviceID: serviceId,
			date:      date.Format("20060102"),
		}

		if first, exists := seen[key]; exists {
			// Report every occurrence after the first one.
			w = append(w, warnings.NewStaticWarning(
				csv,
				warnings.CalendarDateDuplicate{
					ServiceID:              serviceId,
					Date:                   key.date,
					FirstExceptionType:     first.exceptionType,
					DuplicateExceptionType: exceptionType,
					FirstRowNumber:         first.rowNumber,
				},
			))
		} else {
			seen[key] = calendarDateOccurrence{
				exceptionType: exceptionType,
				rowNumber:     csv.RowNumber(),
			}
		}

		// Preserve existing behavior: the parser reports duplicate data
		// but does not choose which exception should take precedence.
		service, ok := m[serviceId]
		service.Id = serviceId

		if !ok {
			service.StartDate = date
			service.EndDate = date
		} else if !fromCalendar[serviceId] {
			if date.Before(service.StartDate) {
				service.StartDate = date
			}

			if service.EndDate.Before(date) {
				service.EndDate = date
			}
		}

		switch exceptionType {
		case "1":
			service.AddedDates = append(service.AddedDates, date)

		case "2":
			service.RemovedDates = append(service.RemovedDates, date)
		}

		m[service.Id] = service
	}

	return w
}

func parseTime(s string, timezone *time.Location) (time.Time, error) {
	return parseServiceDate(strings.TrimSpace(s), timezone)
}

// parseServiceDate resolves the published civil date in the feed timezone.
func parseServiceDate(s string, loc *time.Location) (time.Time, error) {
	const layout = "20060102"
	civil, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, err
	}
	y, m, d := civil.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if midnight.Format(layout) == s {
		return midnight, nil
	}
	// DST can skip local midnight. Use the first instant of the date at
	// that transition so a time-of-day comparison still has a useful base.
	_, transition := midnight.ZoneBounds()
	if !transition.IsZero() && transition.Format(layout) == s {
		return transition, nil
	}
	return time.Time{}, fmt.Errorf("service date %q does not exist in %s", s, loc)
}

func parseScheduledTrips(csv *csv.File, routeIdToRoute map[string]*Route, services []Service, shapeIDToShape map[string]*Shape) []ScheduledTrip {
	routeIDColumn := csv.RequiredColumn("route_id")
	serviceIDColumn := csv.RequiredColumn("service_id")
	tripIDColumn := csv.RequiredColumn("trip_id")
	tripHeadsignColumn := csv.OptionalColumn("trip_headsign")
	tripShortNameColumn := csv.OptionalColumn("trip_short_name")
	directionIDColumn := csv.OptionalColumn("direction_id")
	blockIDColumn := csv.OptionalColumn("block_id")
	wheelchairAccessibleColumn := csv.OptionalColumn("wheelchair_accessible")
	bikesAllowedColumn := csv.OptionalColumn("bikes_allowed")
	carsAllowedColumn := csv.OptionalColumn("cars_allowed")
	shapeIDColumn := csv.OptionalColumn("shape_id")
	safeDurationFactorColumn := csv.OptionalColumn("safe_duration_factor")
	safeDurationOffsetColumn := csv.OptionalColumn("safe_duration_offset")

	if err := csv.MissingRequiredColumns(); err != nil {
		fmt.Println(err)
		return nil
	}

	idToService := servicesByID(services)
	var trips []ScheduledTrip
	for csv.NextRow() {
		trip := ScheduledTrip{
			Route:                routeIdToRoute[routeIDColumn.Read()],
			Service:              idToService[serviceIDColumn.Read()],
			ID:                   tripIDColumn.Read(),
			Headsign:             tripHeadsignColumn.Read(),
			ShortName:            tripShortNameColumn.Read(),
			DirectionId:          parseDirectionID_GTFSStatic(directionIDColumn.ReadOr("")),
			BlockID:              blockIDColumn.Read(),
			WheelchairAccessible: parseWheelchairBoarding(wheelchairAccessibleColumn.Read()),
			BikesAllowed:         parseBikesAllowed(bikesAllowedColumn.ReadOr("")),
			CarsAllowed:          parseCarsAllowed(carsAllowedColumn.ReadOr("")),
			SafeDurationFactor:   parseFiniteFloat64(safeDurationFactorColumn.Read()),
			SafeDurationOffset:   parseFiniteFloat64(safeDurationOffsetColumn.Read()),
		}

		shapeIDOrNil := shapeIDColumn.Read()
		if shapeIDOrNil != "" && shapeIDToShape != nil {
			if shape, ok := shapeIDToShape[shapeIDOrNil]; ok {
				trip.Shape = shape
			} else {
				log.Printf("Shape %s not found for trip %s", shapeIDOrNil, trip.ID)
			}
		}

		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping trip because of missing keys %s", missingKeys)
			continue
		}
		if trip.Route == nil {
			log.Print("Skipping trip because of missing route")
			continue
		}
		if trip.Service == nil {
			log.Print("Skipping trip because of missing service")
			continue
		}
		trips = append(trips, trip)
	}
	return trips
}

// stopTimeReferences resolves the ids a stop_times.txt row may point at.
type stopTimeReferences struct {
	trips        []ScheduledTrip
	tripIndexes  map[string]int
	stops        map[string]*Stop
	locations    map[string]*Location
	groups       map[string]*LocationGroup
	bookingRules map[string]*BookingRule
	// invalidBookingRules holds the ids reported as BookingRuleInvalid.
	invalidBookingRules map[string]bool
}

func newStopTimeReferences(static *Static, stopIdToStop map[string]*Stop) stopTimeReferences {
	refs := stopTimeReferences{
		trips:        static.Trips,
		tripIndexes:  tripIndexByID(static.Trips),
		stops:        stopIdToStop,
		locations:    map[string]*Location{},
		groups:       map[string]*LocationGroup{},
		bookingRules: map[string]*BookingRule{},

		invalidBookingRules: map[string]bool{},
	}
	for i := range static.Locations {
		refs.locations[static.Locations[i].Id] = &static.Locations[i]
	}
	for i := range static.LocationGroups {
		refs.groups[static.LocationGroups[i].Id] = &static.LocationGroups[i]
	}
	for i := range static.BookingRules {
		refs.bookingRules[static.BookingRules[i].Id] = &static.BookingRules[i]
	}
	for _, warning := range static.Warnings {
		if invalid, ok := warning.Kind.(warnings.BookingRuleInvalid); ok {
			refs.invalidBookingRules[invalid.BookingRuleID] = true
		}
	}
	return refs
}

// stopTimePlace is the exactly-one-of stop / location / location group that a
// stop_times.txt row serves.
type stopTimePlace struct {
	stop     *Stop
	location *Location
	group    *LocationGroup
}

// resolvePlace enforces GTFS's exactly-one-of rule for stop_id, location_id
// and location_group_id and resolves the one id given. A non-empty reason
// means the row must be skipped.
func (refs stopTimeReferences) resolvePlace(stopID, locationID, groupID string) (stopTimePlace, string) {
	referenced := 0
	for _, id := range []string{stopID, locationID, groupID} {
		if id != "" {
			referenced++
		}
	}
	if referenced != 1 {
		return stopTimePlace{}, fmt.Sprintf(
			"row references %d of stop_id, location_id and location_group_id; exactly one is required", referenced)
	}
	var place stopTimePlace
	switch {
	case stopID != "":
		place.stop = refs.stops[stopID]
		if place.stop == nil {
			return stopTimePlace{}, fmt.Sprintf("unknown stop_id %q", stopID)
		}
		if place.stop.Type != StopType_Stop {
			return stopTimePlace{}, fmt.Sprintf("stop_id %q is not a stop or platform (location_type 0)", stopID)
		}
	case locationID != "":
		place.location = refs.locations[locationID]
		if place.location == nil {
			return stopTimePlace{}, fmt.Sprintf("unknown location_id %q", locationID)
		}
	default:
		place.group = refs.groups[groupID]
		if place.group == nil {
			return stopTimePlace{}, fmt.Sprintf("unknown location_group_id %q", groupID)
		}
	}
	return place, ""
}

// resolveBookingRule resolves an optional booking rule id. A non-empty reason
// means the id was given but does not exist or its rule was skipped.
func (refs stopTimeReferences) resolveBookingRule(column, id string) (*BookingRule, string) {
	if id == "" {
		return nil, ""
	}
	rule := refs.bookingRules[id]
	if rule == nil {
		if refs.invalidBookingRules[id] {
			return nil, fmt.Sprintf("%s %q refers to an invalid booking rule", column, id)
		}
		return nil, fmt.Sprintf("unknown %s %q", column, id)
	}
	return rule, ""
}

// parsePickupDropOffWindow parses the two window cells of a row. Both empty
// means "not windowed" (nil pointers, empty reason). Any other invalid
// combination, including an end before the start, returns the reason the row
// must be skipped. A zero-length window (start == end) is allowed.
func parsePickupDropOffWindow(startRaw, endRaw string) (start, end *time.Duration, reason string) {
	startRaw = strings.TrimSpace(startRaw)
	endRaw = strings.TrimSpace(endRaw)
	if startRaw == "" && endRaw == "" {
		return nil, nil, ""
	}
	if startRaw == "" || endRaw == "" {
		return nil, nil, "start_pickup_drop_off_window and end_pickup_drop_off_window must be set together"
	}
	startWindow, startOk := parseGtfsTimeToDuration(startRaw)
	endWindow, endOk := parseGtfsTimeToDuration(endRaw)
	if !startOk || !endOk {
		return nil, nil, fmt.Sprintf("unparsable pickup/drop-off window %q-%q", startRaw, endRaw)
	}
	if endWindow < startWindow {
		return nil, nil, fmt.Sprintf("pickup/drop-off window %q-%q ends before it starts", startRaw, endRaw)
	}
	return &startWindow, &endWindow, ""
}

// checkWindowUsage applies the GTFS presence rules that tie windows to the
// kind of place a row references and to arrival/departure times.
func checkWindowUsage(windowed bool, place stopTimePlace, arrivalRaw, departureRaw string) string {
	arrivalRaw = strings.TrimSpace(arrivalRaw)
	departureRaw = strings.TrimSpace(departureRaw)
	if windowed && (arrivalRaw != "" || departureRaw != "") {
		return "arrival_time/departure_time are forbidden on a row with a pickup/drop-off window"
	}
	if !windowed && place.stop == nil {
		return "location_id and location_group_id rows require start/end_pickup_drop_off_window"
	}
	return ""
}

// parseArrivalDeparture parses the two time cells, copying whichever is
// present into the one that is missing, and reports whether either non-empty
// cell could not be parsed.
func parseArrivalDeparture(arrivalRaw, departureRaw string) (arrival, departure time.Duration, arrivalInvalid, departureInvalid bool) {
	arrival, arrivalOk := parseGtfsTimeToDuration(arrivalRaw)
	departure, departureOk := parseGtfsTimeToDuration(departureRaw)
	arrivalInvalid = !arrivalOk && strings.TrimSpace(arrivalRaw) != ""
	departureInvalid = !departureOk && strings.TrimSpace(departureRaw) != ""
	if !arrivalOk && !departureOk {
		return missingTime, missingTime, arrivalInvalid, departureInvalid
	}
	if !departureOk {
		departure = arrival
	}
	if !arrivalOk {
		arrival = departure
	}
	return arrival, departure, arrivalInvalid, departureInvalid
}

func parseScheduledStopTimes(csv *csv.File, static *Static, stopIdToStop map[string]*Stop) ([]warnings.StaticWarning, bool) {
	reader, missing := newStopTimeReader(csv, newStopTimeReferences(static, stopIdToStop))
	if missing != nil {
		return missingColumnsWarning(csv, missing), hasRouteContinuousBehavior(static.Trips)
	}
	stopTimesByTrip := readTripRows(csv, reader.tripIDColumn, len(static.Trips), reader.refs.tripIndexes, reader.read)
	for i, stopTimes := range stopTimesByTrip {
		if len(stopTimes) == 0 {
			continue
		}
		static.Trips[i].StopTimes = finishTripStopTimes(stopTimes, reader.hasShapeDistances)
	}
	return reader.warnings, reader.hasContinuousBehavior
}

// stopTimeReader builds a ScheduledStopTime from each row of stop_times.txt.
type stopTimeReader struct {
	file                        *csv.File
	tripIDColumn                csv.RequiredColumn
	stopSequenceColumn          csv.RequiredColumn
	stopIDColumn                csv.OptionalColumn
	locationIDColumn            csv.OptionalColumn
	locationGroupIDColumn       csv.OptionalColumn
	arrivalTimeColumn           csv.OptionalColumn
	departureTimeColumn         csv.OptionalColumn
	startWindowColumn           csv.OptionalColumn
	endWindowColumn             csv.OptionalColumn
	stopHeadsignColumn          csv.OptionalColumn
	pickupTypeColumn            csv.OptionalColumn
	dropOffTypeColumn           csv.OptionalColumn
	continuousPickupColumn      csv.OptionalColumn
	continuousDropOffColumn     csv.OptionalColumn
	shapeDistanceTraveledColumn csv.OptionalColumn
	timepointColumn             csv.OptionalColumn
	pickupBookingRuleIDColumn   csv.OptionalColumn
	dropOffBookingRuleIDColumn  csv.OptionalColumn
	safeDurationFactorColumn    csv.OptionalColumn
	safeDurationOffsetColumn    csv.OptionalColumn

	refs      stopTimeReferences
	headsigns stringInterner

	// hasShapeDistances is set once any row read so far has a
	// shape_dist_traveled value. It picks how a trip's missing times are
	// interpolated, for the whole feed.
	hasShapeDistances bool
	// hasContinuousBehavior tracks effective continuous pickup/drop-off
	// policies, including policies on rows that are later rejected.
	hasContinuousBehavior bool
	// warnings holds a warning for each row read so far that breaks a
	// GTFS-Flex rule, unless discardWarnings is set.
	warnings []warnings.StaticWarning
	// discardWarnings is set by readers whose warnings were already
	// reported by an earlier pass over the same file.
	discardWarnings bool
}

// newStopTimeReader returns nil and the names of any missing required columns.
func newStopTimeReader(f *csv.File, refs stopTimeReferences) (*stopTimeReader, []string) {
	reader := &stopTimeReader{
		file:                        f,
		tripIDColumn:                f.RequiredColumn("trip_id"),
		stopSequenceColumn:          f.RequiredColumn("stop_sequence"),
		stopIDColumn:                f.OptionalColumn("stop_id"),
		locationIDColumn:            f.OptionalColumn("location_id"),
		locationGroupIDColumn:       f.OptionalColumn("location_group_id"),
		arrivalTimeColumn:           f.OptionalColumn("arrival_time"),
		departureTimeColumn:         f.OptionalColumn("departure_time"),
		startWindowColumn:           f.OptionalColumn("start_pickup_drop_off_window"),
		endWindowColumn:             f.OptionalColumn("end_pickup_drop_off_window"),
		stopHeadsignColumn:          f.OptionalColumn("stop_headsign"),
		pickupTypeColumn:            f.OptionalColumn("pickup_type"),
		dropOffTypeColumn:           f.OptionalColumn("drop_off_type"),
		continuousPickupColumn:      f.OptionalColumn("continuous_pickup"),
		continuousDropOffColumn:     f.OptionalColumn("continuous_drop_off"),
		shapeDistanceTraveledColumn: f.OptionalColumn("shape_dist_traveled"),
		timepointColumn:             f.OptionalColumn("timepoint"),
		pickupBookingRuleIDColumn:   f.OptionalColumn("pickup_booking_rule_id"),
		dropOffBookingRuleIDColumn:  f.OptionalColumn("drop_off_booking_rule_id"),
		safeDurationFactorColumn:    f.OptionalColumn("safe_duration_factor"),
		safeDurationOffsetColumn:    f.OptionalColumn("safe_duration_offset"),
	}
	if missing := f.MissingRequiredColumns(); missing != nil {
		return nil, missing
	}
	// Each of the three place columns is optional, but a file with none of
	// them can't place any row, so report stop_id as missing rather than
	// warning on every row.
	if !reader.stopIDColumn.Exists() && !reader.locationIDColumn.Exists() && !reader.locationGroupIDColumn.Exists() {
		return nil, []string{"stop_id"}
	}
	reader.refs = refs
	reader.headsigns = stringInterner{}
	return reader, nil
}

type stopTimeVisit struct {
	sequence     int
	place        stopTimePlace
	startWindow  *time.Duration
	endWindow    *time.Duration
	arrivalRaw   string
	departureRaw string
}

// readVisit validates the visit fields shared by full and stops-only parsing.
func (r *stopTimeReader) readVisit() (stopTimeVisit, bool) {
	rawStopSequence := r.stopSequenceColumn.Read()
	stopSequence, err := strconv.Atoi(strings.TrimSpace(rawStopSequence))
	if err != nil || stopSequence < 0 {
		log.Printf("Skipping stop time because stop_sequence %q is not a non-negative integer", rawStopSequence)
		return stopTimeVisit{}, false
	}

	place, reason := r.refs.resolvePlace(r.stopIDColumn.Read(), r.locationIDColumn.Read(), r.locationGroupIDColumn.Read())
	if reason != "" {
		r.warn(warnings.StopTimeInvalidReference{Reason: reason})
		return stopTimeVisit{}, false
	}
	// A window cell holding only spaces is empty: the row has no window.
	startWindow, endWindow, reason := parsePickupDropOffWindow(r.startWindowColumn.Read(), r.endWindowColumn.Read())
	if reason != "" {
		r.warn(warnings.StopTimeInvalidWindow{Reason: reason})
		return stopTimeVisit{}, false
	}
	arrivalRaw := r.arrivalTimeColumn.Read()
	departureRaw := r.departureTimeColumn.Read()
	if reason := checkWindowUsage(startWindow != nil, place, arrivalRaw, departureRaw); reason != "" {
		r.warn(warnings.StopTimeInvalidWindow{Reason: reason})
		return stopTimeVisit{}, false
	}
	return stopTimeVisit{
		sequence: stopSequence, place: place, startWindow: startWindow, endWindow: endWindow,
		arrivalRaw: arrivalRaw, departureRaw: departureRaw,
	}, true
}

// recordContinuousBehavior checks the effective policies before validating
// the rest of the row. A malformed visit can still declare continuous service.
func (r *stopTimeReader) recordContinuousBehavior(tripIndex int) {
	if tripIndex < 0 || tripIndex >= len(r.refs.trips) {
		return
	}
	route := r.refs.trips[tripIndex].Route
	if route == nil {
		return
	}
	if continuousStopPolicy(r.continuousPickupColumn.Read(), route.ContinuousPickup) != PickupDropOffPolicy_No ||
		continuousStopPolicy(r.continuousDropOffColumn.Read(), route.ContinuousDropOff) != PickupDropOffPolicy_No {
		r.hasContinuousBehavior = true
	}
}

// read builds the stop time for a valid visit in the current row.
func (r *stopTimeReader) read(tripIndex int) (ScheduledStopTime, bool) {
	r.recordContinuousBehavior(tripIndex)
	visit, ok := r.readVisit()
	if !ok {
		return ScheduledStopTime{}, false
	}
	// A booking rule only adds rider information, so an unresolvable id
	// keeps the row (with no rule) rather than dropping the service.
	pickupRule, reason := r.refs.resolveBookingRule("pickup_booking_rule_id", r.pickupBookingRuleIDColumn.Read())
	if reason != "" {
		r.warn(warnings.StopTimeInvalidReference{Reason: reason})
	}
	dropOffRule, reason := r.refs.resolveBookingRule("drop_off_booking_rule_id", r.dropOffBookingRuleIDColumn.Read())
	if reason != "" {
		r.warn(warnings.StopTimeInvalidReference{Reason: reason})
	}

	arrival, departure, arrivalInvalid, departureInvalid := parseArrivalDeparture(visit.arrivalRaw, visit.departureRaw)
	if arrivalInvalid {
		r.warn(warnings.StopTimeInvalidTime{Column: "arrival_time", Value: visit.arrivalRaw})
	}
	if departureInvalid {
		r.warn(warnings.StopTimeInvalidTime{Column: "departure_time", Value: visit.departureRaw})
	}
	shapeDistTraveled := parseFiniteFloat64(r.shapeDistanceTraveledColumn.Read())
	if shapeDistTraveled != nil {
		r.hasShapeDistances = true
	}
	route := r.refs.trips[tripIndex].Route
	stopTime := ScheduledStopTime{
		Stop:                  visit.place.stop,
		Headsign:              r.headsigns.intern(r.stopHeadsignColumn.Read()),
		ArrivalTime:           arrival,
		DepartureTime:         departure,
		StopSequence:          visit.sequence,
		PickupType:            parsePickupDropOffPolicyOrYes(r.pickupTypeColumn.Read()),
		DropOffType:           parsePickupDropOffPolicyOrYes(r.dropOffTypeColumn.Read()),
		ContinuousPickup:      continuousStopPolicy(r.continuousPickupColumn.Read(), route.ContinuousPickup),
		ContinuousDropOff:     continuousStopPolicy(r.continuousDropOffColumn.Read(), route.ContinuousDropOff),
		ShapeDistanceTraveled: shapeDistTraveled,
		// A windowed record has no exact time whatever timepoint says.
		ExactTimes: visit.startWindow == nil && strings.TrimSpace(r.timepointColumn.ReadOr("1")) != "0",
		Flex: newFlexStopTime(FlexStopTime{
			Location:                 visit.place.location,
			LocationGroup:            visit.place.group,
			StartPickupDropOffWindow: visit.startWindow,
			EndPickupDropOffWindow:   visit.endWindow,
			PickupBookingRule:        pickupRule,
			DropOffBookingRule:       dropOffRule,
			SafeDurationFactor:       parseFiniteFloat64(r.safeDurationFactorColumn.Read()),
			SafeDurationOffset:       parseFiniteFloat64(r.safeDurationOffsetColumn.Read()),
		}),
	}
	return stopTime, true
}

// continuousStopPolicy returns the segment's override when supplied and the
// route's policy when the stop_times cell is blank or absent.
func continuousStopPolicy(value string, routePolicy PickupDropOffPolicy) PickupDropOffPolicy {
	if strings.TrimSpace(value) == "" {
		return routePolicy
	}
	return parsePickupDropOffPolicy(value)
}

func (r *stopTimeReader) warn(kind warnings.StaticWarningKind) {
	if r.discardWarnings {
		return
	}
	r.warnings = append(r.warnings, warnings.NewStaticWarning(r.file, kind))
}

// finishTripStopTimes orders one trip's stop times by stop_sequence and fills
// in missing times. hasShapeDistances must be stopTimeReader's value after it
// has read every row of the file, because it decides how times are
// interpolated for the whole feed.
func finishTripStopTimes(stopTimes []ScheduledStopTime, hasShapeDistances bool) []ScheduledStopTime {
	// Trips often arrive in sequence order. Avoid setting up a reflective
	// swapper for every trip, and compare by index to avoid copying rows.
	for i := 1; i < len(stopTimes); i++ {
		if stopTimes[i].StopSequence < stopTimes[i-1].StopSequence {
			sort.Slice(stopTimes, func(a, b int) bool {
				return stopTimes[a].StopSequence < stopTimes[b].StopSequence
			})
			break
		}
	}
	result := interpolateTimedStopTimes(stopTimes, hasShapeDistances)
	for i := range result {
		result[i].TimesMissing = isUntimed(&result[i]) && !result[i].IsWindowed()
		if result[i].ArrivalTime == missingTime {
			result[i].ArrivalTime = 0
		}
		if result[i].DepartureTime == missingTime {
			result[i].DepartureTime = 0
		}
	}
	return result
}

type stopVisit struct {
	sequence int
	stop     *Stop
}

// parseTripStops is the StopTimesStopsOnly counterpart of
// parseScheduledStopTimes: it keeps only each trip's sequence of stops, so
// rows without a known stop (including every GTFS-Flex location or location
// group row) are dropped. stop_id is optional because a feed with only Flex
// service may leave it out.
func parseTripStops(csv *csv.File, static *Static, stopIdToStop map[string]*Stop) bool {
	refs := newStopTimeReferences(static, stopIdToStop)
	reader, missing := newStopTimeReader(csv, refs)
	if missing != nil {
		fmt.Println(missing)
		return hasRouteContinuousBehavior(static.Trips)
	}
	reader.discardWarnings = true

	visitsByTrip := readTripRows(csv, reader.tripIDColumn, len(static.Trips), refs.tripIndexes, func(tripIndex int) (stopVisit, bool) {
		reader.recordContinuousBehavior(tripIndex)
		visit, ok := reader.readVisit()
		return stopVisit{sequence: visit.sequence, stop: visit.place.stop}, ok && visit.place.stop != nil
	})
	for i, visits := range visitsByTrip {
		if len(visits) == 0 {
			continue
		}
		slices.SortFunc(visits, func(a, b stopVisit) int {
			return cmp.Compare(a.sequence, b.sequence)
		})
		tripStops := make([]*Stop, len(visits))
		for j := range visits {
			tripStops[j] = visits[j].stop
		}
		static.Trips[i].Stops = tripStops
		visitsByTrip[i] = nil
	}
	return reader.hasContinuousBehavior
}

// hasRouteContinuousBehavior is used when StopTimesNone intentionally skips
// stop_times.txt, leaving route-level policies as the available signal.
func hasRouteContinuousBehavior(trips []ScheduledTrip) bool {
	for _, trip := range trips {
		if trip.Route != nil && (trip.Route.ContinuousPickup != PickupDropOffPolicy_No ||
			trip.Route.ContinuousDropOff != PickupDropOffPolicy_No) {
			return true
		}
	}
	return false
}

// agenciesByID maps each agency ID to its first agency, so a repeated
// agency_id resolves the same way for every file that references it.
func agenciesByID(agencies []Agency) map[string]*Agency {
	idToAgency := make(map[string]*Agency, len(agencies))
	for i := range agencies {
		if _, ok := idToAgency[agencies[i].Id]; !ok {
			idToAgency[agencies[i].Id] = &agencies[i]
		}
	}
	return idToAgency
}

func faresByID(fares []FareAttribute) map[string]*FareAttribute {
	idToFare := make(map[string]*FareAttribute, len(fares))
	for i := range fares {
		idToFare[fares[i].Id] = &fares[i]
	}
	return idToFare
}

// isStopOrStation reports whether s is a stop (location_type 0) or a
// station.
func isStopOrStation(s *Stop) bool {
	return s.Type == StopType_Stop || s.Type == StopType_Station
}

// parseEnum reads an integer enum, ignoring surrounding whitespace. ok is
// false unless it is in [lo, hi].
func parseEnum[T ~int32](s string, lo, hi T) (v T, ok bool) {
	i := parseInt32(strings.TrimSpace(s))
	if i == nil || T(*i) < lo || T(*i) > hi {
		return 0, false
	}
	return T(*i), true
}

// idSet returns the set of the items' IDs, for references to IDs that several
// items may share, such as a fare_product_id.
func idSet[T any](items []T, id func(T) string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[id(item)] = true
	}
	return set
}

func servicesByID(services []Service) map[string]*Service {
	idToService := make(map[string]*Service, len(services))
	for i := range services {
		idToService[services[i].Id] = &services[i]
	}
	return idToService
}

func riderCategoriesByID(categories []RiderCategory) map[string]*RiderCategory {
	idToCategory := make(map[string]*RiderCategory, len(categories))
	for i := range categories {
		idToCategory[categories[i].Id] = &categories[i]
	}
	return idToCategory
}

func fareMediaByID(media []FareMedia) map[string]*FareMedia {
	idToMedia := make(map[string]*FareMedia, len(media))
	for i := range media {
		idToMedia[media[i].Id] = &media[i]
	}
	return idToMedia
}

func areasByID(areas []Area) map[string]*Area {
	idToArea := make(map[string]*Area, len(areas))
	for i := range areas {
		idToArea[areas[i].Id] = &areas[i]
	}
	return idToArea
}

func networksByID(networks []Network) map[string]*Network {
	idToNetwork := make(map[string]*Network, len(networks))
	for i := range networks {
		idToNetwork[networks[i].Id] = &networks[i]
	}
	return idToNetwork
}

func levelsByID(levels []Level) map[string]*Level {
	idToLevel := make(map[string]*Level, len(levels))
	for i := range levels {
		idToLevel[levels[i].Id] = &levels[i]
	}
	return idToLevel
}

func routesByID(routes []Route) map[string]*Route {
	idToRoute := make(map[string]*Route, len(routes))
	for i := range routes {
		idToRoute[routes[i].Id] = &routes[i]
	}
	return idToRoute
}

func stopsByID(stops []Stop) map[string]*Stop {
	idToStop := make(map[string]*Stop, len(stops))
	for i := range stops {
		idToStop[stops[i].Id] = &stops[i]
	}
	return idToStop
}

// readTripRows groups the rows eachTripRow accepts by trip, indexed by trip
// index. idToTripIndex must map trip IDs to indexes below tripCount.
//
// Each trip's rows are buffered while they are contiguous among the accepted
// rows and then copied into a slice of exactly that size, so the result
// carries no slack capacity. A trip whose rows resume after another trip's
// grows by append instead, and is trimmed to size once the file is read.
func readTripRows[T any](f *csv.File, tripIDColumn csv.RequiredColumn, tripCount int, idToTripIndex map[string]int, readRow func(int) (T, bool)) [][]T {
	rowsByTrip := make([][]T, tripCount)
	resumed := map[int]bool{}
	var pending []T
	currentTrip := -1
	flush := func() {
		if currentTrip < 0 || len(pending) == 0 {
			return
		}
		if rowsByTrip[currentTrip] == nil {
			rowsByTrip[currentTrip] = make([]T, len(pending))
			copy(rowsByTrip[currentTrip], pending)
		} else {
			rowsByTrip[currentTrip] = append(rowsByTrip[currentTrip], pending...)
			resumed[currentTrip] = true
		}
		pending = pending[:0]
	}
	eachTripRow(f, tripIDColumn, idToTripIndex, readRow, func(tripIndex int, row T) bool {
		if tripIndex != currentTrip {
			flush()
			currentTrip = tripIndex
		}
		pending = append(pending, row)
		return true
	})
	flush()
	for i := range resumed {
		rowsByTrip[i] = append([]T(nil), rowsByTrip[i]...)
	}
	return rowsByTrip
}

// eachTripRow reads every row of a stop_times-shaped file and passes the trip
// index and the value readRow builds to accept, in file order, until accept
// returns false. Rows for which readRow returns false, rows with missing
// required values, and rows for unknown trips are dropped.
func eachTripRow[T any](f *csv.File, tripIDColumn csv.RequiredColumn, idToTripIndex map[string]int, readRow func(int) (T, bool), accept func(tripIndex int, row T) bool) {
	// Rows of one trip are usually contiguous, so the trip of the previous row
	// saves a map lookup on most rows.
	var tripID string
	tripIndex, known := 0, false
	for f.NextRow() {
		if id := tripIDColumn.Read(); id != tripID {
			tripID = id
			tripIndex, known = idToTripIndex[id]
		}
		// readRow runs only for rows of known trips, so it never warns about
		// a row that would be dropped anyway.
		if !known {
			continue
		}
		row, ok := readRow(tripIndex)
		if !ok {
			continue
		}
		if missingKeys := f.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping stop time because of missing keys %s", missingKeys)
			continue
		}
		if !accept(tripIndex, row) {
			return
		}
	}
}

// tripIndexByID maps each trip ID to its index in trips. When an ID repeats,
// the last trip with it wins.
func tripIndexByID(trips []ScheduledTrip) map[string]int {
	idToTripIndex := make(map[string]int, len(trips))
	for i := range trips {
		idToTripIndex[trips[i].ID] = i
	}
	return idToTripIndex
}

// stringInterner deduplicates strings read from CSV rows. Beyond saving
// memory on repeated values, it copies each value out of its row: a string
// sliced from a row keeps the whole row alive.
type stringInterner map[string]string

func (m stringInterner) intern(s string) string {
	if s == "" {
		return ""
	}
	if v, ok := m[s]; ok {
		return v
	}
	s = strings.Clone(s)
	m[s] = s
	return s
}

// newFlexStopTime returns a copy of flex on the heap, or nil when it sets no
// field. Copying into new storage, rather than returning &flex, keeps rows
// without Flex columns from allocating.
func newFlexStopTime(flex FlexStopTime) *FlexStopTime {
	if flex == (FlexStopTime{}) {
		return nil
	}
	heapCopy := new(FlexStopTime)
	*heapCopy = flex
	return heapCopy
}

func parseGtfsTimeToDuration(s string) (time.Duration, bool) {
	hours, rest, ok := strings.Cut(s, ":")
	if !ok {
		return 0, false
	}
	minutes, seconds, ok := strings.Cut(rest, ":")
	if !ok {
		return 0, false
	}
	h, errH := strconv.ParseUint(strings.TrimSpace(hours), 10, 64)
	m, errM := strconv.ParseUint(strings.TrimSpace(minutes), 10, 8)
	sec, errS := strconv.ParseUint(strings.TrimSpace(seconds), 10, 8)
	if errH != nil || errM != nil || errS != nil || m > 59 || sec > 59 {
		return 0, false
	}
	maxSeconds := uint64(math.MaxInt64 / int64(time.Second))
	if h > (maxSeconds-m*60-sec)/3600 {
		return 0, false
	}
	return time.Duration(h*3600+m*60+sec) * time.Second, true
}

// parseOptionalGtfsTime parses an optional HH:MM:SS cell; nil when the cell is
// empty or unparsable.
func parseOptionalGtfsTime(s string) *time.Duration {
	d, ok := parseGtfsTimeToDuration(s)
	if !ok {
		return nil
	}
	return &d
}

func parseBookingRules(csv *csv.File) ([]BookingRule, []warnings.StaticWarning) {
	idColumn := csv.RequiredColumn("booking_rule_id")
	typeColumn := csv.RequiredColumn("booking_type")
	durationMinColumn := csv.OptionalColumn("prior_notice_duration_min")
	durationMaxColumn := csv.OptionalColumn("prior_notice_duration_max")
	lastDayColumn := csv.OptionalColumn("prior_notice_last_day")
	lastTimeColumn := csv.OptionalColumn("prior_notice_last_time")
	startDayColumn := csv.OptionalColumn("prior_notice_start_day")
	startTimeColumn := csv.OptionalColumn("prior_notice_start_time")
	serviceIDColumn := csv.OptionalColumn("prior_notice_service_id")
	messageColumn := csv.OptionalColumn("message")
	pickupMessageColumn := csv.OptionalColumn("pickup_message")
	dropOffMessageColumn := csv.OptionalColumn("drop_off_message")
	phoneNumberColumn := csv.OptionalColumn("phone_number")
	infoUrlColumn := csv.OptionalColumn("info_url")
	bookingUrlColumn := csv.OptionalColumn("booking_url")

	if w := checkForMissingColumns(csv); len(w) > 0 {
		return nil, w
	}

	var w []warnings.StaticWarning
	var rules []BookingRule
	seen := make(map[string]struct{})
	for csv.NextRow() {
		id := idColumn.Read()
		rawType := typeColumn.Read()
		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			w = append(w, warnings.NewStaticWarning(csv, warnings.BookingRuleInvalid{
				BookingRuleID: id,
				Reason:        fmt.Sprintf("missing values %s", missingKeys),
			}))
			continue
		}
		bookingType, ok := parseBookingType(rawType)
		if !ok {
			w = append(w, warnings.NewStaticWarning(csv, warnings.BookingRuleInvalid{
				BookingRuleID: id,
				Reason:        fmt.Sprintf("unparsable booking_type %q", rawType),
			}))
			continue
		}
		if _, duplicate := seen[id]; duplicate {
			w = append(w, warnings.NewStaticWarning(csv, warnings.BookingRuleInvalid{
				BookingRuleID: id,
				Reason:        "duplicate booking_rule_id",
			}))
			continue
		}
		seen[id] = struct{}{}
		rawDurationMin := strings.TrimSpace(durationMinColumn.Read())
		rawDurationMax := strings.TrimSpace(durationMaxColumn.Read())
		durationMin := parseInt32(rawDurationMin)
		durationMax := parseInt32(rawDurationMax)
		if bookingType == BookingType_SameDay {
			var reasons []string
			durationMin, durationMax, reasons = usableSameDayBookingNotice(rawDurationMin, rawDurationMax, durationMin, durationMax)
			for _, reason := range reasons {
				w = append(w, warnings.NewStaticWarning(csv, warnings.BookingRuleInvalid{
					BookingRuleID: id,
					Reason:        reason,
				}))
			}
		}
		rules = append(rules, BookingRule{
			Id:                     id,
			Type:                   bookingType,
			PriorNoticeDurationMin: durationMin,
			PriorNoticeDurationMax: durationMax,
			PriorNoticeLastDay:     parseInt32(lastDayColumn.Read()),
			PriorNoticeLastTime:    parseOptionalGtfsTime(lastTimeColumn.Read()),
			PriorNoticeStartDay:    parseInt32(startDayColumn.Read()),
			PriorNoticeStartTime:   parseOptionalGtfsTime(startTimeColumn.Read()),
			PriorNoticeServiceId:   serviceIDColumn.Read(),
			Message:                messageColumn.Read(),
			PickupMessage:          pickupMessageColumn.Read(),
			DropOffMessage:         dropOffMessageColumn.Read(),
			PhoneNumber:            phoneNumberColumn.Read(),
			InfoUrl:                infoUrlColumn.Read(),
			BookingUrl:             bookingUrlColumn.Read(),
		})
	}
	return rules, w
}

// usableSameDayBookingNotice returns the minute-based booking window without
// its unusable durations, and a reason for each problem found. The rest of the
// rule stays valid: its contact details may be a rider's only way to book.
func usableSameDayBookingNotice(rawMinimum, rawMaximum string, minimum, maximum *int32) (_, _ *int32, reasons []string) {
	if rawMinimum != "" && (minimum == nil || *minimum < 0) {
		minimum = nil
		reasons = append(reasons, "prior_notice_duration_min must be a non-negative integer when provided")
	}
	if rawMaximum != "" && (maximum == nil || *maximum < 0) {
		maximum = nil
		reasons = append(reasons, "prior_notice_duration_max must be a non-negative integer when provided")
	}
	if minimum != nil && maximum != nil && *maximum < *minimum {
		// Either one could be wrong, so neither is usable.
		return nil, nil, []string{"prior_notice_duration_max is less than prior_notice_duration_min"}
	}
	return minimum, maximum, reasons
}

type ShapeRow struct {
	ShapePtLat        float64
	ShapePtLon        float64
	ShapePtSequence   int32
	ShapeDistTraveled *float64
}

func parseShapes(csv *csv.File) []Shape {
	reader, missing := newShapeReader(csv)
	if missing != nil {
		fmt.Println(missing)
		return nil
	}

	shapeIDToRowData := map[string][]ShapeRow{}
	reader.eachRow(func(shapeID string, row ShapeRow) bool {
		shapeIDToRowData[shapeID] = append(shapeIDToRowData[shapeID], row)
		return true
	})

	shapes := make([]Shape, 0, len(shapeIDToRowData))
	for shapeID, rows := range shapeIDToRowData {
		shapes = append(shapes, finishShape(shapeID, rows))
	}

	// Sort the shapes by ID
	sort.Slice(shapes, func(i, j int) bool {
		return shapes[i].ID < shapes[j].ID
	})

	return shapes
}

// shapeReader reads the rows of shapes.txt.
type shapeReader struct {
	file                    *csv.File
	shapeIDColumn           csv.RequiredColumn
	shapePtLatColumn        csv.RequiredColumn
	shapePtLonColumn        csv.RequiredColumn
	shapePtSequenceColumn   csv.RequiredColumn
	shapeDistTraveledColumn csv.OptionalColumn
}

// newShapeReader returns nil and the names of any missing required columns.
func newShapeReader(f *csv.File) (*shapeReader, []string) {
	reader := &shapeReader{
		file:                    f,
		shapeIDColumn:           f.RequiredColumn("shape_id"),
		shapePtLatColumn:        f.RequiredColumn("shape_pt_lat"),
		shapePtLonColumn:        f.RequiredColumn("shape_pt_lon"),
		shapePtSequenceColumn:   f.RequiredColumn("shape_pt_sequence"),
		shapeDistTraveledColumn: f.OptionalColumn("shape_dist_traveled"),
	}
	if missing := f.MissingRequiredColumns(); missing != nil {
		return nil, missing
	}
	return reader, nil
}

// eachRow passes each row that has its required values to accept, in file
// order, until accept returns false.
func (r *shapeReader) eachRow(accept func(shapeID string, row ShapeRow) bool) {
	for r.file.NextRow() {
		shapeID := r.shapeIDColumn.Read()
		rawShapePtLat := r.shapePtLatColumn.Read()
		rawShapePtLon := r.shapePtLonColumn.Read()
		rawShapePtSequence := r.shapePtSequenceColumn.Read()
		shapePtLat := parseFiniteFloat64(rawShapePtLat)
		shapePtLon := parseFiniteFloat64(rawShapePtLon)
		shapePtSequence := parseInt32(rawShapePtSequence)
		shapeDistTraveled := parseFiniteFloat64(r.shapeDistTraveledColumn.Read())

		if missingKeys := r.file.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping shape because of missing keys %s", missingKeys)
			continue
		}
		if shapePtLat == nil || shapePtLon == nil || shapePtSequence == nil {
			log.Printf("Skipping shape point for shape_id %q because shape_pt_lat %q, shape_pt_lon %q or shape_pt_sequence %q is not a number", shapeID, rawShapePtLat, rawShapePtLon, rawShapePtSequence)
			continue
		}

		if math.Abs(*shapePtLat) > 90 || math.Abs(*shapePtLon) > 180 || *shapePtSequence < 0 {
			log.Printf("Skipping shape point for shape_id %q with out-of-range coordinates or sequence %d", shapeID, *shapePtSequence)
			continue
		}

		row := ShapeRow{
			ShapePtLat:        *shapePtLat,
			ShapePtLon:        *shapePtLon,
			ShapePtSequence:   *shapePtSequence,
			ShapeDistTraveled: shapeDistTraveled,
		}
		if !accept(shapeID, row) {
			return
		}
	}
}

// finishShape orders one shape's rows by shape_pt_sequence and keeps the
// first valid point for each sequence.
func finishShape(shapeID string, rows []ShapeRow) Shape {
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].ShapePtSequence < rows[j].ShapePtSequence
	})

	points := make([]ShapePoint, 0, len(rows))
	for i, row := range rows {
		if i > 0 && rows[i-1].ShapePtSequence == row.ShapePtSequence {
			log.Printf("Skipping duplicate shape_pt_sequence %d for shape_id %q", row.ShapePtSequence, shapeID)
			continue
		}
		points = append(points, ShapePoint{
			Latitude:  row.ShapePtLat,
			Longitude: row.ShapePtLon,
			Distance:  row.ShapeDistTraveled,
		})
	}
	return Shape{ID: shapeID, Points: points}
}

func parseFrequencies(
	csv *csv.File,
	tripIDToScheduledTrip map[string]*ScheduledTrip,
) []warnings.StaticWarning {
	tripIDColumn := csv.RequiredColumn("trip_id")
	startTimeColumn := csv.RequiredColumn("start_time")
	endTimeColumn := csv.RequiredColumn("end_time")
	headwaySecsColumn := csv.RequiredColumn("headway_secs")
	exactTimesColumn := csv.OptionalColumn("exact_times")

	if w := checkForMissingColumns(csv); len(w) > 0 {
		return w
	}

	var w []warnings.StaticWarning

	for csv.NextRow() {
		tripID := tripIDColumn.Read()
		startTime := startTimeColumn.Read()
		endTime := endTimeColumn.Read()
		headwaySecs := headwaySecsColumn.Read()
		rawExactTimes := exactTimesColumn.Read()

		if missingKeys := csv.MissingRowKeys(); len(missingKeys) > 0 {
			log.Printf("Skipping frequency because of missing keys %s", missingKeys)
			continue
		}

		scheduledTripOrNil := tripIDToScheduledTrip[tripID]
		if scheduledTripOrNil == nil {
			log.Printf("Skipping frequency because of missing trip %s", tripID)
			continue
		}

		headwaySecsOrNil := parseInt32(headwaySecs)
		if headwaySecsOrNil == nil || *headwaySecsOrNil <= 0 {
			log.Print("Skipping frequency because of invalid headway_secs")
			continue
		}

		startTimeDuration, startTimeDurationOk := parseGtfsTimeToDuration(startTime)
		if !startTimeDurationOk {
			log.Print("Skipping frequency because of invalid start_time")
			continue
		}

		endTimeDuration, endTimeDurationOk := parseGtfsTimeToDuration(endTime)
		if !endTimeDurationOk {
			log.Print("Skipping frequency because of invalid end_time")
			continue
		}

		if startTimeDuration >= endTimeDuration {
			w = append(w, warnings.NewStaticWarning(csv, warnings.FrequencyInvalidWindow{TripID: tripID, StartTime: startTime, EndTime: endTime}))
			continue
		}

		if slices.ContainsFunc(scheduledTripOrNil.Frequencies, func(existing Frequency) bool {
			return startTimeDuration < existing.EndTime && existing.StartTime < endTimeDuration
		}) {
			w = append(w, warnings.NewStaticWarning(csv, warnings.FrequencyOverlappingWindow{
				TripID: tripID, StartTime: startTime, EndTime: endTime,
			}))
			continue
		}

		exactTimes, valid := parseExactTimes(rawExactTimes)
		if !valid {
			w = append(w, warnings.NewStaticWarning(
				csv,
				warnings.FrequencyInvalidExactTimes{
					TripID: tripID,
					Value:  rawExactTimes,
				},
			))
		}

		frequency := Frequency{
			StartTime:  startTimeDuration,
			EndTime:    endTimeDuration,
			Headway:    time.Duration(*headwaySecsOrNil) * time.Second,
			ExactTimes: exactTimes,
		}

		scheduledTripOrNil.Frequencies = append(scheduledTripOrNil.Frequencies, frequency)
	}

	return w
}

func checkForMissingColumns(csv *csv.File) []warnings.StaticWarning {
	missing := csv.MissingRequiredColumns()
	if len(missing) == 0 {
		return nil
	}
	return missingColumnsWarning(csv, missing)
}

func missingColumnsWarning(csv *csv.File, missing []string) []warnings.StaticWarning {
	return []warnings.StaticWarning{
		warnings.NewStaticWarning(csv, warnings.MissingColumns{Columns: missing}),
	}
}
