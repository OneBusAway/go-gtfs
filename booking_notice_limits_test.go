package gtfs

import "testing"

func TestImpossibleBookingNoticeDoesNotBecomeReservationWindow(t *testing.T) {
	data := newFlexZipBuilder().add("booking_rules.txt", "booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_duration_max,phone_number", "bad,1,60,10,555", "past,1,-5,20,555", "good,1,30,30,555").add("stop_times.txt", "trip_id,stop_sequence,stop_id,arrival_time,departure_time,pickup_booking_rule_id", "trip_id,0,stop_1,08:00:00,08:00:00,bad").build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Warnings) != 2 || len(feed.BookingRules) != 3 {
		t.Fatalf("rules=%v warnings=%v", feed.BookingRules, feed.Warnings)
	}
	for _, r := range feed.BookingRules[:2] {
		if r.PriorNoticeDurationMin != nil || r.PriorNoticeDurationMax != nil || r.PhoneNumber != "555" {
			t.Errorf("invalid bounds still available or contact missing: %+v", r)
		}
	}
	if good := feed.BookingRules[2]; good.PriorNoticeDurationMax == nil || *good.PriorNoticeDurationMax != 30 {
		t.Errorf("valid fixed notice lost: %+v", good)
	}
	if got := feed.Trips[0].StopTimes[0].Flex.PickupBookingRule; got != &feed.BookingRules[0] {
		t.Errorf("pickup contact now unreachable: %+v", got)
	}
}
