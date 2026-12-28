package gtfs

import (
	"testing"
	"time"
)

func TestPriorDayBookingWindowRetainsCivilDayWhenMidnightIsSkipped(t *testing.T) {
	data := newZipBuilderWithDefaults().add("booking_rules.txt",
		"booking_rule_id,booking_type,prior_notice_last_day,prior_notice_last_time",
		"prior,2,1,17:00:00",
	).build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	travel := time.Date(2018, 11, 5, 0, 0, 0, 0, loc)
	want := time.Date(2018, 11, 4, 17, 0, 0, 0, loc)
	got, ok := feed.PriorDayBookingWindow(feed.BookingRules[0], travel)
	if !ok || !got.ClosesAt.Equal(want) {
		t.Fatalf("prior booking closes = %v, %t; want %v", got.ClosesAt, ok, want)
	}
}
