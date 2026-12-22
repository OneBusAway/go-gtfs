package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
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

func TestCreatePartitionRejectsConflictingIdentity(t *testing.T) {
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

	if len(p.updated) != 0 {
		t.Fatalf("conflicting identity unexpectedly matched %d stops",
			len(p.updated))
	}

	if len(p.new) != 1 {
		t.Fatalf("got %d new stops, want 1", len(p.new))
	}
}
