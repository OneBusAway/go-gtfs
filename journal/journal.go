// Package journal contains a tool for building trip journals.
package journal

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/extensions/nycttrips"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

type Journal struct {
	Trips []Trip
	// TODO: Metadata
	// TODO: filter on start_time
	// TODO: log an error if the trip passes the filter but was updated in the last update
	//if trip.NumScheduleChanges > 0 {
	//	a += 1
	//}
}

type Trip struct {
	TripUID     string
	TripID      string
	RouteID     string
	DirectionID gtfs.DirectionID
	StartTime   time.Time
	VehicleID   string
	IsAssigned  bool

	StopTimes []StopTime

	// Metadata follows
	LastObserved        time.Time
	MarkedPast          *time.Time
	NumUpdates          int
	NumScheduleChanges  int
	NumScheduleRewrites int
}

type StopTime struct {
	// StopID is the original scheduled stop ID.
	// It may be empty when the realtime update only provides StopSequence.
	StopID string

	// StopSequence identifies the stop's position within the trip.
	StopSequence *uint32

	// AssignedStopID is the replacement stop ID, not the original scheduled StopID.
	AssignedStopID *string

	ArrivalTime   *time.Time
	DepartureTime *time.Time
	Track         *string

	LastObserved time.Time
	MarkedPast   *time.Time
}

// TODO: rename Source
type GtfsrtSource interface {
	// TODO: change this to return (*gtfs.RealTime, error) and add logic in BuildJournal to be resilient to this
	Next() *gtfs.Realtime
}

type vehicleAssignmentSource interface {
	VehiclePresenceIndicatesAssignment() bool
}

// DirectoryReadStats counts archive snapshots processed by a directory
// source. Unreadable and invalid files are skipped so later snapshots can
// still contribute to the journal.
type DirectoryReadStats struct {
	Parsed     int
	Unreadable int
	Invalid    int
}

type DirectoryGtfsrtSource struct {
	opts      gtfs.ParseRealtimeOptions
	baseDir   string
	fileNames []string
	stats     DirectoryReadStats
}

// ReadStats reports the counts accumulated by calls to Next.
func (s *DirectoryGtfsrtSource) ReadStats() DirectoryReadStats {
	return s.stats
}

func NewDirectoryGtfsrtSource(baseDir string) (*DirectoryGtfsrtSource, error) {
	return NewDirectoryGtfsrtSourceWithOptions(baseDir, gtfs.ParseRealtimeOptions{
		Extension: nycttrips.Extension(nycttrips.ExtensionOpts{FilterStaleUnassignedTrips: true}),
	})
}

// NewDirectoryGtfsrtSourceWithOptions reads archived messages with the supplied
// parser options. Zero options process a standard GTFS-Realtime feed in UTC.
func NewDirectoryGtfsrtSourceWithOptions(baseDir string, opts gtfs.ParseRealtimeOptions) (*DirectoryGtfsrtSource, error) {
	files, err := os.ReadDir(baseDir)
	if err != nil {
		return nil, err
	}
	source := &DirectoryGtfsrtSource{
		baseDir: baseDir,
		opts:    opts,
	}
	for _, file := range files {
		if !file.IsDir() {
			source.fileNames = append(source.fileNames, file.Name())
		}
	}
	sort.Strings(source.fileNames)
	return source, nil
}

// VehiclePresenceIndicatesAssignment reports whether the configured extension
// uses the presence of a VehicleDescriptor to indicate trip assignment.
func (s *DirectoryGtfsrtSource) VehiclePresenceIndicatesAssignment() bool {
	extension, ok := s.opts.Extension.(vehicleAssignmentSource)
	return ok && extension.VehiclePresenceIndicatesAssignment()
}

func (s *DirectoryGtfsrtSource) Next() *gtfs.Realtime {
	for {
		if len(s.fileNames) == 0 {
			return nil
		}
		filePath := filepath.Join(s.baseDir, s.fileNames[0])
		s.fileNames = s.fileNames[1:]
		b, err := os.ReadFile(filePath)
		if err != nil {
			s.stats.Unreadable++
			continue
		}
		result, err := gtfs.ParseRealtime(b, &s.opts)
		if err != nil {
			s.stats.Invalid++
			continue
		}
		s.stats.Parsed++
		return result
	}
}

func journalTripIdentity(update *gtfs.Trip, feedTime time.Time) (uid, id string, start time.Time) {
	properties := update.TripProperties
	if runID := properties.GetTripId(); update.ID.ScheduleRelationship == gtfsrt.TripDescriptor_DUPLICATED && runID != "" {
		location := feedTime.Location()
		if !update.ID.StartDate.IsZero() {
			location = update.ID.StartDate.Location()
		}
		date, dateErr := time.ParseInLocation("20060102", properties.GetStartDate(), location)
		hours, remainder, _ := strings.Cut(properties.GetStartTime(), ":")
		h, hourErr := strconv.Atoi(hours)
		minutesSeconds, timeErr := time.Parse("04:05", remainder)
		if dateErr == nil && (len(hours) == 1 || len(hours) == 2) && hourErr == nil && h >= 0 && timeErr == nil {
			offset := time.Duration(h)*time.Hour + time.Duration(minutesSeconds.Minute())*time.Minute +
				time.Duration(minutesSeconds.Second())*time.Second
			uid := "duplicate:" + properties.GetStartDate() + "/" + properties.GetStartTime() + "/" + runID
			return uid, runID, gtfs.ServiceTime(date, offset)
		}
	}

	start = gtfs.ServiceTime(update.ID.StartDate, update.ID.StartTime)
	id = update.ID.ID
	if selector := update.ID.ModifiedTrip; selector.AffectedTripID != "" {
		var date, offset string
		if update.ID.HasStartDate {
			date = update.ID.StartDate.Format("20060102")
		}
		if update.ID.HasStartTime {
			offset = update.ID.StartTime.String()
		}
		// The same wall-clock instant can belong to different service days.
		return fmt.Sprintf("modified:%q/%q/%s/%s", selector.ModificationsID, selector.AffectedTripID,
			date, offset), selector.AffectedTripID, start
	}
	if id == "" && update.ID.RouteID != "" && update.ID.DirectionID != gtfs.DirectionID_Unspecified &&
		update.ID.HasStartDate && update.ID.HasStartTime {
		// Include the service date and offset separately: 25:00 and the
		// following day's 01:00 can represent different scheduled runs.
		return fmt.Sprintf("route:%s/%d/%d/%s", update.ID.StartDate.Format("20060102"),
			update.ID.StartTime, update.ID.DirectionID, update.ID.RouteID), id, start
	}
	// NYCT trip IDs prefix an underscore-delimited name with the six-digit
	// scheduled start. Keep that journal format and use the entire ID for
	// other feeds.
	if len(id) > 6 && id[6] == '_' && strings.Trim(id[:6], "0123456789") == "" {
		return fmt.Sprintf("%d%s", start.Unix(), id[6:]), id, start
	}
	return fmt.Sprintf("%d:%s", start.Unix(), id), id, start
}

// BuildJournal records trips observed in the given period. Sources that use
// vehicle presence as an assignment signal can implement
// VehiclePresenceIndicatesAssignment() bool to preserve earlier assigned
// predictions when a later snapshot contains an unassigned trip update.
func BuildJournal(source GtfsrtSource, startTime, endTime time.Time) *Journal {
	trips := map[string]*Trip{}
	activeTrips := map[string]bool{}
	assignmentSource, ok := source.(vehicleAssignmentSource)
	usesAssignment := ok && assignmentSource.VehiclePresenceIndicatesAssignment()
	var newestSnapshot time.Time
	for feedMessage := source.Next(); feedMessage != nil; feedMessage = source.Next() {
		feedMessage := feedMessage
		createdAt := feedMessage.CreatedAt
		if !createdAt.IsZero() {
			if createdAt.Before(newestSnapshot) {
				continue
			}
			newestSnapshot = createdAt
		}
		newActiveTrips := map[string]bool{}
		for _, tripUpdate := range feedMessage.Trips {
			switch tripUpdate.ID.ScheduleRelationship {
			case gtfsrt.TripDescriptor_CANCELED, gtfsrt.TripDescriptor_DELETED:
				// Let the active-trip comparison mark any previous observations past.
				continue
			}
			tripUID, _, _ := journalTripIdentity(&tripUpdate, createdAt)
			if existingTrip, ok := trips[tripUID]; ok {
				if !usesAssignment || !existingTrip.IsAssigned || tripUpdate.Vehicle != nil {
					existingTrip.update(&tripUpdate, createdAt)
				}
			} else {
				trip := Trip{
					// One rewrite+change is expected at the start
					NumScheduleChanges:  -1,
					NumScheduleRewrites: -1,
				}
				trip.update(&tripUpdate, createdAt)
				trips[tripUID] = &trip
			}
			newActiveTrips[tripUID] = true
		}
		for tripUID := range activeTrips {
			if newActiveTrips[tripUID] {
				continue
			}
			trips[tripUID].markPast(createdAt)
		}
		activeTrips = newActiveTrips
	}
	var tripIDs []string
	for tripID, trip := range trips {
		if trip.StartTime.Before(startTime) || endTime.Before(trip.StartTime) {
			continue
		}
		if !trip.IsAssigned {
			// TODO: debug logging
			// log.Printf("Skipping return of unassigned trip %s\n", trip.TripUID)
			continue
		}
		tripIDs = append(tripIDs, tripID)
	}
	sort.Strings(tripIDs)
	j := &Journal{}
	for _, tripID := range tripIDs {
		j.Trips = append(j.Trips, *trips[tripID])
	}
	return j
}

func (trip *Trip) update(tripUpdate *gtfs.Trip, feedCreatedAt time.Time) {
	stopTimeUpdates := tripUpdate.StopTimeUpdates

	vehicle := tripUpdate.GetVehicle()

	trip.TripUID, trip.TripID, trip.StartTime = journalTripIdentity(tripUpdate, feedCreatedAt)
	trip.RouteID = tripUpdate.ID.RouteID
	trip.DirectionID = tripUpdate.ID.DirectionID
	if id := vehicle.GetID().ID; id != "" {
		trip.VehicleID = id
	}
	trip.IsAssigned = trip.IsAssigned || tripUpdate.Vehicle != nil

	trip.LastObserved = feedCreatedAt
	trip.MarkedPast = nil
	trip.NumUpdates += 1

	if len(stopTimeUpdates) == 0 && !tripUpdate.IsEntityInMessage && vehicle.IsEntityInMessage {
		return
	}
	p := createPartition(trip.StopTimes, stopTimeUpdates)

	// Mark old stop times as past
	for i := range p.past {
		p.past[i].markPast(feedCreatedAt)
	}

	// Update existing stop times
	for _, update := range p.updated {
		update.existing.update(update.update, feedCreatedAt)
	}

	// Trim obsolete stop times (e.g. from a schedule change)
	trip.StopTimes = trip.StopTimes[:len(p.past)+len(p.updated)]
	if len(trip.StopTimes) == 0 {
		trip.NumScheduleRewrites += 1
	}

	// Add new stop times
	for i := range p.new {
		stopTime := StopTime{}
		stopTime.update(&p.new[i], feedCreatedAt)
		trip.StopTimes = append(trip.StopTimes, stopTime)
	}
	if len(p.new) != 0 {
		trip.NumScheduleChanges += 1
	}
}

func (trip *Trip) markPast(feedCreatedAt time.Time) {
	if trip.MarkedPast == nil {
		trip.MarkedPast = &feedCreatedAt
	}
	for i := 0; i < len(trip.StopTimes); i++ {
		trip.StopTimes[i].markPast(feedCreatedAt)
	}
}

type updated struct {
	existing *StopTime
	update   *gtfs.StopTimeUpdate
}

type partition struct {
	past    []StopTime
	updated []updated
	new     []gtfs.StopTimeUpdate
}

func createPartition(stopTimes []StopTime, updates []gtfs.StopTimeUpdate) partition {
	// Filter out stop-time updates that cannot be safely processed.
	validUpdates := make([]gtfs.StopTimeUpdate, 0, len(updates))

	for _, update := range updates {
		hasStopID := update.StopID != nil && *update.StopID != ""
		hasAssignedStopID := update.AssignedStopID != nil &&
			*update.AssignedStopID != ""

		if hasAssignedStopID {
			if update.StopSequence == nil {
				continue
			}

			if hasStopID && *update.StopID != *update.AssignedStopID {
				continue
			}
		}

		if update.StopSequence == nil && !hasStopID {
			continue
		}

		// Reject contradictory scheduled stop identities individually.
		if !hasAssignedStopID && hasStopID && update.StopSequence != nil {
			conflicting := false

			for _, existing := range stopTimes {
				if existing.StopSequence == nil ||
					*existing.StopSequence != *update.StopSequence {
					continue
				}

				if existing.StopID != "" &&
					existing.StopID != *update.StopID {
					conflicting = true
					break
				}
			}

			if conflicting {
				continue
			}
		}

		validUpdates = append(validUpdates, update)
	}

	if len(validUpdates) == 0 {
		return partition{
			past: stopTimes,
		}
	}

	// Count existing stop IDs to identify ambiguous matches.
	existingStopIDCounts := make(map[string]int)

	for _, stopTime := range stopTimes {
		if stopTime.StopID != "" {
			existingStopIDCounts[stopTime.StopID]++
		}
	}

	// Count accepted scheduled StopID updates only.
	updateStopIDCounts := make(map[string]int)

	for _, update := range validUpdates {
		hasAssignedStopID := update.AssignedStopID != nil &&
			*update.AssignedStopID != ""

		if !hasAssignedStopID &&
			update.StopID != nil &&
			*update.StopID != "" {
			updateStopIDCounts[*update.StopID]++
		}
	}

	// Prefer StopSequence whenever both records provide it.
	// For StopID-only matching, uniqueness can be required when selecting
	// the initial anchor. Positional matching preserves historical behavior.
	matches := func(
		existing StopTime,
		update gtfs.StopTimeUpdate,
		requireUniqueStopID bool,
	) bool {
		hasAssignedStopID := update.AssignedStopID != nil &&
			*update.AssignedStopID != ""

		updateHasStopID := update.StopID != nil &&
			*update.StopID != ""

		// Assigned stops are identified using StopSequence.
		// The assigned StopID must not be compared with the
		// original scheduled StopID.
		if hasAssignedStopID {
			return existing.StopSequence != nil &&
				update.StopSequence != nil &&
				*existing.StopSequence == *update.StopSequence
		}

		if existing.StopSequence != nil &&
			update.StopSequence != nil {
			if *existing.StopSequence != *update.StopSequence {
				return false
			}

			if updateHasStopID &&
				existing.StopID != "" &&
				existing.StopID != *update.StopID {
				return false
			}

			return true
		}

		// StopID-only fallback.
		if !updateHasStopID ||
			existing.StopID == "" ||
			existing.StopID != *update.StopID {
			return false
		}

		if !requireUniqueStopID {
			return true
		}

		return existingStopIDCounts[existing.StopID] == 1 &&
			updateStopIDCounts[existing.StopID] == 1
	}

	// Locate the first previously known stop in the incoming updates.
	// Prefer an unambiguous match, but fall back to the first compatible
	// match to preserve historical StopID-only matching behavior.
	firstUpdatedStopTimeIndex := -1
	fallbackIndex := -1

	for i, stopTime := range stopTimes {
		// Check whether this is a compatible match without requiring
		// StopID uniqueness.
		if !matches(stopTime, validUpdates[0], false) {
			continue
		}

		// Remember the first compatible match as a fallback.
		if fallbackIndex == -1 {
			fallbackIndex = i
		}

		// Prefer a unique StopID match when one is available.
		if matches(stopTime, validUpdates[0], true) {
			firstUpdatedStopTimeIndex = i
			break
		}
	}

	// No unique match? Preserve the first compatible match.
	if firstUpdatedStopTimeIndex == -1 {
		firstUpdatedStopTimeIndex = fallbackIndex
	}

	// A feed can publish just the next few stops. When the new window
	// starts beyond every known sequence, those visits have moved into
	// history even though the windows have no stop in common.
	if firstUpdatedStopTimeIndex == -1 {
		first := validUpdates[0].StopSequence
		if first != nil {
			for _, stop := range stopTimes {
				if stop.StopSequence == nil || *stop.StopSequence >= *first {
					return partition{new: validUpdates}
				}
			}
			return partition{past: stopTimes, new: validUpdates}
		}
		return partition{new: validUpdates}
	}

	p := partition{
		past: stopTimes[:firstUpdatedStopTimeIndex],
	}

	updateIndex := 0

	for i := firstUpdatedStopTimeIndex; i < len(stopTimes); i++ {
		if updateIndex >= len(validUpdates) {
			break
		}

		stopTime := &stopTimes[i]
		update := &validUpdates[updateIndex]

		if !matches(*stopTime, *update, false) {
			break
		}

		p.updated = append(p.updated, updated{
			existing: stopTime,
			update:   update,
		})

		updateIndex++
	}

	p.new = validUpdates[updateIndex:]

	return p
}

func (stopTime *StopTime) update(
	stopTimeUpdate *gtfs.StopTimeUpdate,
	feedCreatedAt time.Time,
) {
	hasAssignedStopID := stopTimeUpdate.AssignedStopID != nil &&
		*stopTimeUpdate.AssignedStopID != ""

	if hasAssignedStopID {
		// AssignedStopID is a replacement for the scheduled stop,
		// not the original scheduled StopID.
		stopTime.AssignedStopID = stopTimeUpdate.AssignedStopID
	} else {
		stopTime.AssignedStopID = nil

		if stopTimeUpdate.StopID != nil &&
			*stopTimeUpdate.StopID != "" {
			stopTime.StopID = *stopTimeUpdate.StopID
		}
	}

	if stopTimeUpdate.StopSequence != nil {
		stopTime.StopSequence = stopTimeUpdate.StopSequence
	}

	stopTime.ArrivalTime = stopTimeUpdate.GetArrival().Time
	stopTime.DepartureTime = stopTimeUpdate.GetDeparture().Time
	stopTime.Track = stopTimeUpdate.NyctTrack

	stopTime.LastObserved = feedCreatedAt
	stopTime.MarkedPast = nil
}

func (stopTime *StopTime) markPast(feedCreatedAt time.Time) {
	if stopTime.MarkedPast == nil {
		stopTime.MarkedPast = &feedCreatedAt
	}
}
