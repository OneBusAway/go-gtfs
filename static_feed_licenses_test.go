package gtfs

import (
	"testing"
)

func TestStaticFeedLicenses(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("licenses.txt", "licensed_table_name,license_spdx_id,custom_license_url",
		",CC-BY-4.0,", "shapes,,https://example.com/shape-license", "shapes,MIT,",
		"stops,MIT,https://example.com/contradictory").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Licenses) != 2 || out.Licenses[0].TableName != "" || out.Licenses[0].SPDXID != "CC-BY-4.0" ||
		out.Licenses[1].TableName != "shapes" || out.Licenses[1].CustomURL != "https://example.com/shape-license" || len(out.Warnings) != 2 {
		t.Fatalf("want the feed license and shapes override with two warnings, got %+v and %v", out.Licenses, out.Warnings)
	}
}
