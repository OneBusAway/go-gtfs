package gtfs

import (
	"testing"
)

func TestInvertedFeedInfoDates(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("feed_info.txt",
		"feed_publisher_name,feed_publisher_url,feed_lang,feed_start_date,feed_end_date,feed_version",
		"Metro,https://example.com,en,20260110,20260101,winter").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if out.FeedInfo == nil || out.FeedInfo.Version != "winter" || out.FeedInfo.StartDate != nil || out.FeedInfo.EndDate != nil || len(out.Warnings) != 1 {
		t.Fatalf("want usable metadata and an unset coverage range with warning, got %+v and %v", out.FeedInfo, out.Warnings)
	}
}
