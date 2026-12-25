package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeAlertClassification(t *testing.T) {
	alert := &gtfsrt.Alert{
		InformedEntity:  []*gtfsrt.EntitySelector{{RouteId: ptr("R")}},
		HeaderText:      disruptionAlertText("Disruption", "en"),
		DescriptionText: disruptionAlertText("Allow extra time", "en"),
		SeverityLevel:   gtfsrt.Alert_SEVERE.Enum(),
		Cause:           gtfsrt.Alert_WEATHER.Enum(),
		Effect:          gtfsrt.Alert_SIGNIFICANT_DELAYS.Enum(),
		CauseDetail:     disruptionAlertText("Ice on the tracks", "en"),
		EffectDetail:    disruptionAlertText("Trains run every 30 minutes", "en"),
	}
	absent := proto.CloneOf(alert)
	absent.SeverityLevel, absent.CauseDetail, absent.EffectDetail = nil, nil, nil
	unknown := proto.CloneOf(absent)
	unknown.SeverityLevel = gtfsrt.Alert_UNKNOWN_SEVERITY.Enum()
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		{Id: ptr("a"), Alert: alert}, {Id: ptr("b"), Alert: absent}, {Id: ptr("c"), Alert: unknown},
	}, nil)
	if got.Alerts[0].SeverityLevel == nil || *got.Alerts[0].SeverityLevel != gtfsrt.Alert_SEVERE ||
		got.Alerts[1].SeverityLevel != nil || got.Alerts[2].SeverityLevel == nil ||
		*got.Alerts[2].SeverityLevel != gtfsrt.Alert_UNKNOWN_SEVERITY {
		t.Fatalf("unexpected severity values: %v, %v, %v", got.Alerts[0].SeverityLevel, got.Alerts[1].SeverityLevel, got.Alerts[2].SeverityLevel)
	}
	if diff := cmp.Diff([]gtfs.AlertText{{Text: "Ice on the tracks", Language: "en"}}, got.Alerts[0].CauseDetail); diff != "" {
		t.Errorf("cause detail (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]gtfs.AlertText{{Text: "Trains run every 30 minutes", Language: "en"}}, got.Alerts[0].EffectDetail); diff != "" {
		t.Errorf("effect detail (-want +got):\n%s", diff)
	}
}

func disruptionAlertText(text, language string) *gtfsrt.TranslatedString {
	return &gtfsrt.TranslatedString{Translation: []*gtfsrt.TranslatedString_Translation{
		{Text: ptr(text), Language: ptr(language)},
	}}
}
