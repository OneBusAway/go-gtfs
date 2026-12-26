package gtfs

import (
	"bytes"
	"testing"
)

func TestConfiguredAgencyFallbackSurvivesRenaming(t *testing.T) {
	for _, row := range []struct{ csv, want string }{{",Metro", "stable"}, {",New Metro", "stable"}, {"feed,Metro", "feed"}} {
		data := newZipBuilderWithDefaults().add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", row.csv+",https://example.org,UTC").build()
		opts := ParseStaticOptions{DefaultAgencyID: "stable"}
		full, err := ParseStatic(data, opts)
		if err != nil {
			t.Fatal(err)
		}
		stream, err := ParseStaticStream(bytes.NewReader(data), int64(len(data)), opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, feed := range []*Static{full, stream.Static} {
			if len(feed.Routes) != 1 || feed.Routes[0].Agency.Id != row.want || feed.Routes[0].Agency != &feed.Agencies[0] {
				t.Errorf("agency=%+v, want %s", feed.Agencies, row.want)
			}
		}
	}
}
