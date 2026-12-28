package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestFormatAlertPreservesUTF8(t *testing.T) {
	header := strings.Repeat("A", 99) + "é"
	output := formatAlert(gtfs.Alert{Header: []gtfs.AlertText{{Text: header}}}, 0)
	if !utf8.ValidString(output) || !strings.Contains(output, header) {
		t.Fatalf("alert header was split at a byte boundary: %q", output)
	}
}

func TestRealtimeCommandSelectsAlertLanguage(t *testing.T) {
	message := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: proto.String("rider-advisory"),
			Alert: &gtfsrt.Alert{HeaderText: &gtfsrt.TranslatedString{Translation: []*gtfsrt.TranslatedString_Translation{
				{Language: proto.String("en"), Text: proto.String("Elevator closed")},
				{Language: proto.String("fr"), Text: proto.String("Ascenseur fermé pour travaux")},
			}}},
		}},
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "alerts.pb")
	if err := os.WriteFile(file, wire, 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	app := newApp()
	app.Writer, app.ErrWriter = &output, &output
	err = app.Run([]string{"gtfs", "realtime", "--language", "de", "--language", "fr-CA", file})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Ascenseur fermé pour travaux") ||
		strings.Contains(output.String(), "Elevator closed") {
		t.Fatalf("unexpected localized alert output: %q", output.String())
	}
}
