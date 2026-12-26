package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestJournalCLIUsesSelectedExtension(t *testing.T) {
	dir := t.TempDir()
	message := &gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0"), Timestamp: proto.Uint64(1590973200)}, Entity: []*gtfsrt.FeedEntity{{Id: proto.String("report"), TripUpdate: &gtfsrt.TripUpdate{
		Trip: &gtfsrt.TripDescriptor{TripId: proto.String("trip"), RouteId: proto.String("M"), StartDate: proto.String("20200601"), StartTime: proto.String("01:00:00")}, Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String("bus")}, StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{StopId: proto.String("M11N")}}}}}}
	data, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "feed.pb"), data, 0600); err != nil {
		t.Fatal(err)
	}
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	for _, tc := range []struct{ extension, want string }{{"", "M11N"}, {"nycttrips", "M11S"}} {
		out := t.TempDir()
		os.Args = []string{"gtfs", "--extension", tc.extension, "journal", "--output", out, dir}
		main()
		f, err := os.Open(filepath.Join(out, "stop_times.csv"))
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(f).ReadAll()
		if closeErr := f.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 2 || rows[1][1] != tc.want {
			t.Errorf("extension %q: rows=%v, want stop %s", tc.extension, rows, tc.want)
		}
	}
}
