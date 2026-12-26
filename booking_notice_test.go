package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestParseStaticRejectsUnusableSameDayBookingNotices(t *testing.T) {
	data := newFlexZipBuilder().add("booking_rules.txt",
		"booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_duration_max",
		"valid,1,60,180",
		"zero,1,0,",
		"omitted,1,,120",
		"bad-minimum,1,soon,120",
		"negative,1,-30,120",
		"reversed,1,90,30",
		"malformed,1,30,soon",
	).add("stop_times.txt", flexStopTimesHeader,
		"trip_id,1,stop_1,,,,,,,2,0,reversed,,",
	).build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.BookingRules) != 3 || feed.BookingRules[0].Id != "valid" || feed.BookingRules[1].Id != "zero" || feed.BookingRules[2].Id != "omitted" {
		t.Errorf("expected only the usable booking rules, got %+v", feed.BookingRules)
	}
	if got := feed.Trips[0].StopTimes[0].PickupBookingRule(); got != nil {
		t.Errorf("stop time links to unusable rule %q", got.Id)
	}
	invalid := map[string]bool{}
	for _, warning := range feed.Warnings {
		if item, ok := warning.Kind.(warnings.BookingRuleInvalid); ok {
			invalid[item.BookingRuleID] = true
		}
	}
	for _, id := range []string{"bad-minimum", "negative", "reversed", "malformed"} {
		if !invalid[id] {
			t.Errorf("booking rule %q was not reported as invalid", id)
		}
	}
}
