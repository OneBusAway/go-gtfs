package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
)

const tripID1 = "123456_L_1"
const routeID1 = "routeID1"
const trainID1 = "trainID1"
const stopID1 = "stopID1"
const stopID2 = "stopID2"
const stopID3 = "stopID3"
const stopID4 = "stopID4"
const stopID5 = "stopID5"

func TestJournal(t *testing.T) {
	gtfsTrip := gtfs.Trip{
		ID: gtfs.TripID{
			ID:          tripID1,
			RouteID:     routeID1,
			DirectionID: gtfs.DirectionID_True,
			StartTime:   100 * time.Second,
			StartDate:   mt(0),
		},
		Vehicle: &gtfs.Vehicle{
			ID: &gtfs.VehicleID{
				ID: trainID1,
			},
		},
	}
	source := &testGtfsrtSource{
		feeds: []*gtfs.Realtime{
			{
				CreatedAt: mt(0),
				Trips: []gtfs.Trip{
					addStopTimes(
						gtfsTrip,
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID1),
							Departure: &gtfs.StopTimeEvent{
								Time: mtp(0),
							},
						},
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID2),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(8),
							},
							Departure: &gtfs.StopTimeEvent{
								Time: mtp(10),
							},
						},
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID4),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(20),
							},
							Departure: &gtfs.StopTimeEvent{
								Time: mtp(22),
							},
						},
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID5),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(20),
							},
						},
					),
				},
			},
			{
				CreatedAt: mt(7),
				Trips: []gtfs.Trip{
					addStopTimes(
						gtfsTrip,
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID2),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(9),
							},
							Departure: &gtfs.StopTimeEvent{
								Time: mtp(11),
							},
						},
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID3),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(21),
							},
						},
					),
				},
			},
			{
				CreatedAt: mt(14),
				Trips: []gtfs.Trip{
					addStopTimes(
						gtfsTrip,
						gtfs.StopTimeUpdate{
							StopID: ptr(stopID3),
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(20),
							},
						},
					),
				},
			},
			{
				CreatedAt: mt(21),
				Trips:     []gtfs.Trip{},
			},
		},
	}
	expected := Journal{
		Trips: []Trip{
			{
				TripUID:     "100_L_1",
				TripID:      tripID1,
				RouteID:     routeID1,
				DirectionID: gtfs.DirectionID_True,
				StartTime:   time.Unix(100, 0).UTC(),
				VehicleID:   trainID1,
				IsAssigned:  true,
				StopTimes: []StopTime{
					{
						StopID:        stopID1,
						DepartureTime: mtp(0),
						LastObserved:  mt(0),
						MarkedPast:    mtp(7),
					},
					{
						StopID:        stopID2,
						ArrivalTime:   mtp(9),
						DepartureTime: mtp(11),
						LastObserved:  mt(7),
						MarkedPast:    mtp(14),
					},
					{
						StopID:       stopID3,
						ArrivalTime:  mtp(20),
						LastObserved: mt(14),
						MarkedPast:   mtp(21),
					},
				},
				LastObserved:       mt(14),
				MarkedPast:         mtp(21),
				NumUpdates:         3,
				NumScheduleChanges: 1,
			},
		},
	}
	j := BuildJournal(source, time.Unix(0, 0), time.Unix(10000, 0))

	if diff := cmp.Diff(j, &expected); diff != "" {
		t.Errorf("Actual:\n%+v\n!= expected:\n%+v\ndiff:%s", j, &expected, diff)
	}
}

type testGtfsrtSource struct {
	feeds []*gtfs.Realtime
}

func (s *testGtfsrtSource) Next() *gtfs.Realtime {
	if len(s.feeds) == 0 {
		return nil
	}
	next := s.feeds[0]
	s.feeds = s.feeds[1:]
	return next
}

func addStopTimes(t gtfs.Trip, stopTimes ...gtfs.StopTimeUpdate) gtfs.Trip {
	t.StopTimeUpdates = stopTimes
	return t
}

func mt(r int64) time.Time {
	return time.Unix(600*r, 0).UTC()
}

func mtp(r int64) *time.Time {
	t := mt(r)
	return &t
}

func ptr[T any](t T) *T {
	return &t
}

func TestJournalSequenceOnlyStopTimeUpdates(t *testing.T) {
	sequence3 := uint32(3)
	sequence4 := uint32(4)

	gtfsTrip := gtfs.Trip{
		ID: gtfs.TripID{
			ID:          tripID1,
			RouteID:     routeID1,
			DirectionID: gtfs.DirectionID_True,
			StartTime:   100 * time.Second,
			StartDate:   mt(0),
		},
		Vehicle: &gtfs.Vehicle{
			ID: &gtfs.VehicleID{
				ID: trainID1,
			},
		},
	}

	source := &testGtfsrtSource{
		feeds: []*gtfs.Realtime{
			{
				CreatedAt: mt(0),
				Trips: []gtfs.Trip{
					addStopTimes(
						gtfsTrip,
						gtfs.StopTimeUpdate{
							StopSequence: &sequence3,
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(10),
							},
						},
						gtfs.StopTimeUpdate{
							StopSequence: &sequence4,
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(20),
							},
						},
					),
				},
			},
			{
				CreatedAt: mt(1),
				Trips: []gtfs.Trip{
					addStopTimes(
						gtfsTrip,
						gtfs.StopTimeUpdate{
							StopSequence: &sequence3,
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(11),
							},
						},
						gtfs.StopTimeUpdate{
							StopSequence: &sequence4,
							Arrival: &gtfs.StopTimeEvent{
								Time: mtp(21),
							},
						},
					),
				},
			},
		},
	}

	journal := BuildJournal(
		source,
		time.Unix(0, 0),
		time.Unix(1000, 0),
	)

	if len(journal.Trips) != 1 {
		t.Fatalf("got %d trips, want 1", len(journal.Trips))
	}

	stopTimes := journal.Trips[0].StopTimes

	if len(stopTimes) != 2 {
		t.Fatalf("got %d stop times, want 2", len(stopTimes))
	}

	if stopTimes[0].StopSequence == nil ||
		*stopTimes[0].StopSequence != 3 {
		t.Errorf("first stop sequence = %v, want 3", stopTimes[0].StopSequence)
	}

	if stopTimes[1].StopSequence == nil ||
		*stopTimes[1].StopSequence != 4 {
		t.Errorf("second stop sequence = %v, want 4", stopTimes[1].StopSequence)
	}

	if diff := cmp.Diff(mtp(11), stopTimes[0].ArrivalTime); diff != "" {
		t.Errorf("first arrival time mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(mtp(21), stopTimes[1].ArrivalTime); diff != "" {
		t.Errorf("second arrival time mismatch (-want +got):\n%s", diff)
	}
}

func TestCreatePartitionWithRepeatedStopIDs(t *testing.T) {
	sequence1 := uint32(1)
	sequence2 := uint32(2)
	sequence3 := uint32(3)
	sequence4 := uint32(4)

	stopTimes := []StopTime{
		{StopID: "A", StopSequence: &sequence1},
		{StopID: "B", StopSequence: &sequence2},
		{StopID: "A", StopSequence: &sequence3},
		{StopID: "D", StopSequence: &sequence4},
	}

	updates := []gtfs.StopTimeUpdate{
		{
			StopID:       ptr("A"),
			StopSequence: &sequence3,
		},
		{
			StopID:       ptr("D"),
			StopSequence: &sequence4,
		},
	}

	p := createPartition(stopTimes, updates)

	if len(p.past) != 2 {
		t.Errorf("got %d past stops, want 2", len(p.past))
	}

	if len(p.updated) != 2 {
		t.Errorf("got %d updated stops, want 2", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestStopTimeUpdatePreservesScheduledStopID(t *testing.T) {
	sequence := uint32(3)
	assignedStopID := "platform-B"

	stopTime := StopTime{
		StopID:       "scheduled-platform-A",
		StopSequence: &sequence,
	}

	update := gtfs.StopTimeUpdate{
		StopSequence:   &sequence,
		AssignedStopID: &assignedStopID,
	}

	stopTime.update(&update, mt(1))

	if stopTime.StopID != "scheduled-platform-A" {
		t.Errorf(
			"scheduled StopID = %q, want %q",
			stopTime.StopID,
			"scheduled-platform-A",
		)
	}

	if stopTime.AssignedStopID == nil ||
		*stopTime.AssignedStopID != assignedStopID {
		t.Errorf("assigned StopID was not preserved")
	}
}

func TestCreatePartitionSkipsUpdatesWithoutIdentity(t *testing.T) {
	stopTimes := []StopTime{
		{StopID: "A"},
		{StopID: "B"},
	}

	updates := []gtfs.StopTimeUpdate{
		{},
	}

	p := createPartition(stopTimes, updates)

	if len(p.past) != 2 {
		t.Errorf("got %d past stops, want 2", len(p.past))
	}

	if len(p.updated) != 0 {
		t.Errorf("got %d updated stops, want 0", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestCreatePartitionMatchesSequenceAndStopID(t *testing.T) {
	sequence := uint32(2)

	stopTimes := []StopTime{
		{
			StopID:       "B",
			StopSequence: &sequence,
		},
	}

	updates := []gtfs.StopTimeUpdate{
		{
			StopID:       ptr("B"),
			StopSequence: &sequence,
		},
	}

	p := createPartition(stopTimes, updates)

	if len(p.updated) != 1 {
		t.Fatalf("got %d updated stops, want 1", len(p.updated))
	}
}

func TestCreatePartitionSkipsConflictingIdentity(t *testing.T) {
	sequence1 := uint32(1)
	sequence2 := uint32(2)

	stopTimes := []StopTime{
		{StopID: "A", StopSequence: &sequence1},
		{StopID: "B", StopSequence: &sequence2},
	}

	updates := []gtfs.StopTimeUpdate{
		{
			StopID:       ptr("B"),
			StopSequence: &sequence1,
		},
	}

	p := createPartition(stopTimes, updates)

	if len(p.past) != len(stopTimes) {
		t.Fatalf("got %d past stops, want %d",
			len(p.past), len(stopTimes))
	}

	if len(p.updated) != 0 {
		t.Errorf("got %d updated stops, want 0", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestAssignedStopUpdatePreservesScheduledStopID(t *testing.T) {
	sequence := uint32(3)
	assignedID := "platform-B"

	stopTimes := []StopTime{
		{
			StopID:       "scheduled-platform-A",
			StopSequence: &sequence,
		},
	}

	update := gtfs.StopTimeUpdate{
		StopSequence:   &sequence,
		StopID:         ptr(assignedID),
		AssignedStopID: &assignedID,
	}

	updates := []gtfs.StopTimeUpdate{update}

	p := createPartition(stopTimes, updates)

	if len(p.updated) != 1 {
		t.Fatalf("got %d updated stops, want 1", len(p.updated))
	}

	p.updated[0].existing.update(
		p.updated[0].update,
		mt(1),
	)

	if stopTimes[0].StopID != "scheduled-platform-A" {
		t.Errorf(
			"scheduled StopID changed: %q",
			stopTimes[0].StopID,
		)
	}

	if stopTimes[0].AssignedStopID == nil ||
		*stopTimes[0].AssignedStopID != assignedID {
		t.Error("assigned StopID was not stored")
	}
}

func TestCreatePartitionSkipsInvalidAssignedStopIdentity(t *testing.T) {
	sequence := uint32(3)

	update := gtfs.StopTimeUpdate{
		StopSequence:   &sequence,
		StopID:         ptr("platform-C"),
		AssignedStopID: ptr("platform-B"),
	}

	p := createPartition(nil, []gtfs.StopTimeUpdate{update})

	if len(p.updated) != 0 {
		t.Errorf("got %d updated stops, want 0", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestTripUpdateAppliesMetadataWithInvalidStopIdentity(t *testing.T) {
	sequence1 := uint32(1)
	sequence2 := uint32(2)

	originalObserved := mt(0)

	trip := Trip{
		StopTimes: []StopTime{
			{StopID: "A", StopSequence: &sequence1},
			{StopID: "B", StopSequence: &sequence2},
		},
		LastObserved:        originalObserved,
		NumUpdates:          5,
		NumScheduleChanges:  2,
		NumScheduleRewrites: 1,
	}

	update := gtfs.Trip{
		ID: gtfs.TripID{
			ID:          tripID1,
			RouteID:     routeID1,
			DirectionID: gtfs.DirectionID_True,
			StartTime:   100 * time.Second,
			StartDate:   mt(0),
		},
		Vehicle: &gtfs.Vehicle{
			ID: &gtfs.VehicleID{
				ID: trainID1,
			},
		},
		StopTimeUpdates: []gtfs.StopTimeUpdate{
			{
				StopID:       ptr("B"),
				StopSequence: &sequence1,
			},
		},
	}

	trip.update(&update, mt(1))

	if len(trip.StopTimes) != 2 {
		t.Fatalf("got %d stop times, want 2", len(trip.StopTimes))
	}

	if trip.StopTimes[0].StopID != "A" ||
		trip.StopTimes[1].StopID != "B" {
		t.Fatal("existing stop IDs were modified")
	}

	if trip.NumUpdates != 6 {
		t.Errorf("NumUpdates = %d, want 6", trip.NumUpdates)
	}

	if !trip.LastObserved.Equal(mt(1)) {
		t.Error("LastObserved was not updated")
	}

	if trip.VehicleID != trainID1 {
		t.Errorf("VehicleID = %q, want %q",
			trip.VehicleID, trainID1)
	}

	if trip.NumScheduleChanges != 2 ||
		trip.NumScheduleRewrites != 1 {
		t.Error("schedule counters changed after invalid update")
	}
}

func TestAssignedStopUpdateMatchesBySequenceWithoutStopID(t *testing.T) {
	sequence := uint32(3)
	assignedID := "platform-B"

	stopTimes := []StopTime{
		{
			StopID:       "scheduled-platform-A",
			StopSequence: &sequence,
		},
	}

	update := gtfs.StopTimeUpdate{
		StopSequence:   &sequence,
		AssignedStopID: &assignedID,
	}

	p := createPartition(
		stopTimes,
		[]gtfs.StopTimeUpdate{update},
	)

	if len(p.updated) != 1 {
		t.Fatalf("got %d updated stops, want 1", len(p.updated))
	}

	p.updated[0].existing.update(
		p.updated[0].update,
		mt(1),
	)

	if stopTimes[0].StopID != "scheduled-platform-A" {
		t.Errorf("scheduled StopID changed")
	}

	if stopTimes[0].AssignedStopID == nil ||
		*stopTimes[0].AssignedStopID != assignedID {
		t.Error("assigned StopID was not stored")
	}
}

func TestCreatePartitionMatchesRepeatedStopIDsAfterAnchor(t *testing.T) {
	stopTimes := []StopTime{
		{StopID: "A"},
		{StopID: "B"},
		{StopID: "C"},
		{StopID: "A"},
	}

	updates := []gtfs.StopTimeUpdate{
		{StopID: ptr("B")},
		{StopID: ptr("C")},
		{StopID: ptr("A")},
	}

	p := createPartition(stopTimes, updates)

	if len(p.past) != 1 {
		t.Fatalf("got %d past stops, want 1", len(p.past))
	}

	if len(p.updated) != 3 {
		t.Fatalf("got %d updated stops, want 3", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Fatalf("got %d new stops, want 0", len(p.new))
	}
}

func TestCreatePartitionPreservesValidUpdatesAroundInvalidUpdate(t *testing.T) {
	sequence1 := uint32(1)
	sequence2 := uint32(2)
	sequence3 := uint32(3)

	stopTimes := []StopTime{
		{StopID: "A", StopSequence: &sequence1},
		{StopID: "B", StopSequence: &sequence2},
		{StopID: "C", StopSequence: &sequence3},
	}

	updates := []gtfs.StopTimeUpdate{
		{
			StopID:       ptr("A"),
			StopSequence: &sequence1,
		},
		{
			StopID:       ptr("WRONG"),
			StopSequence: &sequence2,
		},
		{
			StopID:       ptr("C"),
			StopSequence: &sequence3,
		},
	}

	p := createPartition(stopTimes, updates)

	if len(p.updated) != 1 {
		t.Fatalf("got %d updated stops, want 1", len(p.updated))
	}

	if len(p.new) != 1 {
		t.Fatalf("got %d new stops, want 1", len(p.new))
	}

	if *p.updated[0].update.StopID != "A" {
		t.Errorf("updated stop ID = %q, want A",
			*p.updated[0].update.StopID)
	}

	if *p.new[0].StopID != "C" {
		t.Errorf("new stop ID = %q, want C", *p.new[0].StopID)
	}
}

func TestCreatePartitionSkipsAssignedStopUpdateWithoutSequence(t *testing.T) {
	update := gtfs.StopTimeUpdate{
		StopID:         ptr("platform-A"),
		AssignedStopID: ptr("platform-B"),
	}

	p := createPartition(
		nil,
		[]gtfs.StopTimeUpdate{update},
	)

	if len(p.updated) != 0 {
		t.Errorf("got %d updated stops, want 0", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestNewTripInitializesWithInvalidStopIdentity(t *testing.T) {

	trip := Trip{}

	update := gtfs.Trip{
		ID: gtfs.TripID{
			ID:          tripID1,
			RouteID:     routeID1,
			DirectionID: gtfs.DirectionID_True,
			StartTime:   100 * time.Second,
			StartDate:   mt(0),
		},
		Vehicle: &gtfs.Vehicle{
			ID: &gtfs.VehicleID{
				ID: trainID1,
			},
		},
		StopTimeUpdates: []gtfs.StopTimeUpdate{
			{
				StopID:         ptr("platform-A"),
				AssignedStopID: ptr("platform-B"),
			},
		},
	}

	trip.update(&update, mt(1))

	if !trip.IsAssigned {
		t.Error("trip should be assigned")
	}

	if trip.TripID != tripID1 {
		t.Errorf("TripID = %q, want %q", trip.TripID, tripID1)
	}

	if trip.VehicleID != trainID1 {
		t.Errorf("VehicleID = %q, want %q", trip.VehicleID, trainID1)
	}

	if trip.NumUpdates != 1 {
		t.Errorf("NumUpdates = %d, want 1", trip.NumUpdates)
	}

	if !trip.LastObserved.Equal(mt(1)) {
		t.Error("LastObserved was not updated")
	}

	if len(trip.StopTimes) != 0 {
		t.Errorf("got %d stop times, want 0", len(trip.StopTimes))
	}
}

func testTripWithStopIDs(stopIDs ...string) gtfs.Trip {
	updates := make([]gtfs.StopTimeUpdate, 0, len(stopIDs))

	for _, stopID := range stopIDs {
		updates = append(updates, gtfs.StopTimeUpdate{
			StopID: ptr(stopID),
		})
	}

	trip := gtfs.Trip{
		ID: gtfs.TripID{
			ID:          tripID1,
			RouteID:     routeID1,
			DirectionID: gtfs.DirectionID_True,
			StartTime:   100 * time.Second,
			StartDate:   mt(0),
		},
		Vehicle: &gtfs.Vehicle{
			ID: &gtfs.VehicleID{
				ID: trainID1,
			},
		},
	}

	return addStopTimes(trip, updates...)
}

func TestJournalRepeatedFullScheduleDoesNotRewrite(t *testing.T) {
	var feeds []*gtfs.Realtime

	for i := int64(0); i < 5; i++ {
		feeds = append(feeds, &gtfs.Realtime{
			CreatedAt: mt(i),
			Trips: []gtfs.Trip{
				testTripWithStopIDs("A", "B", "C", "A"),
			},
		})
	}

	journal := BuildJournal(
		&testGtfsrtSource{feeds: feeds},
		time.Unix(0, 0),
		time.Unix(10000, 0),
	)

	if len(journal.Trips) != 1 {
		t.Fatalf("got %d trips, want 1", len(journal.Trips))
	}

	trip := journal.Trips[0]

	if len(trip.StopTimes) != 4 {
		t.Fatalf("got %d stop times, want 4", len(trip.StopTimes))
	}

	if trip.NumScheduleRewrites != 0 {
		t.Errorf(
			"NumScheduleRewrites = %d, want 0",
			trip.NumScheduleRewrites,
		)
	}

	if trip.NumScheduleChanges != 0 {
		t.Errorf(
			"NumScheduleChanges = %d, want 0",
			trip.NumScheduleChanges,
		)
	}

	if trip.NumUpdates != 5 {
		t.Errorf("NumUpdates = %d, want 5", trip.NumUpdates)
	}
}

func TestJournalRepeatedStopIDWithNewOccurrence(t *testing.T) {
	source := &testGtfsrtSource{
		feeds: []*gtfs.Realtime{
			{
				CreatedAt: mt(0),
				Trips: []gtfs.Trip{
					testTripWithStopIDs("A", "B", "C"),
				},
			},
			{
				CreatedAt: mt(1),
				Trips: []gtfs.Trip{
					testTripWithStopIDs("A", "B", "C", "A"),
				},
			},
		},
	}

	journal := BuildJournal(
		source,
		time.Unix(0, 0),
		time.Unix(10000, 0),
	)

	if len(journal.Trips) != 1 {
		t.Fatalf("got %d trips, want 1", len(journal.Trips))
	}

	trip := journal.Trips[0]

	if len(trip.StopTimes) != 4 {
		t.Fatalf("got %d stop times, want 4", len(trip.StopTimes))
	}

	if diff := cmp.Diff(
		[]string{"A", "B", "C", "A"},
		[]string{
			trip.StopTimes[0].StopID,
			trip.StopTimes[1].StopID,
			trip.StopTimes[2].StopID,
			trip.StopTimes[3].StopID,
		},
	); diff != "" {
		t.Errorf("stop IDs mismatch (-want +got):\n%s", diff)
	}

	if trip.NumScheduleRewrites != 0 {
		t.Errorf(
			"NumScheduleRewrites = %d, want 0",
			trip.NumScheduleRewrites,
		)
	}

	if trip.NumScheduleChanges != 1 {
		t.Errorf(
			"NumScheduleChanges = %d, want 1",
			trip.NumScheduleChanges,
		)
	}

	if trip.NumUpdates != 2 {
		t.Errorf("NumUpdates = %d, want 2", trip.NumUpdates)
	}
}

func TestCreatePartitionFallsBackToFirstRepeatedStopID(t *testing.T) {
	stopTimes := []StopTime{
		{StopID: "A"},
		{StopID: "B"},
		{StopID: "C"},
		{StopID: "A"},
	}

	updates := []gtfs.StopTimeUpdate{
		{StopID: ptr("A")},
	}

	p := createPartition(stopTimes, updates)

	if len(p.past) != 0 {
		t.Errorf("got %d past stops, want 0", len(p.past))
	}

	if len(p.updated) != 1 {
		t.Errorf("got %d updated stops, want 1", len(p.updated))
	}

	if len(p.new) != 0 {
		t.Errorf("got %d new stops, want 0", len(p.new))
	}
}

func TestJournalKeepsDuplicateRunHistorySeparate(t *testing.T) {
	day := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	run := func(id, stopID string) gtfs.Trip {
		trip := testTripWithStopIDs(stopID)
		trip.ID.StartDate = day
		trip.ID.ScheduleRelationship = gtfsrt.TripDescriptor_DUPLICATED
		trip.TripProperties = &gtfsrt.TripUpdate_TripProperties{
			TripId: ptr(id), StartDate: ptr("20261224"), StartTime: ptr("25:15:00"),
		}
		trip.Vehicle.ID.ID = id + "-vehicle"
		return trip
	}
	first, second := run("run-a", "stop-a"), run("run-b", "stop-b")
	source := &testGtfsrtSource{feeds: []*gtfs.Realtime{
		{CreatedAt: day, Trips: []gtfs.Trip{first, second}},
		{CreatedAt: day.Add(time.Minute), Trips: []gtfs.Trip{first, second}},
	}}
	result := BuildJournal(source, day, day.Add(48*time.Hour))
	if len(result.Trips) != 2 {
		t.Fatalf("got %d trips, want one history per duplicate run", len(result.Trips))
	}
	for i, want := range []gtfs.Trip{first, second} {
		got := result.Trips[i]
		if got.TripID != want.TripProperties.GetTripId() ||
			!got.StartTime.Equal(day.Add(25*time.Hour+15*time.Minute)) ||
			got.VehicleID != want.Vehicle.ID.ID || got.NumUpdates != 2 ||
			len(got.StopTimes) != 1 || got.StopTimes[0].StopID != *want.StopTimeUpdates[0].StopID {
			t.Errorf("duplicate run history does not match %q: %+v", want.TripProperties.GetTripId(), got)
		}
	}
	if result.Trips[0].TripUID == result.Trips[1].TripUID {
		t.Error("duplicate runs must have distinct UIDs")
	}
}

func TestJournalKeepsStopsWhenPredictionsMoveBeyondLastVisit(t *testing.T) {
	first := testTripWithStopIDs("A", "B")
	first.StopTimeUpdates[0].StopSequence = ptr(uint32(10))
	first.StopTimeUpdates[1].StopSequence = ptr(uint32(20))
	next := testTripWithStopIDs("A")
	next.StopTimeUpdates[0].StopSequence = ptr(uint32(30))
	j := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{
		{CreatedAt: mt(1), Trips: []gtfs.Trip{first}},
		{CreatedAt: mt(2), Trips: []gtfs.Trip{next}},
	}}, time.Unix(0, 0), time.Unix(10000, 0))
	if len(j.Trips) != 1 || len(j.Trips[0].StopTimes) != 3 {
		t.Fatalf("want three visits across two snapshots, got %+v", j.Trips)
	}
	trip := j.Trips[0]
	for i, visit := range trip.StopTimes {
		if *visit.StopSequence != uint32(10*(i+1)) {
			t.Errorf("visit %d has sequence %d", i, *visit.StopSequence)
		}
		if i < 2 && (visit.MarkedPast == nil || !visit.MarkedPast.Equal(mt(2))) {
			t.Errorf("visit %d was not marked past on the second snapshot", i)
		}
	}
	if trip.StopTimes[2].MarkedPast != nil || trip.NumScheduleRewrites != 0 {
		t.Errorf("advancing to the third visit counted as a rewrite or completion: %+v", trip)
	}
}
