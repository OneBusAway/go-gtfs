package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
)

func TestRealtimeAlertImages(t *testing.T) {
	alert := &gtfsrt.Alert{
		InformedEntity:  []*gtfsrt.EntitySelector{{RouteId: ptr("R")}},
		HeaderText:      alertMediaText("Detour", "en"),
		DescriptionText: alertMediaText("Buses use Oak Street", "en"),
		Image: &gtfsrt.TranslatedImage{LocalizedImage: []*gtfsrt.TranslatedImage_LocalizedImage{
			{Url: ptr("https://example.com/detour-en.png"), MediaType: ptr("image/png"), Language: ptr("en")},
			{Url: ptr("https://example.com/detour-fr.png"), MediaType: ptr("image/png"), Language: ptr("fr")},
		}},
		ImageAlternativeText: alertMediaText("Detour via Oak Street", "en"),
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("alert"), Alert: alert}}, nil)
	want := []gtfs.AlertImage{
		{URL: "https://example.com/detour-en.png", MediaType: "image/png", Language: "en"},
		{URL: "https://example.com/detour-fr.png", MediaType: "image/png", Language: "fr"},
	}
	if diff := cmp.Diff(want, got.Alerts[0].Images); diff != "" {
		t.Errorf("images (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]gtfs.AlertText{{Text: "Detour via Oak Street", Language: "en"}}, got.Alerts[0].ImageAlternativeText); diff != "" {
		t.Errorf("alternative text (-want +got):\n%s", diff)
	}
}

func alertMediaText(text, language string) *gtfsrt.TranslatedString {
	return &gtfsrt.TranslatedString{Translation: []*gtfsrt.TranslatedString_Translation{
		{Text: ptr(text), Language: ptr(language)},
	}}
}
