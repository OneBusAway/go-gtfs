package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestSelectAlertImageFromParsedFeed(t *testing.T) {
	alert := &gtfsrt.Alert{
		InformedEntity:  []*gtfsrt.EntitySelector{{RouteId: ptr("R")}},
		HeaderText:      alertMediaText("Detour", "en"),
		DescriptionText: alertMediaText("Buses use Oak Street", "en"),
		Image: &gtfsrt.TranslatedImage{LocalizedImage: []*gtfsrt.TranslatedImage_LocalizedImage{
			{Url: ptr("https://example.com/detour-en.png"), MediaType: ptr("image/png"), Language: ptr("en")},
			{Url: ptr("https://example.com/detour-fr.png"), MediaType: ptr("image/png"), Language: ptr("fr")},
			{Url: ptr("https://example.com/detour-fr-ca.webp"), MediaType: ptr("image/webp"), Language: ptr("fr-CA")},
			{Url: ptr("https://example.com/detour.png"), MediaType: ptr("image/png")},
		}},
	}
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("alert"), Alert: alert}}, nil)
	images := feed.Alerts[0].Images
	for _, test := range []struct {
		desc        string
		preferences []string
		images      []gtfs.AlertImage
		filename    string
		mediaType   string
	}{
		{"full tag", []string{"FR-ca", "en"}, images, "detour-fr-ca.webp", "image/webp"},
		{"regional fallback", []string{"fr-BE", "en"}, images, "detour-fr.png", "image/png"},
		{"feed language", []string{"de", "en"}, images, "detour-en.png", "image/png"},
		{"untagged", []string{"de"}, images, "detour.png", "image/png"},
		{"first image", []string{"de"}, images[:3], "detour-en.png", "image/png"},
	} {
		t.Run(test.desc, func(t *testing.T) {
			image, ok := gtfs.SelectAlertImage(test.images, test.preferences...)
			if !ok || image.URL != "https://example.com/"+test.filename || image.MediaType != test.mediaType {
				t.Fatalf("image = %+v, %t; want %s of type %s", image, ok, test.filename, test.mediaType)
			}
		})
	}
	if _, ok := gtfs.SelectAlertImage(nil, "fr"); ok {
		t.Fatal("selected an image from an empty media list")
	}
}
