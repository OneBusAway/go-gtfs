package gtfs

import (
	"slices"
	"strings"
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestStaticDuplicateCSVHeadings(t *testing.T) {
	for _, tc := range []struct {
		name        string
		header      string
		row         string
		wantColumns []string
	}{
		{"trailing empty headings", "stop_id,stop_name,,", "stop_id,Platform,,", nil},
		{"unused vendor heading", "stop_id,stop_name,vendor,vendor", "stop_id,Platform,x,y", nil},
		{"used required and optional headings", "stop_id, stop_id ,stop_name,stop_name", "stop_id,other,Platform,Other", []string{"stop_id", "stop_name"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			feed := newZipBuilderWithDefaults().add(string(constants.StopsFile), tc.header, tc.row).build()
			parsed, err := ParseStatic(feed, ParseStaticOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(parsed.Stops) != 1 || parsed.Stops[0].Id != "stop_id" || parsed.Stops[0].Name != "Platform" {
				t.Fatalf("expected the stop from the first named columns, got %+v", parsed.Stops)
			}

			var columns []string
			for _, warning := range parsed.Warnings {
				duplicate, ok := warning.Kind.(warnings.DuplicateColumns)
				if warning.File != constants.StopsFile || !ok {
					continue
				}
				if columns != nil {
					t.Fatal("expected a single duplicate-column warning for stops.txt")
				}
				columns = duplicate.Columns
				header := strings.Split(tc.header, ",")
				if warning.RowNumber != 0 || !slices.Equal(warning.HeaderContent, header) || !slices.Equal(warning.RowContent, header) {
					t.Errorf("expected a warning pointing to the header, got %+v", warning)
				}
			}
			if !slices.Equal(columns, tc.wantColumns) {
				t.Errorf("duplicate columns: got %v, want %v", columns, tc.wantColumns)
			}
		})
	}
}
