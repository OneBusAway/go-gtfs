package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
)

func TestRealtimeAlertSpeech(t *testing.T) {
	wantHeader := []gtfs.AlertText{{Text: "Station Five closed", Language: "en"}, {Text: "Station cinq fermee", Language: "fr"}}
	speech := spokenAlertText(wantHeader[0].Text, "en")
	speech.Translation = append(speech.Translation, spokenAlertText(wantHeader[1].Text, "fr").Translation...)
	alert := &gtfsrt.Alert{
		InformedEntity:     []*gtfsrt.EntitySelector{{RouteId: ptr("R")}},
		HeaderText:         spokenAlertText("Stn. 5 closed", "en"),
		DescriptionText:    spokenAlertText("Use Stn. 6", "en"),
		TtsHeaderText:      speech,
		TtsDescriptionText: spokenAlertText("Use Station Six", "en"),
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		{Id: ptr("a1"), Alert: alert},
		{Id: ptr("a2"), Alert: &gtfsrt.Alert{HeaderText: alert.HeaderText, DescriptionText: alert.DescriptionText, InformedEntity: alert.InformedEntity}},
	}, nil)
	if diff := cmp.Diff(wantHeader, got.Alerts[0].TTSHeader); diff != "" {
		t.Errorf("TTS header (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]gtfs.AlertText{{Text: "Use Station Six", Language: "en"}}, got.Alerts[0].TTSDescription); diff != "" {
		t.Errorf("TTS description (-want +got):\n%s", diff)
	}
	if got.Alerts[0].Header[0].Text != "Stn. 5 closed" ||
		got.Alerts[1].TTSHeader != nil || got.Alerts[1].TTSDescription != nil {
		t.Error("visible header changed or omitted TTS fields became populated")
	}
}

func spokenAlertText(text, language string) *gtfsrt.TranslatedString {
	return &gtfsrt.TranslatedString{Translation: []*gtfsrt.TranslatedString_Translation{
		{Text: ptr(text), Language: ptr(language)},
	}}
}
