package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestFlexStopsKeepFirstUsableBookingRule(t *testing.T) {
	feed, err := ParseStatic(newFlexZipBuilder().add("booking_rules.txt",
		"booking_rule_id,booking_type,prior_notice_duration_min,phone_number",
		"pickup,9,,",
		"pickup,1,60,555-0100",
		"pickup,1,30,555-0101",
	).add("stop_times.txt", flexStopTimesHeader,
		"trip_id,1,stop_1,,,,,,,2,0,pickup,,",
	).build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rule := feed.Trips[0].StopTimes[0].PickupBookingRule()
	if rule == nil || rule.PhoneNumber != "555-0100" || rule.PriorNoticeDurationMin == nil || *rule.PriorNoticeDurationMin != 60 {
		t.Errorf("resolved rule = %+v, want first usable phone and 60 minutes of notice", rule)
	}
	if len(feed.BookingRules) != 1 {
		t.Errorf("got %d booking rules, want 1", len(feed.BookingRules))
	}
	want := warnings.BookingRuleInvalid{BookingRuleID: "pickup", Reason: "duplicate booking_rule_id"}
	for _, warning := range feed.Warnings {
		if warning.Kind == want {
			return
		}
	}
	t.Errorf("warnings = %+v, want %v", feed.Warnings, want)
}
