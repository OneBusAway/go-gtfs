package gtfs

import (
	"testing"
	"time"
)

func TestParseStartDateRejectsOutOfRangeDates(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"20240229", true},
		{"20261399", false},
		{"20260231", false},
		{"20260001", false},
		{"20260100", false},
	} {
		got, _ := parseStartDate(&tc.in, time.UTC)
		if got != tc.want {
			t.Errorf("parseStartDate(%q) ok = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseStartTimeRejectsOutOfRangeMinutesAndSeconds(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"25:30:00", true},
		{"10:75:00", false},
		{"10:00:60", false},
	} {
		got, _ := parseStartTime(&tc.in)
		if got != tc.want {
			t.Errorf("parseStartTime(%q) ok = %v, want %v", tc.in, got, tc.want)
		}
	}
}
