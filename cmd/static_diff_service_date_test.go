package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

func TestStaticDiffCommandForServiceDate(t *testing.T) {
	before := writeStaticDiffFixture(t, false)
	after := writeStaticDiffFixture(t, true)
	for _, tc := range []struct {
		date    string
		add     []string
		remove  []string
		changed []string
	}{
		{"2026-12-24", []string{"added"}, []string{"removed"}, []string{"frequencies", "rerouted", "shifted"}},
		{"2026-12-25", []string{"added"}, []string{"calendar-only", "removed"}, []string{"frequencies", "rerouted", "shifted"}},
		{"2026-12-26", []string{"added", "calendar-only"}, []string{"removed"}, []string{"frequencies", "rerouted", "shifted"}},
		{"2026-12-27", []string{}, []string{}, []string{}},
	} {
		t.Run(tc.date, func(t *testing.T) {
			var output bytes.Buffer
			app := newApp()
			app.Writer, app.ErrWriter = &output, &output
			if err := app.Run([]string{"gtfs", "diff-static", "--date", tc.date, before, after}); err != nil {
				t.Fatalf("date-filtered diff failed: %v", err)
			}
			var result staticScheduleDiff
			if err := json.Unmarshal(output.Bytes(), &result); err != nil {
				t.Fatalf("decode %q: %v", output.String(), err)
			}
			var ids []string
			for _, trip := range result.Changed {
				ids = append(ids, trip.ID)
			}
			if result.ServiceDate != tc.date || !slices.Equal(result.Added, tc.add) || !slices.Equal(result.Removed, tc.remove) || !slices.Equal(ids, tc.changed) {
				t.Errorf("got added %v, removed %v, changed %v; want %v, %v, %v",
					result.Added, result.Removed, ids, tc.add, tc.remove, tc.changed)
			}
		})
	}
	t.Run("invalid date", func(t *testing.T) {
		var output bytes.Buffer
		app := newApp()
		app.Writer, app.ErrWriter = &output, &output
		if err := app.Run([]string{"gtfs", "diff-static", "--date", "2026-02-30", before, after}); err == nil || output.Len() != 0 {
			t.Fatalf("invalid date returned %q and error %v", output.String(), err)
		}
	})
}
