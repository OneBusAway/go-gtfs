package gtfs

import (
	"testing"

	"github.com/google/go-cmp/cmp"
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
	if diff := cmp.Diff([]string{"stops"}, out.UnusableLicenseTables); diff != "" {
		t.Errorf("unusable declarations (-want +got):\n%s", diff)
	}
}

func TestStaticFeedLicenseFallback(t *testing.T) {
	const header = "licensed_table_name,license_spdx_id,custom_license_url"
	for _, tc := range []struct {
		name     string
		rows     []string
		licenses []License
		unusable []string
	}{
		{
			name:     "unusable declaration remains distinct from an absent one",
			rows:     []string{",CC-BY-4.0,", "stops,,", "routes,MIT,https://example.com/conflict", "stops,,"},
			licenses: []License{{SPDXID: "CC-BY-4.0"}},
			unusable: []string{"routes", "stops"},
		},
		{
			name:     "usable declaration wins on either side of an invalid row",
			rows:     []string{",,", "stops,,", "stops,MIT,", "routes,MIT,", "routes,,"},
			licenses: []License{{TableName: "stops", SPDXID: "MIT"}, {TableName: "routes", SPDXID: "MIT"}},
			unusable: []string{""},
		},
		{
			name: "unreadable file discards all partial license information",
			rows: []string{",CC-BY-4.0,", "stops,,", "wrong,field,count,here"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			feed := newZipBuilderWithDefaults().add("licenses.txt", append([]string{header}, tc.rows...)...).build()
			out, err := ParseStatic(feed, ParseStaticOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.licenses, out.Licenses); diff != "" {
				t.Errorf("usable declarations (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.unusable, out.UnusableLicenseTables); diff != "" {
				t.Errorf("unusable declarations (-want +got):\n%s", diff)
			}
		})
	}
}
