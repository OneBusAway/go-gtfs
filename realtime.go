package gtfs

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/OneBusAway/go-gtfs/extensions"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

// Realtime contains the parsed content for a single GTFS realtime message.
type Realtime struct {
	CreatedAt time.Time

	// FeedVersion is the optional version of the associated GTFS Schedule feed.
	FeedVersion *string

	// Incrementality is the optional feed header mode. A nil value uses the
	// protocol default, FULL_DATASET. Parsing does not apply patches.
	Incrementality *gtfsrt.FeedHeader_Incrementality

	// Shapes contains added shape payloads in feed order.
	Shapes []*gtfsrt.Shape

	// ShapeEntities includes feed metadata alongside the same payloads as Shapes.
	ShapeEntities []RealtimeShapeEntity

	Trips []Trip

	Vehicles []Vehicle

	// TripModifications holds detour messages and the entity IDs used to refer to them.
	TripModifications []RealtimeTripModification

	Alerts []Alert

	// Stops contains dynamically added stop payloads in feed order.
	Stops []*gtfsrt.Stop

	// PayloadlessDeletions contains IDs of entities with is_deleted set and
	// no supported payload, in feed order. A consumer can use an ID to
	// remove an entity without guessing which payload it carried.
	PayloadlessDeletions []string

	// StopEntities includes feed metadata alongside the same payloads as Stops.
	StopEntities []RealtimeStopEntity
}

// RealtimeShapeEntity preserves metadata for a dynamic shape payload.
type RealtimeShapeEntity struct {
	EntityID  string
	IsDeleted bool
	Shape     *gtfsrt.Shape
}

// RealtimeStopEntity preserves metadata for a dynamic stop payload.
type RealtimeStopEntity struct {
	EntityID  string
	IsDeleted bool
	Stop      *gtfsrt.Stop
}

// RealtimeTripModification is a detour payload and its feed entity metadata.
type RealtimeTripModification struct {
	EntityID     string
	IsDeleted    bool
	Modification *gtfsrt.TripModifications
}

type Trip struct {
	ID              TripID
	StopTimeUpdates []StopTimeUpdate

	// TripProperties is the metadata supplied by TripUpdate.trip_properties.
	// For a duplicated run, ID identifies the static template and these
	// properties identify the new run.
	TripProperties *gtfsrt.TripUpdate_TripProperties

	Vehicle *Vehicle

	Delay *time.Duration

	// Timestamp is TripUpdate.timestamp, when the feed supplies it.
	Timestamp *time.Time

	// EntityIndex is the position, within the feed message, of the trip
	// update entity this trip was parsed from. Trips are returned sorted by
	// ID, so this is the only record of the feed's own order. It is zero for
	// trips not parsed from a trip update (see IsEntityInMessage).
	EntityIndex int

	// EntityID and IsDeleted describe the trip update's feed entity when
	// PreserveSourceEntityMetadata is enabled. Inferred trips leave both unset.
	EntityID          string
	IsDeleted         bool
	IsEntityInMessage bool
}

func (trip *Trip) GetVehicle() Vehicle {
	if trip != nil && trip.Vehicle != nil {
		return *trip.Vehicle
	}
	return Vehicle{}
}

type TripScheduleRelationship = gtfsrt.TripDescriptor_ScheduleRelationship

// ModifiedTripSelector identifies an affected trip in a realtime detour.
type ModifiedTripSelector struct {
	ModificationsID string
	AffectedTripID  string
}

type TripID struct {
	ID          string
	RouteID     string
	DirectionID DirectionID

	HasStartTime bool
	StartTime    time.Duration

	HasStartDate bool
	StartDate    time.Time

	ScheduleRelationship TripScheduleRelationship

	// ModifiedTrip identifies a trip when the descriptor uses a detour
	// selector in place of trip_id and its other usual identity fields.
	ModifiedTrip ModifiedTripSelector
}

// Define ordering on trip ids for test consistency
func (t1 TripID) Less(t2 TripID) bool {
	if t1.ID != t2.ID {
		return t1.ID < t2.ID
	}
	if t1.RouteID != t2.RouteID {
		return t1.RouteID < t2.RouteID
	}
	if t1.DirectionID != t2.DirectionID {
		return t1.DirectionID < t2.DirectionID
	}
	if t1.HasStartTime != t2.HasStartTime {
		return !t1.HasStartTime && t2.HasStartTime
	}
	if t1.HasStartTime && t1.StartTime != t2.StartTime {
		return t1.StartTime < t2.StartTime
	}
	if t1.HasStartDate != t2.HasStartDate {
		return !t1.HasStartDate && t2.HasStartDate
	}
	if t1.HasStartDate && !t1.StartDate.Equal(t2.StartDate) {
		return t1.StartDate.Before(t2.StartDate)
	}
	if t1.ScheduleRelationship != t2.ScheduleRelationship {
		return t1.ScheduleRelationship < t2.ScheduleRelationship
	}
	if t1.ModifiedTrip.ModificationsID != t2.ModifiedTrip.ModificationsID {
		return t1.ModifiedTrip.ModificationsID < t2.ModifiedTrip.ModificationsID
	}
	return t1.ModifiedTrip.AffectedTripID < t2.ModifiedTrip.AffectedTripID
}

type StopTimeUpdateScheduleRelationship = gtfsrt.TripUpdate_StopTimeUpdate_ScheduleRelationship

// TODO: shouldn't this just be StopTime?
type StopTimeUpdate struct {
	StopSequence         *uint32
	StopID               *string
	Arrival              *StopTimeEvent
	Departure            *StopTimeEvent
	NyctTrack            *string
	AssignedStopID       *string
	ScheduleRelationship StopTimeUpdateScheduleRelationship

	// StopTimeProperties contains the optional real-time platform, headsign,
	// pickup and drop-off overrides for this visit.
	StopTimeProperties *gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties

	// DepartureOccupancyStatus is the predicted occupancy just after leaving
	// this stop, including when the feed supplies it without a time prediction.
	DepartureOccupancyStatus *OccupancyStatus
}

func (stopTimeUpdate *StopTimeUpdate) GetArrival() StopTimeEvent {
	if stopTimeUpdate != nil && stopTimeUpdate.Arrival != nil {
		return *stopTimeUpdate.Arrival
	}
	return StopTimeEvent{}
}

func (stopTimeUpdate *StopTimeUpdate) GetDeparture() StopTimeEvent {
	if stopTimeUpdate != nil && stopTimeUpdate.Departure != nil {
		return *stopTimeUpdate.Departure
	}
	return StopTimeEvent{}
}

type StopTimeEvent struct {
	Time *time.Time
	// ScheduledTime is the schedule supplied for this stop event by the realtime feed.
	ScheduledTime *time.Time
	Delay         *time.Duration
	Uncertainty   *int32
}

type VehicleID struct {
	ID           string
	Label        string
	LicensePlate string
}

// vehicleIdentity uses the stable GTFS vehicle ID when the entity has one.
func vehicleIdentity(id VehicleID) VehicleID {
	if id.ID != "" {
		return VehicleID{ID: id.ID}
	}
	return id
}

// Less orders vehicle ids by ID, then Label, then LicensePlate.
func (v1 VehicleID) Less(v2 VehicleID) bool {
	if v1.ID != v2.ID {
		return v1.ID < v2.ID
	}
	if v1.Label != v2.Label {
		return v1.Label < v2.Label
	}
	return v1.LicensePlate < v2.LicensePlate
}

type Position struct {
	// Degrees North, in the WGS-84 coordinate system.
	Latitude *float32
	// Degrees East, in the WGS-84 coordinate system.
	Longitude *float32
	// Bearing, in degrees, clockwise from North, i.e., 0 is North and 90 is East.
	// This can be the compass bearing, or the direction towards the next stop
	// or intermediate location.
	// This should not be direction deduced from the sequence of previous
	// positions, which can be computed from previous data.
	Bearing *float32
	// Odometer value, in meters.
	Odometer *float64
	// Momentary speed measured by the vehicle, in meters per second.
	Speed *float32
}

type CurrentStatus = gtfsrt.VehiclePosition_VehicleStopStatus
type CongestionLevel = gtfsrt.VehiclePosition_CongestionLevel
type OccupancyStatus = gtfsrt.VehiclePosition_OccupancyStatus
type WheelchairAccessible = gtfsrt.VehicleDescriptor_WheelchairAccessible

type Vehicle struct {
	ID *VehicleID

	// WheelchairAccessible is the optional realtime accessibility override.
	// A position's value takes precedence over a trip update, except that
	// NO_VALUE yields to a supplied trip update value.
	WheelchairAccessible *WheelchairAccessible

	Trip *Trip

	Position *Position

	CurrentStopSequence *uint32

	StopID *string

	CurrentStatus *CurrentStatus

	Timestamp *time.Time

	CongestionLevel CongestionLevel

	OccupancyStatus *OccupancyStatus

	OccupancyPercentage *uint32

	// MultiCarriageDetails lists carriages in the order reported by the feed.
	MultiCarriageDetails []*gtfsrt.VehiclePosition_CarriageDetails

	// EntityID and IsDeleted describe the vehicle position's feed entity when
	// PreserveSourceEntityMetadata is enabled. Inferred vehicles leave both unset.
	EntityID          string
	IsDeleted         bool
	IsEntityInMessage bool
}

// EffectiveWheelchairAccessibility applies the vehicle's realtime override
// to the scheduled trip's accessibility. An absent vehicle, omitted override,
// or explicit NO_VALUE keeps the scheduled value. UNKNOWN explicitly clears it.
func (vehicle *Vehicle) EffectiveWheelchairAccessibility(scheduled WheelchairBoarding) WheelchairBoarding {
	if vehicle == nil || vehicle.WheelchairAccessible == nil {
		return scheduled
	}
	switch *vehicle.WheelchairAccessible {
	case gtfsrt.VehicleDescriptor_NO_VALUE:
		return scheduled
	case gtfsrt.VehicleDescriptor_WHEELCHAIR_ACCESSIBLE:
		return WheelchairBoarding_Possible
	case gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE:
		return WheelchairBoarding_NotPossible
	default:
		return WheelchairBoarding_NotSpecified
	}
}

func (vehicle *Vehicle) GetID() VehicleID {
	if vehicle != nil && vehicle.ID != nil {
		return *vehicle.ID
	}
	return VehicleID{}
}
func (vehicle *Vehicle) GetTrip() Trip {
	if vehicle != nil && vehicle.Trip != nil {
		return *vehicle.Trip
	}
	return Trip{}
}

type Alert struct {
	ID     string
	Cause  AlertCause
	Effect AlertEffect

	// SeverityLevel is nil when the feed omits severity.
	SeverityLevel *gtfsrt.Alert_SeverityLevel
	// CauseDetail and EffectDetail give localized explanations of the codes.
	CauseDetail  []AlertText
	EffectDetail []AlertText

	ActivePeriods []AlertActivePeriod
	// CommunicationPeriods describes when the alert should be displayed.
	CommunicationPeriods []AlertActivePeriod
	// ImpactPeriods describes when service is affected.
	ImpactPeriods    []AlertActivePeriod
	InformedEntities []AlertInformedEntity
	Header           []AlertText
	Description      []AlertText
	URL              []AlertText

	// Images and ImageAlternativeText keep localized alert media in feed order.
	Images               []AlertImage
	ImageAlternativeText []AlertText

	// IsDeleted is set when the feed entity carrying this alert has
	// is_deleted = true, so consumers can drop an alert they kept from an
	// earlier feed. Deleted entities with no supported payload are reported
	// by ID in Realtime.PayloadlessDeletions.
	IsDeleted bool
	// HasEffect is set when the feed includes the effect field, even when
	// its value is UNKNOWN_EFFECT. A missing field also reads as
	// UNKNOWN_EFFECT in Effect (the proto default), so this is the only way
	// to tell the two apart.
	HasEffect bool

	// TTSHeader and TTSDescription contain the spoken variants, in feed order.
	TTSHeader      []AlertText
	TTSDescription []AlertText
}

// ActiveAt reports whether the alert should be displayed at the given time.
// It uses valid communication periods and falls back to legacy active
// periods. An alert with no supplied display windows may be displayed at any
// time. Invalid windows do not match. Starts are inclusive and ends exclusive.
func (alert Alert) ActiveAt(at time.Time) bool {
	if alert.IsDeleted {
		return false
	}
	periods := alert.CommunicationPeriods
	hasValidPeriod := slices.ContainsFunc(periods, func(period AlertActivePeriod) bool { return !period.Invalid })
	if !hasValidPeriod && len(alert.ActivePeriods) > 0 {
		periods = alert.ActivePeriods
	}
	if len(periods) == 0 {
		return true
	}
	for _, period := range periods {
		if !period.Invalid && (period.StartsAt == nil || !at.Before(*period.StartsAt)) &&
			(period.EndsAt == nil || at.Before(*period.EndsAt)) {
			return true
		}
	}
	return false
}

type AlertCause = gtfsrt.Alert_Cause

const (
	UnknownCause     AlertCause = gtfsrt.Alert_UNKNOWN_CAUSE
	OtherCause       AlertCause = gtfsrt.Alert_OTHER_CAUSE
	TechnicalProblem AlertCause = gtfsrt.Alert_TECHNICAL_PROBLEM
	Strike           AlertCause = gtfsrt.Alert_STRIKE
	Demonstration    AlertCause = gtfsrt.Alert_DEMONSTRATION
	Accident         AlertCause = gtfsrt.Alert_ACCIDENT
	Holiday          AlertCause = gtfsrt.Alert_HOLIDAY
	Weather          AlertCause = gtfsrt.Alert_WEATHER
	Maintenance      AlertCause = gtfsrt.Alert_MAINTENANCE
	Construction     AlertCause = gtfsrt.Alert_CONSTRUCTION
	PoliceActivity   AlertCause = gtfsrt.Alert_POLICE_ACTIVITY
	MedicalEmergency AlertCause = gtfsrt.Alert_MEDICAL_EMERGENCY
)

type AlertEffect = gtfsrt.Alert_Effect

const (
	UnknownEffect      AlertEffect = gtfsrt.Alert_UNKNOWN_EFFECT
	NoService          AlertEffect = gtfsrt.Alert_NO_SERVICE
	ReducedService     AlertEffect = gtfsrt.Alert_REDUCED_SERVICE
	SignificantDelays  AlertEffect = gtfsrt.Alert_SIGNIFICANT_DELAYS
	Detour             AlertEffect = gtfsrt.Alert_DETOUR
	AdditionalService  AlertEffect = gtfsrt.Alert_ADDITIONAL_SERVICE
	ModifiedService    AlertEffect = gtfsrt.Alert_MODIFIED_SERVICE
	OtherEffect        AlertEffect = gtfsrt.Alert_OTHER_EFFECT
	StopMoved          AlertEffect = gtfsrt.Alert_STOP_MOVED
	NoEffect           AlertEffect = gtfsrt.Alert_NO_EFFECT
	AccessibilityIssue AlertEffect = gtfsrt.Alert_ACCESSIBILITY_ISSUE
)

type AlertActivePeriod struct {
	StartsAt *time.Time
	EndsAt   *time.Time
	// Invalid marks a malformed wire interval. Any usable boundary is
	// retained for inspection, but the period cannot match a display time.
	Invalid bool
}

type AlertInformedEntity struct {
	AgencyID *string
	RouteID  *string
	// If RouteType isn't set, this will be RouteType_Unknown.
	RouteType   RouteType
	DirectionID DirectionID
	TripID      *TripID
	StopID      *string
}

// AlertImage is one localized image supplied by an alert.
type AlertImage struct {
	URL       string
	MediaType string
	Language  string
}

type AlertText struct {
	Text     string
	Language string
}

// SelectAlertText selects the first case-insensitive language match, using
// preferences in order. Each preference tries the whole tag, then less
// specific forms such as fr for fr-CA. Pass the feed's default language last.
// If none match, an untagged translation takes priority over the first
// available translation. An empty list has no result.
func SelectAlertText(texts []AlertText, preferences ...string) (AlertText, bool) {
	return selectAlertTranslation(texts, preferences, func(text AlertText) string {
		return text.Language
	})
}

// SelectAlertImage applies the same language preferences and fallbacks as
// SelectAlertText to an alert's localized images. An empty list has no result.
func SelectAlertImage(images []AlertImage, preferences ...string) (AlertImage, bool) {
	return selectAlertTranslation(images, preferences, func(image AlertImage) string {
		return image.Language
	})
}

func selectAlertTranslation[T any](choices []T, preferences []string, language func(T) string) (T, bool) {
	for _, preference := range preferences {
		for tag := range languageTagFallbacks(preference) {
			for _, choice := range choices {
				if strings.EqualFold(tag, language(choice)) {
					return choice, true
				}
			}
		}
	}
	for _, choice := range choices {
		if language(choice) == "" {
			return choice, true
		}
	}
	if len(choices) == 0 {
		var zero T
		return zero, false
	}
	return choices[0], true
}

type ParseRealtimeOptions struct {
	// The timezone to interpret date field.
	//
	// It can be nil, in which case UTC will used.
	Timezone *time.Location

	// PreserveSourceEntityMetadata populates EntityID and IsDeleted on
	// accepted trip updates and vehicle positions. It does not apply patches.
	PreserveSourceEntityMetadata bool

	// The GTFS Realtime extension to use when parsing.
	//
	// This can be nil, in which case no extension is used.
	Extension extensions.Extension
}

// perMessageExtension is implemented by extensions that keep state while
// parsing a message and so need a fresh instance for each one.
type perMessageExtension interface {
	ForMessage() extensions.Extension
}

func (opts *ParseRealtimeOptions) timezoneOrUTC() *time.Location {
	if opts != nil && opts.Timezone != nil {
		return opts.Timezone
	}
	return time.UTC
}

// realtimeTripKey retains the descriptor while distinguishing duplicate runs.
type realtimeTripKey struct {
	descriptor TripID
	tripID     string
	startDate  string
	startTime  string
}

func tripKey(trip Trip) realtimeTripKey {
	key := realtimeTripKey{descriptor: trip.ID}
	if trip.ID.ScheduleRelationship == gtfsrt.TripDescriptor_DUPLICATED {
		key.tripID = trip.TripProperties.GetTripId()
		key.startDate = trip.TripProperties.GetStartDate()
		key.startTime = trip.TripProperties.GetStartTime()
	}
	return key
}

// duplicateRunMatch distinguishes one known run from several candidates.
type duplicateRunMatch struct {
	key       realtimeTripKey
	ambiguous bool
}

func (match duplicateRunMatch) with(key realtimeTripKey) duplicateRunMatch {
	if match.key == (realtimeTripKey{}) {
		return duplicateRunMatch{key: key}
	}
	match.ambiguous = match.ambiguous || match.key != key
	return match
}

type duplicateRuns struct {
	descriptor duplicateRunMatch
	byVehicle  map[string]duplicateRunMatch
}

type duplicateRunReport struct {
	entityIndex int
	vehicleID   string
}

type duplicateRunIndex struct {
	reports    map[realtimeTripKey]duplicateRunReport
	byTemplate map[TripID]*duplicateRuns
	byRunID    map[string][]realtimeTripKey
}

// indexDuplicateRuns resolves only the final report for each run, regardless
// of whether positions occur before or after it in the message.
func indexDuplicateRuns(entities []*gtfsrt.FeedEntity, skip []bool, opts *ParseRealtimeOptions) duplicateRunIndex {
	var index duplicateRunIndex
	for i, entity := range entities {
		update := entity.GetTripUpdate()
		descriptor, properties := update.GetTrip(), update.GetTripProperties()
		if skip[i] || descriptor.GetScheduleRelationship() != gtfsrt.TripDescriptor_DUPLICATED || properties == nil {
			continue
		}

		id := parseTripDescriptor(descriptor, opts)
		key := tripKey(Trip{ID: id, TripProperties: properties})
		if key == (realtimeTripKey{descriptor: id}) {
			continue
		}
		if index.reports == nil {
			index.reports = make(map[realtimeTripKey]duplicateRunReport)
		}
		index.reports[key] = duplicateRunReport{entityIndex: i, vehicleID: update.GetVehicle().GetId()}
	}
	if len(index.reports) == 0 {
		return index
	}
	index.byTemplate = make(map[TripID]*duplicateRuns)
	index.byRunID = make(map[string][]realtimeTripKey)
	for key, report := range index.reports {
		if key.tripID != "" {
			index.byRunID[key.tripID] = append(index.byRunID[key.tripID], key)
		}
		entry := index.byTemplate[key.descriptor]
		if entry == nil {
			entry = &duplicateRuns{}
			index.byTemplate[key.descriptor] = entry
		}
		entry.descriptor = entry.descriptor.with(key)
		if report.vehicleID != "" {
			if entry.byVehicle == nil {
				entry.byVehicle = make(map[string]duplicateRunMatch)
			}
			entry.byVehicle[report.vehicleID] = entry.byVehicle[report.vehicleID].with(key)
		}
	}
	return index
}

func (index duplicateRunIndex) matchingRun(descriptor TripID) duplicateRunMatch {
	var match duplicateRunMatch
	for _, key := range index.byRunID[descriptor.ID] {
		if descriptor.HasStartDate && key.startDate != descriptor.StartDate.Format("20060102") {
			continue
		}
		if descriptor.HasStartTime {
			valid, start := parseStartTime(&key.startTime)
			if !valid || start != descriptor.StartTime {
				continue
			}
		}
		match = match.with(key)
	}
	return match
}

func (index duplicateRunIndex) positionTripKey(descriptor TripID, vehicle *Vehicle) realtimeTripKey {
	standalone := realtimeTripKey{descriptor: descriptor}
	if descriptor.ScheduleRelationship != gtfsrt.TripDescriptor_DUPLICATED {
		return standalone
	}

	// GTFS-Realtime positions name the run. For feeds that still name the
	// template, prefer a reported vehicle assignment, then a sole run.
	if len(index.byRunID[descriptor.ID]) > 0 {
		if match := index.matchingRun(descriptor); !match.ambiguous && match.key != (realtimeTripKey{}) {
			return match.key
		}
		return standalone
	}
	runs := index.byTemplate[descriptor]
	if runs == nil {
		return standalone
	}
	if vehicle.ID != nil {
		if match, named := runs.byVehicle[vehicle.ID.ID]; named && !match.ambiguous {
			return match.key
		}
	}
	if !runs.descriptor.ambiguous {
		return runs.descriptor.key
	}
	return standalone
}

func (index duplicateRunIndex) containsAlertTrip(descriptor TripID) bool {
	return descriptor.ScheduleRelationship == gtfsrt.TripDescriptor_DUPLICATED &&
		(index.byTemplate[descriptor] != nil || index.matchingRun(descriptor).key != (realtimeTripKey{}))
}

// tripReport holds what one trip descriptor says about a run besides its trip
// ID, start date and start time.
type tripReport struct {
	routeID     string
	directionID DirectionID
	// relationship is nil when a position or an alert leaves it out.
	relationship *gtfsrt.TripDescriptor_ScheduleRelationship
}

func newTripReport(trip *gtfsrt.TripDescriptor, isTripUpdate bool) tripReport {
	report := tripReport{
		routeID:      trip.GetRouteId(),
		directionID:  parseDirectionID_GTFSRealtime(trip.DirectionId),
		relationship: trip.ScheduleRelationship,
	}
	if isTripUpdate {
		// A trip update without a relationship is for the scheduled trip.
		report.relationship = trip.GetScheduleRelationship().Enum()
	}
	return report
}

// contradicts reports whether both reports supply a field and disagree on it.
func (r tripReport) contradicts(other tripReport) bool {
	return (r.routeID != "" && other.routeID != "" && r.routeID != other.routeID) ||
		(r.directionID != DirectionID_Unspecified && other.directionID != DirectionID_Unspecified && r.directionID != other.directionID) ||
		(r.relationship != nil && other.relationship != nil && *r.relationship != *other.relationship)
}

// fillTripDescriptors completes trip descriptors that leave out the route,
// direction or schedule relationship another descriptor for the same run
// supplies, so that both resolve to one trip. LIRR, for example, sends these
// with its trip updates but only a trip ID and start date with its positions.
//
// Descriptors are for the same run when their trip ID, start date and start
// time agree and nothing else they supply conflicts. A field stays blank when
// the other descriptors disagree on it. A trip update never takes a schedule
// relationship from another entity. Duplicated runs are linked separately.
func fillTripDescriptors(entities []*gtfsrt.FeedEntity, skip []bool, opts *ParseRealtimeOptions) {
	forEach := func(fn func(trip *gtfsrt.TripDescriptor, isTripUpdate bool)) {
		for i, entity := range entities {
			if !skip[i] {
				forEachIdentifiedTrip(entity, fn)
			}
		}
	}

	// Most feeds describe every run the same way, so find the trip IDs that
	// need work before parsing any start dates and times.
	first := make(map[string]*gtfsrt.TripDescriptor)
	var differing map[string]bool
	forEach(func(trip *gtfsrt.TripDescriptor, _ bool) {
		other := first[trip.GetTripId()]
		if other == nil {
			first[trip.GetTripId()] = trip
		} else if trip.GetRouteId() != other.GetRouteId() ||
			parseDirectionID_GTFSRealtime(trip.DirectionId) != parseDirectionID_GTFSRealtime(other.DirectionId) ||
			trip.GetScheduleRelationship() != other.GetScheduleRelationship() {
			if differing == nil {
				differing = make(map[string]bool)
			}
			differing[trip.GetTripId()] = true
		}
	})
	if len(differing) == 0 {
		return
	}

	runKey := func(trip *gtfsrt.TripDescriptor) TripID {
		id := parseTripDescriptor(trip, opts)
		id.RouteID, id.DirectionID = "", DirectionID_Unspecified
		id.ScheduleRelationship = gtfsrt.TripDescriptor_SCHEDULED
		return id
	}
	reports := make(map[TripID][]tripReport)
	forEach(func(trip *gtfsrt.TripDescriptor, isTripUpdate bool) {
		if differing[trip.GetTripId()] {
			key := runKey(trip)
			reports[key] = append(reports[key], newTripReport(trip, isTripUpdate))
		}
	})
	forEach(func(trip *gtfsrt.TripDescriptor, isTripUpdate bool) {
		if differing[trip.GetTripId()] {
			fillTripDescriptor(trip, newTripReport(trip, isTripUpdate), reports[runKey(trip)])
		}
	})
}

// fillTripDescriptor sets the fields own leaves blank on trip, its descriptor,
// from the reports for the same run that do not contradict it.
func fillTripDescriptor(trip *gtfsrt.TripDescriptor, own tripReport, reports []tripReport) {
	if own.relationship == nil {
		relationship, agreed := (*gtfsrt.TripDescriptor_ScheduleRelationship)(nil), true
		for _, other := range reports {
			if other.relationship == nil || own.contradicts(other) {
				continue
			}
			if relationship == nil {
				relationship = other.relationship
			}
			agreed = agreed && *relationship == *other.relationship
		}
		if relationship == nil || !agreed {
			relationship = gtfsrt.TripDescriptor_SCHEDULED.Enum()
		}
		own.relationship = relationship
		trip.ScheduleRelationship = relationship.Enum()
	}

	routes, directions := make(map[string]bool), make(map[DirectionID]bool)
	for _, other := range reports {
		if own.contradicts(other) {
			continue
		}
		if other.routeID != "" {
			routes[other.routeID] = true
		}
		if other.directionID != DirectionID_Unspecified {
			directions[other.directionID] = true
		}
	}
	if own.routeID == "" && len(routes) == 1 {
		for route := range routes {
			trip.RouteId = proto.String(route)
		}
	}
	if own.directionID == DirectionID_Unspecified && len(directions) == 1 {
		trip.DirectionId = proto.Uint32(0)
		if directions[DirectionID_True] {
			trip.DirectionId = proto.Uint32(1)
		}
	}
}

// forEachIdentifiedTrip calls fn for each trip descriptor on an entity (trip
// update, vehicle position, or alert informed entity) that names its run by
// trip_id. A duplicated run's descriptor names the trip it was copied from.
func forEachIdentifiedTrip(entity *gtfsrt.FeedEntity, fn func(trip *gtfsrt.TripDescriptor, isTripUpdate bool)) {
	check := func(trip *gtfsrt.TripDescriptor, isTripUpdate bool) {
		if trip.GetTripId() != "" && trip.GetModifiedTrip() == nil &&
			trip.GetScheduleRelationship() != gtfsrt.TripDescriptor_DUPLICATED {
			fn(trip, isTripUpdate)
		}
	}
	if entity.GetTripUpdate() != nil {
		check(entity.GetTripUpdate().GetTrip(), true)
	} else if entity.GetVehicle() != nil {
		check(entity.GetVehicle().GetTrip(), false)
	} else if entity.GetAlert() != nil {
		for _, informed := range entity.GetAlert().GetInformedEntity() {
			check(informed.GetTrip(), false)
		}
	}
}

// skipOlderTripUpdates resolves competing measurements for the same run before
// either report contributes a vehicle assignment or an arrival prediction.
func skipOlderTripUpdates(entities []*gtfsrt.FeedEntity, skip []bool, opts *ParseRealtimeOptions) {
	var newest map[realtimeTripKey]uint64
	for i, entity := range entities {
		if key, stamp, ok := timestampedTripKey(entity, opts); !skip[i] && ok {
			if newest == nil {
				newest = make(map[realtimeTripKey]uint64)
			}
			newest[key] = max(newest[key], stamp)
		}
	}
	if len(newest) == 0 {
		return
	}
	for i, entity := range entities {
		if key, stamp, ok := timestampedTripKey(entity, opts); !skip[i] && ok && stamp < newest[key] {
			skip[i] = true
		}
	}
}

func timestampedTripKey(entity *gtfsrt.FeedEntity, opts *ParseRealtimeOptions) (realtimeTripKey, uint64, bool) {
	update := entity.GetTripUpdate()
	if update == nil || update.Trip == nil || update.Timestamp == nil || *update.Timestamp > lastSecondOfYear9999 {
		return realtimeTripKey{}, 0, false
	}
	id := parseTripDescriptor(update.Trip, opts)
	if !tripIDUniquelyIdentifiesTrip(&id) || (id.ScheduleRelationship == gtfsrt.TripDescriptor_DUPLICATED && update.GetTripProperties().GetTripId() == "") {
		return realtimeTripKey{}, 0, false
	}
	return tripKey(Trip{ID: id, TripProperties: update.TripProperties}), *update.Timestamp, true
}

// skipOlderVehiclePositions drops positions superseded by another report
// for the same vehicle in this feed before trips and vehicles are linked.
// Their descriptors still fill in what the newest report leaves blank.
// A report without a timestamp counts as the oldest: some feeds list a vehicle
// again for its next trip, at (0, 0) and with no timestamp. Timestamp ties
// retain feed order.
func skipOlderVehiclePositions(entities []*gtfsrt.FeedEntity, skip []bool) {
	// The first of the newest reports for each vehicle. Filling in that one
	// lets mergeVehicle prefer what the others tied with it supply.
	newest := make(map[VehicleID]*gtfsrt.VehiclePosition)
	for i, entity := range entities {
		if id, timestamp, ok := timestampedVehicleID(entity); !skip[i] && ok {
			if kept := newest[id]; kept == nil || timestamp > kept.GetTimestamp() {
				newest[id] = entity.GetVehicle()
			}
		}
	}
	type supersededPosition struct{ older, kept *gtfsrt.VehiclePosition }
	var superseded []supersededPosition
	for i, entity := range entities {
		if id, timestamp, ok := timestampedVehicleID(entity); !skip[i] && ok && timestamp < newest[id].GetTimestamp() {
			skip[i] = true
			superseded = append(superseded, supersededPosition{older: entity.GetVehicle(), kept: newest[id]})
		}
	}
	// From the most recent back, so a blank gets the latest value reported.
	slices.SortStableFunc(superseded, func(a, b supersededPosition) int {
		return cmp.Compare(a.older.GetTimestamp(), b.older.GetTimestamp())
	})
	for _, position := range slices.Backward(superseded) {
		fillVehicleDescriptor(position.kept.GetVehicle(), position.older.GetVehicle())
	}
}

// fillVehicleDescriptor copies into kept the fields it leaves blank and older
// supplies. The two describe the same vehicle, so the ID is left alone.
func fillVehicleDescriptor(kept, older *gtfsrt.VehicleDescriptor) {
	if kept.GetLabel() == "" {
		kept.Label = older.Label
	}
	if kept.GetLicensePlate() == "" {
		kept.LicensePlate = older.LicensePlate
	}
	kept.WheelchairAccessible = preferWheelchairAccessibility(kept.WheelchairAccessible, older.WheelchairAccessible)
}

// timestampedVehicleID returns the vehicle a position is for and the position's
// timestamp, or 0 if it has none.
func timestampedVehicleID(entity *gtfsrt.FeedEntity) (VehicleID, uint64, bool) {
	position := entity.GetVehicle()
	if position == nil || position.GetTimestamp() > lastSecondOfYear9999 {
		return VehicleID{}, 0, false
	}
	id := parseVehicleDescriptor(position.GetVehicle())
	if id == nil {
		return VehicleID{}, 0, false
	}
	return vehicleIdentity(*id), position.GetTimestamp(), true
}

func ParseRealtime(content []byte, opts *ParseRealtimeOptions) (*Realtime, error) {
	var localOpts ParseRealtimeOptions
	if opts != nil {
		localOpts = *opts
	}
	if localOpts.Extension == nil {
		localOpts.Extension = extensions.NoExtension()
	}
	if extension, ok := localOpts.Extension.(perMessageExtension); ok {
		localOpts.Extension = extension.ForMessage()
	}
	opts = &localOpts
	feedMessage := &gtfsrt.FeedMessage{}
	if err := proto.Unmarshal(content, feedMessage); err != nil {
		return nil, fmt.Errorf("failed to parse input as a GTFS Realtime message: %w", err)
	}
	header := feedMessage.GetHeader()
	result := Realtime{FeedVersion: header.FeedVersion, Incrementality: header.Incrementality}
	if timestamp := convertOptionalTimestamp(header.Timestamp, opts.timezoneOrUTC()); timestamp != nil {
		result.CreatedAt = *timestamp
	}

	entities, entityIndexes := splitEntities(feedMessage.GetEntity())
	shouldSkip := make([]bool, len(entities))
	for i, entity := range entities {
		if tripUpdate := entity.GetTripUpdate(); tripUpdate != nil {
			r := opts.Extension.UpdateTrip(tripUpdate, feedMessage.GetHeader().GetTimestamp())
			shouldSkip[i] = r.ShouldSkip
		} else if vehiclePosition := entity.GetVehicle(); vehiclePosition != nil {
			opts.Extension.UpdateVehicle(vehiclePosition)
		} else if alert := entity.Alert; alert != nil {
			shouldSkip[i] = opts.Extension.UpdateAlert(entity.Id, alert)
		} else if payload := entity.GetShape(); payload != nil {
			result.Shapes = append(result.Shapes, payload)
			result.ShapeEntities = append(result.ShapeEntities, RealtimeShapeEntity{EntityID: entity.GetId(), IsDeleted: entity.GetIsDeleted(), Shape: payload})
		}
	}

	skipOlderVehiclePositions(entities, shouldSkip)
	// Before skipping older trip updates, which are matched by descriptor.
	fillTripDescriptors(entities, shouldSkip, opts)
	skipOlderTripUpdates(entities, shouldSkip, opts)
	duplicateRuns := indexDuplicateRuns(entities, shouldSkip, opts)
	tripsById := map[realtimeTripKey]*Trip{}
	vehiclesByID := map[VehicleID]*Vehicle{}
	tripIDToVehicleID := map[realtimeTripKey]VehicleID{}
	vehicleIDToTripID := map[VehicleID]realtimeTripKey{}
	// Links set by a vehicle position, which a trip update must not replace.
	tripHasPosition := map[realtimeTripKey]bool{}
	vehicleHasPositionTrip := map[VehicleID]bool{}
	// Vehicles with no vehicle descriptor can't be keyed by ID, so they are
	// kept as pointers and linked to their trip through tripIDToVehicleWithNoID.
	vehiclesWithNoID := []*Vehicle{}
	tripIDToVehicleWithNoID := map[realtimeTripKey]*Vehicle{}
	for i, entity := range entities {
		if shouldSkip[i] {
			continue
		}
		var trip *Trip
		var vehicle *Vehicle
		var alert *Alert
		var alertTrips []Trip
		var ok bool

		if modification := entity.GetTripModifications(); modification != nil {
			result.TripModifications = append(result.TripModifications, RealtimeTripModification{
				EntityID:     entity.GetId(),
				IsDeleted:    entity.GetIsDeleted(),
				Modification: modification,
			})
			continue
		}
		if tripUpdate := entity.TripUpdate; tripUpdate != nil {
			trip, vehicle, ok = parseTripUpdate(tripUpdate, opts)
			if trip != nil {
				trip.EntityIndex = entityIndexes[i]
				if opts.PreserveSourceEntityMetadata {
					trip.EntityID = entity.GetId()
					trip.IsDeleted = entity.GetIsDeleted()
				}
			}
		} else if vehiclePosition := entity.Vehicle; vehiclePosition != nil {
			trip, vehicle = parseVehicle(vehiclePosition, opts)
			if opts.PreserveSourceEntityMetadata {
				vehicle.EntityID = entity.GetId()
				vehicle.IsDeleted = entity.GetIsDeleted()
			}
			ok = true
		} else if entityAlert := entity.Alert; entityAlert != nil {
			alert, alertTrips = parseAlert(entity.GetId(), entityAlert, opts)
			alert.IsDeleted = entity.GetIsDeleted()
			ok = true
		} else if payload := entity.GetStop(); payload != nil {
			result.Stops = append(result.Stops, payload)
			result.StopEntities = append(result.StopEntities, RealtimeStopEntity{EntityID: entity.GetId(), IsDeleted: entity.GetIsDeleted(), Stop: payload})
			continue
		} else {
			if entity.GetIsDeleted() && entity.GetId() != "" &&
				entity.GetShape() == nil && entity.GetTripModifications() == nil {
				result.PayloadlessDeletions = append(result.PayloadlessDeletions, entity.GetId())
			}
			continue
		}

		if !ok {
			continue
		}

		if alert != nil {
			result.Alerts = append(result.Alerts, *alert)
			for _, trip := range alertTrips {
				// The alert keeps the template descriptor. A known duplicate
				// run already represents it in Trips.
				if duplicateRuns.containsAlertTrip(trip.ID) {
					continue
				}
				key := tripKey(trip)
				if _, ok := tripsById[key]; !ok {
					tripsById[key] = &Trip{}
				}
				mergeTrip(tripsById[key], trip)
			}
		}
		var key realtimeTripKey
		if trip != nil {
			key = tripKey(*trip)
			if trip.IsEntityInMessage {
				if report, duplicated := duplicateRuns.reports[key]; duplicated && report.entityIndex != i {
					continue
				}
			} else {
				key = duplicateRuns.positionTripKey(trip.ID, vehicle)
				trip.ID = key.descriptor
			}
			if _, ok := tripsById[key]; !ok {
				tripsById[key] = &Trip{}
			}
			mergeTrip(tripsById[key], *trip)
		}
		var vehicleKey VehicleID
		if vehicle != nil {
			if vehicle.ID != nil {
				vehicleKey = vehicleIdentity(*vehicle.ID)
				if _, ok := vehiclesByID[vehicleKey]; !ok {
					vehiclesByID[vehicleKey] = &Vehicle{}
				}
				mergeVehicle(vehiclesByID[vehicleKey], *vehicle)
			} else {
				vehiclesWithNoID = append(vehiclesWithNoID, vehicle)
			}
		}
		if trip != nil && vehicle != nil {
			if vehicle.ID != nil {
				if vehicle.IsEntityInMessage || !tripHasPosition[key] {
					tripIDToVehicleID[key] = vehicleKey
				}
				if vehicle.IsEntityInMessage || !vehicleHasPositionTrip[vehicleKey] {
					vehicleIDToTripID[vehicleKey] = key
				}
				if vehicle.IsEntityInMessage {
					tripHasPosition[key] = true
					vehicleHasPositionTrip[vehicleKey] = true
				}
			} else {
				// A trip update's vehicle descriptor with no fields set must not
				// replace a vehicle position that was reported for the same trip.
				if prev, ok := tripIDToVehicleWithNoID[key]; !ok || vehicle.IsEntityInMessage || !prev.IsEntityInMessage {
					tripIDToVehicleWithNoID[key] = vehicle
				}
				if vehicle.IsEntityInMessage && !tripHasPosition[key] {
					delete(tripIDToVehicleID, key)
					tripHasPosition[key] = true
				}
				vehicle.Trip = tripsById[key]
			}
		}
	}

	for tripID, trip := range tripsById {
		if vehicleID, ok := tripIDToVehicleID[tripID]; ok {
			vehicle := vehiclesByID[vehicleID]
			if tripID.descriptor.ScheduleRelationship == gtfsrt.TripDescriptor_DUPLICATED &&
				vehicleIDToTripID[vehicleID] != tripID {
				// The vehicle is assigned to this run, but its live position
				// belongs to another one.
				vehicle = &Vehicle{ID: vehicle.ID, Trip: trip}
			}
			trip.Vehicle = vehicle
		} else if vehicle, ok := tripIDToVehicleWithNoID[tripID]; ok {
			trip.Vehicle = vehicle
		}
		result.Trips = append(result.Trips, *trip)
	}

	sort.Slice(result.Trips, func(i, j int) bool {
		a, b := result.Trips[i], result.Trips[j]
		if a.ID == b.ID {
			if a.IsEntityInMessage != b.IsEntityInMessage {
				return a.IsEntityInMessage
			}
			return a.EntityIndex < b.EntityIndex
		}
		return a.ID.Less(b.ID)
	})

	for vehicleID, vehicle := range vehiclesByID {
		if tripID, ok := vehicleIDToTripID[vehicleID]; ok {
			vehicle.Trip = tripsById[tripID]
		}
		result.Vehicles = append(result.Vehicles, *vehicle)
	}
	// Map iteration order is random; sort like the trips so the output is
	// deterministic.
	sort.Slice(result.Vehicles, func(i, j int) bool {
		return result.Vehicles[i].ID.Less(*result.Vehicles[j].ID)
	})
	for _, vehicle := range vehiclesWithNoID {
		result.Vehicles = append(result.Vehicles, *vehicle)
	}
	return &result, nil
}

// splitEntities gives each part of a combined entity its own entity, since some
// feeds put for example a trip update and a vehicle position in the same one.
// It also returns the index in the feed of the entity each one came from.
func splitEntities(entities []*gtfsrt.FeedEntity) ([]*gtfsrt.FeedEntity, []int) {
	split := make([]*gtfsrt.FeedEntity, 0, len(entities))
	indexes := make([]int, 0, len(entities))
	for i, e := range entities {
		var parts []*gtfsrt.FeedEntity
		if e.TripUpdate != nil {
			parts = append(parts, &gtfsrt.FeedEntity{TripUpdate: e.TripUpdate})
		}
		if e.Vehicle != nil {
			parts = append(parts, &gtfsrt.FeedEntity{Vehicle: e.Vehicle})
		}
		if e.Alert != nil {
			parts = append(parts, &gtfsrt.FeedEntity{Alert: e.Alert})
		}
		if e.Shape != nil {
			parts = append(parts, &gtfsrt.FeedEntity{Shape: e.Shape})
		}
		if e.Stop != nil {
			parts = append(parts, &gtfsrt.FeedEntity{Stop: e.Stop})
		}
		if e.TripModifications != nil {
			parts = append(parts, &gtfsrt.FeedEntity{TripModifications: e.TripModifications})
		}
		if len(parts) < 2 {
			split = append(split, e)
			indexes = append(indexes, i)
			continue
		}
		for _, part := range parts {
			part.Id, part.IsDeleted = e.Id, e.IsDeleted
			split = append(split, part)
			indexes = append(indexes, i)
		}
	}
	return split, indexes
}

func parseTripUpdate(tripUpdate *gtfsrt.TripUpdate, opts *ParseRealtimeOptions) (*Trip, *Vehicle, bool) {
	if tripUpdate.Trip == nil {
		return nil, nil, false
	}
	trip := &Trip{
		ID:                parseTripDescriptor(tripUpdate.Trip, opts),
		TripProperties:    tripUpdate.GetTripProperties(),
		Timestamp:         convertOptionalTimestamp(tripUpdate.Timestamp, opts.timezoneOrUTC()),
		IsEntityInMessage: true,
	}
	if tripUpdate.Delay != nil {
		d := time.Duration(*tripUpdate.Delay) * time.Second
		trip.Delay = &d
	}
	convertStopTimeEvent := func(stopTimeEvent *gtfsrt.TripUpdate_StopTimeEvent) *StopTimeEvent {
		if stopTimeEvent == nil {
			return nil
		}
		result := StopTimeEvent{
			Uncertainty: stopTimeEvent.Uncertainty,
		}
		if stopTimeEvent.Time != nil {
			t := time.Unix(*stopTimeEvent.Time, 0).In(opts.timezoneOrUTC())
			result.Time = &t
		}
		if stopTimeEvent.ScheduledTime != nil {
			t := time.Unix(*stopTimeEvent.ScheduledTime, 0).In(opts.timezoneOrUTC())
			result.ScheduledTime = &t
		}
		if stopTimeEvent.Delay != nil {
			d := time.Duration(*stopTimeEvent.Delay) * time.Second
			result.Delay = &d
		}
		return &result
	}
	for _, stopTimeUpdate := range tripUpdate.StopTimeUpdate {
		props := stopTimeUpdate.GetStopTimeProperties()
		var assignedStopID *string
		if props != nil {
			assignedStopID = props.AssignedStopId
		}
		trip.StopTimeUpdates = append(trip.StopTimeUpdates, StopTimeUpdate{
			StopSequence:         stopTimeUpdate.StopSequence,
			StopID:               stopTimeUpdate.StopId,
			Arrival:              convertStopTimeEvent(stopTimeUpdate.Arrival),
			Departure:            convertStopTimeEvent(stopTimeUpdate.Departure),
			NyctTrack:            opts.Extension.GetTrack(stopTimeUpdate),
			AssignedStopID:       assignedStopID,
			StopTimeProperties:   props,
			ScheduleRelationship: stopTimeUpdate.GetScheduleRelationship(),

			DepartureOccupancyStatus: stopTimeUpdate.DepartureOccupancyStatus,
		})
	}
	if tripUpdate.Vehicle == nil {
		return trip, nil, true
	}
	vehicle := &Vehicle{
		ID:                   parseVehicleDescriptor(tripUpdate.Vehicle),
		WheelchairAccessible: tripUpdate.Vehicle.WheelchairAccessible,
		IsEntityInMessage:    false,
	}
	return trip, vehicle, true
}

func parseVehicle(vehiclePosition *gtfsrt.VehiclePosition, opts *ParseRealtimeOptions) (*Trip, *Vehicle) {
	var congestionLevel = gtfsrt.VehiclePosition_UNKNOWN_CONGESTION_LEVEL
	if vehiclePosition.CongestionLevel != nil {
		congestionLevel = *vehiclePosition.CongestionLevel
	}
	vehicle := &Vehicle{
		ID:                   parseVehicleDescriptor(vehiclePosition.Vehicle),
		Position:             convertVehiclePosition(vehiclePosition),
		CurrentStopSequence:  vehiclePosition.CurrentStopSequence,
		StopID:               vehiclePosition.StopId,
		CurrentStatus:        vehiclePosition.CurrentStatus,
		Timestamp:            convertOptionalTimestamp(vehiclePosition.Timestamp, opts.timezoneOrUTC()),
		CongestionLevel:      congestionLevel,
		OccupancyStatus:      vehiclePosition.OccupancyStatus,
		OccupancyPercentage:  vehiclePosition.OccupancyPercentage,
		MultiCarriageDetails: vehiclePosition.GetMultiCarriageDetails(),
		IsEntityInMessage:    true,
	}
	if descriptor := vehiclePosition.GetVehicle(); descriptor != nil {
		vehicle.WheelchairAccessible = descriptor.WheelchairAccessible
	}
	if vehiclePosition.Trip == nil {
		return nil, vehicle
	}
	trip := &Trip{
		ID:                parseTripDescriptor(vehiclePosition.Trip, opts),
		IsEntityInMessage: false,
	}
	return trip, vehicle
}

func convertVehiclePosition(vehiclePosition *gtfsrt.VehiclePosition) *Position {
	if vehiclePosition == nil {
		return nil
	}
	p := vehiclePosition.Position
	if p == nil || !validStopCoordinates(float64(p.GetLatitude()), float64(p.GetLongitude())) {
		return nil
	}
	return &Position{
		Latitude:  p.Latitude,
		Longitude: p.Longitude,
		Bearing:   p.Bearing,
		Odometer:  p.Odometer,
		Speed:     p.Speed,
	}
}

func mergeTrip(t *Trip, new Trip) {
	t.ID = new.ID
	if !new.IsEntityInMessage {
		return
	}
	*t = new
}

func mergeVehicle(v *Vehicle, new Vehicle) {
	if v.ID != nil && new.ID != nil {
		id := *new.ID
		if v.IsEntityInMessage && !new.IsEntityInMessage {
			id.Label = cmp.Or(v.ID.Label, id.Label)
			id.LicensePlate = cmp.Or(v.ID.LicensePlate, id.LicensePlate)
		} else {
			id.Label = cmp.Or(id.Label, v.ID.Label)
			id.LicensePlate = cmp.Or(id.LicensePlate, v.ID.LicensePlate)
		}
		new.ID = &id
	}
	v.ID = new.ID
	if !new.IsEntityInMessage {
		if v.IsEntityInMessage {
			v.WheelchairAccessible = preferWheelchairAccessibility(v.WheelchairAccessible, new.WheelchairAccessible)
		} else {
			v.WheelchairAccessible = preferWheelchairAccessibility(new.WheelchairAccessible, v.WheelchairAccessible)
		}
		return
	}
	new.WheelchairAccessible = preferWheelchairAccessibility(new.WheelchairAccessible, v.WheelchairAccessible)
	*v = new
}

// Prefer a supplied value that carries information, while preserving the wire
// distinction between absent and explicit NO_VALUE when there is no override.
func preferWheelchairAccessibility(preferred, fallback *WheelchairAccessible) *WheelchairAccessible {
	if preferred == nil || (*preferred == gtfsrt.VehicleDescriptor_NO_VALUE && fallback != nil) {
		return fallback
	}
	return preferred
}

var startTimeRegex *regexp.Regexp = regexp.MustCompile(`^([0-9]{1,2}):([0-9]{2}):([0-9]{2})$`)

func parseOptionalTripDescriptor(tripDesc *gtfsrt.TripDescriptor, opts *ParseRealtimeOptions) *TripID {
	if tripDesc == nil {
		return nil
	}
	tripID := parseTripDescriptor(tripDesc, opts)
	return &tripID
}

func parseTripDescriptor(tripDesc *gtfsrt.TripDescriptor, opts *ParseRealtimeOptions) TripID {
	id := TripID{
		ID:                   tripDesc.GetTripId(),
		RouteID:              tripDesc.GetRouteId(),
		DirectionID:          parseDirectionID_GTFSRealtime(tripDesc.DirectionId),
		ScheduleRelationship: tripDesc.GetScheduleRelationship(),
	}
	startTime, startDate := tripDesc.StartTime, tripDesc.StartDate
	if modified := tripDesc.GetModifiedTrip(); modified != nil {
		id.ModifiedTrip = ModifiedTripSelector{
			ModificationsID: modified.GetModificationsId(),
			AffectedTripID:  modified.GetAffectedTripId(),
		}
		if modified.StartTime != nil {
			startTime = modified.StartTime
		}
		if modified.StartDate != nil {
			startDate = modified.StartDate
		}
	}
	id.HasStartTime, id.StartTime = parseStartTime(startTime)
	id.HasStartDate, id.StartDate = parseStartDate(startDate, opts.timezoneOrUTC())
	return id
}

// parseStartTime parses a start time of the form HH:MM:SS or H:MM:SS into a Duration.
//
// It does not handle daylight saving time currently.
func parseStartTime(startTime *string) (bool, time.Duration) {
	if startTime == nil {
		return false, 0
	}
	startTimeMatch := startTimeRegex.FindStringSubmatch(*startTime)
	if startTimeMatch == nil {
		return false, 0
	}
	h, _ := strconv.Atoi(startTimeMatch[1])
	m, _ := strconv.Atoi(startTimeMatch[2])
	s, _ := strconv.Atoi(startTimeMatch[3])
	if m > 59 || s > 59 {
		return false, 0
	}
	return true, time.Duration((h*60+m)*60+s) * time.Second
}

func parseStartDate(startDate *string, timezone *time.Location) (bool, time.Time) {
	if startDate == nil {
		return false, time.Time{}
	}
	date, err := parseServiceDate(*startDate, timezone)
	return err == nil, date
}

func parseVehicleDescriptor(vehicleDesc *gtfsrt.VehicleDescriptor) *VehicleID {
	if vehicleDesc == nil {
		return nil
	}
	valOrEmpty := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	vehicleID := VehicleID{
		ID:           valOrEmpty(vehicleDesc.Id),
		Label:        valOrEmpty(vehicleDesc.Label),
		LicensePlate: valOrEmpty(vehicleDesc.LicensePlate),
	}
	var zeroVehicleID VehicleID
	if vehicleID == zeroVehicleID {
		return nil
	}
	return &vehicleID
}

func parseAlertPeriods(ranges []*gtfsrt.TimeRange, timezone *time.Location) []AlertActivePeriod {
	var periods []AlertActivePeriod
	for _, window := range ranges {
		if window == nil {
			periods = append(periods, AlertActivePeriod{Invalid: true})
			continue
		}
		start := convertOptionalTimestamp(window.Start, timezone)
		end := convertOptionalTimestamp(window.End, timezone)
		invalid := (window.Start != nil && start == nil) || (window.End != nil && end == nil) ||
			(start == nil && end == nil) || (start != nil && end != nil && !start.Before(*end))
		periods = append(periods, AlertActivePeriod{StartsAt: start, EndsAt: end, Invalid: invalid})
	}
	return periods
}

func parseAlert(ID string, alert *gtfsrt.Alert, opts *ParseRealtimeOptions) (*Alert, []Trip) {
	var informedEntities []AlertInformedEntity
	var trips []Trip
	var informedRoutes = make(map[string]bool)
	var informedRoutesFromTripIDs = make(map[string]map[DirectionID]bool)
	var informedRouteOrder []string
	for _, entity := range alert.GetInformedEntity() {
		tripIDOrNil := parseOptionalTripDescriptor(entity.Trip, opts)

		// Handle the case where the trip descriptor's doesn't map to a trip instance but the route ID is not.
		// In such cases, we can inform the route in one or both directions.
		// Such cases are not handled by the GTFS-realtime spec, but occur in some feeds such
		// as the MTA bus alerts feed. See: https://groups.google.com/g/mtadeveloperresources/c/pn_EupBj1nY
		selectorRoute := entity.RouteId
		selectorDirection := parseDirectionID_GTFSRealtime(entity.DirectionId)
		if tripIDOrNil != nil && !tripIDUniquelyIdentifiesTrip(tripIDOrNil) && tripIDOrNil.RouteID != "" &&
			entity.RouteId == nil && (entity.AgencyId != nil || entity.StopId != nil || entity.RouteType != nil || entity.DirectionId != nil) {
			selectorRoute = &tripIDOrNil.RouteID
			if entity.DirectionId == nil {
				selectorDirection = tripIDOrNil.DirectionID
			}
		} else if entity.RouteId == nil && tripIDOrNil != nil && !tripIDUniquelyIdentifiesTrip(tripIDOrNil) && tripIDOrNil.RouteID != "" {
			if _, ok := informedRoutesFromTripIDs[tripIDOrNil.RouteID]; !ok {
				informedRouteOrder = append(informedRouteOrder, tripIDOrNil.RouteID)
				informedRoutesFromTripIDs[tripIDOrNil.RouteID] = map[DirectionID]bool{}
			}
			if tripIDOrNil.DirectionID == DirectionID_Unspecified {
				informedRoutesFromTripIDs[tripIDOrNil.RouteID] = map[DirectionID]bool{
					DirectionID_False: true,
					DirectionID_True:  true,
				}
			} else {
				informedRoutesFromTripIDs[tripIDOrNil.RouteID][tripIDOrNil.DirectionID] = true
			}
		}
		if entity.RouteId != nil && entity.StopId == nil && !tripIDUniquelyIdentifiesTrip(tripIDOrNil) && entity.DirectionId == nil {
			informedRoutes[*entity.RouteId] = true
		}

		informedEntity := AlertInformedEntity{
			AgencyID:    entity.AgencyId,
			RouteID:     selectorRoute,
			RouteType:   parseRouteType_GTFSRealtime(entity.RouteType),
			DirectionID: selectorDirection,
			TripID:      tripIDOrNil,
			StopID:      entity.StopId,
		}

		// Ensure at least one entity is informed
		if !alertInformedEntityInformsAtLeastOneEntity(informedEntity) {
			continue
		}

		if tripIDUniquelyIdentifiesTrip(tripIDOrNil) {
			trips = append(trips, Trip{
				ID:                *tripIDOrNil,
				IsEntityInMessage: false,
			})
		} else {
			// Clear the trip ID if it doesn't uniquely identify a trip
			informedEntity.TripID = nil
		}

		informedEntities = append(informedEntities, informedEntity)
	}

	for _, routeID := range informedRouteOrder {
		if informedRoutes[routeID] {
			continue
		}
		directions := informedRoutesFromTripIDs[routeID]

		routeIDCopy := routeID
		if directions[DirectionID_False] && directions[DirectionID_True] {
			// Inform the route in both directions
			informedEntities = append(informedEntities, AlertInformedEntity{
				RouteID:   &routeIDCopy,
				RouteType: RouteType_Unknown,
			})
		} else {
			// Inform the route in one direction
			var informedDirection DirectionID
			if directions[DirectionID_False] {
				informedDirection = DirectionID_False
			} else {
				informedDirection = DirectionID_True
			}

			informedEntities = append(informedEntities, AlertInformedEntity{
				RouteID:     &routeIDCopy,
				RouteType:   RouteType_Unknown,
				DirectionID: informedDirection,
			})
		}
	}

	var images []AlertImage
	for _, image := range alert.GetImage().GetLocalizedImage() {
		images = append(images, AlertImage{
			URL:       image.GetUrl(),
			MediaType: image.GetMediaType(),
			Language:  image.GetLanguage(),
		})
	}

	gtfsAlert := &Alert{
		ID:                   ID,
		ActivePeriods:        parseAlertPeriods(alert.GetActivePeriod(), opts.timezoneOrUTC()),
		CommunicationPeriods: parseAlertPeriods(alert.GetCommunicationPeriod(), opts.timezoneOrUTC()),
		ImpactPeriods:        slices.DeleteFunc(parseAlertPeriods(alert.GetImpactPeriod(), opts.timezoneOrUTC()), func(period AlertActivePeriod) bool { return period.Invalid }),
		Cause:                alert.GetCause(),
		Effect:               alert.GetEffect(),
		SeverityLevel:        alert.SeverityLevel,
		CauseDetail:          buildAlertText(alert.GetCauseDetail()),
		EffectDetail:         buildAlertText(alert.GetEffectDetail()),
		HasEffect:            alert.Effect != nil,
		InformedEntities:     informedEntities,
		Header:               buildAlertText(alert.GetHeaderText()),
		Description:          buildAlertText(alert.GetDescriptionText()),
		TTSHeader:            buildAlertText(alert.GetTtsHeaderText()),
		TTSDescription:       buildAlertText(alert.GetTtsDescriptionText()),
		URL:                  buildAlertText(alert.GetUrl()),

		Images:               images,
		ImageAlternativeText: buildAlertText(alert.GetImageAlternativeText()),
	}
	return gtfsAlert, trips
}

func buildAlertText(ts *gtfsrt.TranslatedString) []AlertText {
	var texts []AlertText
	for _, s := range ts.GetTranslation() {
		texts = append(texts, AlertText{
			Text:     s.GetText(),
			Language: s.GetLanguage(),
		})
	}
	return texts
}

const lastSecondOfYear9999 = 253402300799 // 9999-12-31T23:59:59Z

func convertOptionalTimestamp(in *uint64, timezone *time.Location) *time.Time {
	if in == nil || *in > lastSecondOfYear9999 {
		return nil
	}
	out := time.Unix(int64(*in), 0).In(timezone)
	return &out
}

func alertInformedEntityInformsAtLeastOneEntity(alertInformedEntity AlertInformedEntity) bool {
	return (alertInformedEntity.AgencyID != nil || alertInformedEntity.RouteID != nil ||
		alertInformedEntity.RouteType != RouteType_Unknown || tripIDUniquelyIdentifiesTrip(alertInformedEntity.TripID) ||
		alertInformedEntity.StopID != nil)
}

func tripIDUniquelyIdentifiesTrip(tripID *TripID) bool {
	return tripID != nil &&
		(tripID.ID != "" ||
			(tripID.ModifiedTrip.ModificationsID != "" && tripID.ModifiedTrip.AffectedTripID != "") ||
			(tripID.RouteID != "" && tripID.DirectionID != DirectionID_Unspecified && tripID.HasStartTime && tripID.HasStartDate))
}
