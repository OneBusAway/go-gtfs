package gtfs

import (
	"testing"
	"time"
)

func TestSameDayBookingWindowUsesElapsedNoticeAndServiceDate(t *testing.T) {
	file := newZipBuilderWithDefaults().add("booking_rules.txt",
		"booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_duration_max,prior_notice_start_day,prior_notice_start_time",
		"elapsed,1,60,240,,",
		"calendar,1,60,,1,17:00:00",
		"unusable,1,60,30,,",
		"min-only,1,60,,,",
	).build()
	feed, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	zone, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	serviceDate := time.Date(2026, time.March, 7, 0, 0, 0, 0, zone)
	pickup := time.Date(2026, time.March, 8, 3, 15, 0, 0, zone)
	closeAt := time.Date(2026, time.March, 8, 1, 15, 0, 0, zone)
	for _, tc := range []struct {
		id    string
		opens time.Time
		ok    bool
	}{
		{"elapsed", time.Date(2026, time.March, 7, 22, 15, 0, 0, zone), true},
		{"calendar", time.Date(2026, time.March, 6, 17, 0, 0, 0, zone), true},
		{"unusable", time.Time{}, false},
		{"min-only", time.Time{}, true},
	} {
		t.Run(tc.id, func(t *testing.T) {
			var rule BookingRule
			for _, candidate := range feed.BookingRules {
				if candidate.Id == tc.id {
					rule = candidate
					break
				}
			}
			if rule.Id == "" {
				t.Fatalf("fixture rule %q missing", tc.id)
			}
			got, ok := rule.SameDayBookingWindow(serviceDate, pickup)
			if ok != tc.ok || !got.OpensAt.Equal(tc.opens) || (ok && !got.ClosesAt.Equal(closeAt)) {
				t.Fatalf("got %+v, %t; want opening %v, closing %v, validity %t", got, ok, tc.opens, closeAt, tc.ok)
			}
		})
	}
}
