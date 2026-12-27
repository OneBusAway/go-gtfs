package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestJournalCommandReportsSkippedSnapshot(t *testing.T) {
	input := t.TempDir()
	output := t.TempDir()
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{"broken.pb": {0xff}, "valid.pb": wire} {
		if err := os.WriteFile(filepath.Join(input, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var stderr bytes.Buffer
	app := newApp()
	app.ErrWriter = &stderr
	if err := app.Run([]string{"gtfs", "journal", "--output", output, input}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "Skipped 0 unreadable and 1 invalid realtime snapshots.") {
		t.Errorf("journal diagnostics = %q, want one skipped invalid snapshot", stderr.String())
	}
	for _, filename := range []string{"trips.csv", "stop_times.csv"} {
		if _, err := os.Stat(filepath.Join(output, filename)); err != nil {
			t.Errorf("journal did not export %s: %v", filename, err)
		}
	}
}
