package journal

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestAssignedTripAcceptsUpdateWithoutVehicle(t *testing.T) {
	first := testTripWithStopIDs("platform")
	first.StopTimeUpdates[0].Arrival = &gtfs.StopTimeEvent{Time: mtp(10)}
	next := testTripWithStopIDs("platform")
	next.Vehicle = nil
	next.IsEntityInMessage = true
	next.StopTimeUpdates[0].Arrival = &gtfs.StopTimeEvent{Time: mtp(12)}
	j := BuildJournal(&testGtfsrtSource{feeds: []*gtfs.Realtime{{CreatedAt: mt(1), Trips: []gtfs.Trip{first}}, {CreatedAt: mt(2), Trips: []gtfs.Trip{next}}}}, time.Unix(0, 0), time.Unix(10000, 0))
	if len(j.Trips) != 1 {
		t.Fatal(j.Trips)
	}
	got := j.Trips[0]
	if got.VehicleID != trainID1 || !got.LastObserved.Equal(mt(2)) || !got.StopTimes[0].ArrivalTime.Equal(mt(12)) {
		t.Fatalf("stale trip: %+v", got)
	}
}

func TestDirectoryJournalKeepsAssignedNYCTPrediction(t *testing.T) {
	dir := t.TempDir()
	for i, filename := range []string{"001.pb", "002.pb"} {
		assigned := i == 0
		descriptor := &gtfsrt.TripDescriptor{TripId: ptr("trip"), RouteId: ptr("N"), StartDate: ptr("19700101"), StartTime: ptr("01:00:00")}
		nyct := &gtfsrt.NyctTripDescriptor{IsAssigned: &assigned}
		if assigned {
			nyct.TrainId = ptr("train")
		}
		proto.SetExtension(descriptor, gtfsrt.E_NyctTripDescriptor, nyct)
		feed := &gtfsrt.FeedMessage{
			Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0"), Timestamp: ptr(uint64(mt(int64(i + 1)).Unix()))},
			Entity: []*gtfsrt.FeedEntity{{Id: ptr("prediction"), TripUpdate: &gtfsrt.TripUpdate{
				Trip: descriptor,
				StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
					StopId: ptr("platform"), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Time: ptr(mt(int64(10 + i)).Unix())},
				}},
			}}},
		}
		data, err := proto.Marshal(feed)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filename), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	source, err := NewDirectoryGtfsrtSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	journal := BuildJournal(source, mt(0), mt(20))
	if len(journal.Trips) != 1 || len(journal.Trips[0].StopTimes) != 1 {
		t.Fatalf("expected one observed trip with one stop, got %+v", journal.Trips)
	}
	trip := journal.Trips[0]
	if trip.VehicleID != "train" || !trip.LastObserved.Equal(mt(1)) || !trip.StopTimes[0].ArrivalTime.Equal(mt(10)) {
		t.Fatalf("unassigned NYCT update replaced the assigned observation: %+v", trip)
	}
}
