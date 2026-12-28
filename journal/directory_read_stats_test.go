package journal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestDirectoryJournalSourceReportsSkippedSnapshots(t *testing.T) {
	dir := t.TempDir()
	put := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func(epoch uint64) []byte {
		t.Helper()
		wire, err := proto.Marshal(&gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{
			GtfsRealtimeVersion: proto.String("2.0"),
			Timestamp:           proto.Uint64(epoch),
		}})
		if err != nil {
			t.Fatal(err)
		}
		return wire
	}
	put("01.pb", []byte{0xff})
	put("02.pb", snapshot(1800000000))
	put("03.pb", snapshot(1800000030))
	put("04.pb", snapshot(1800000060))
	if err := os.Mkdir(filepath.Join(dir, "archive"), 0700); err != nil {
		t.Fatal(err)
	}

	source, err := NewDirectoryGtfsrtSourceWithOptions(dir, gtfs.ParseRealtimeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "03.pb")); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1800000000, 1800000060} {
		got := source.Next()
		if got == nil || got.CreatedAt.Unix() != want {
			t.Fatalf("snapshot = %+v, want timestamp %d", got, want)
		}
	}
	if got := source.Next(); got != nil {
		t.Fatalf("expected end of input, got %+v", got)
	}
	want := DirectoryReadStats{Parsed: 2, Unreadable: 1, Invalid: 1}
	if got := source.ReadStats(); got != want {
		t.Errorf("snapshot stats = %+v, want %+v", got, want)
	}
}
