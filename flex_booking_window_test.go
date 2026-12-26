package gtfs

import (
	"testing"
	"time"
)

func TestPriorDayBookingWindow(t *testing.T) {
	builder := newZipBuilderWithDefaults()
	builder.add("calendar.txt",
		"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
		"office,1,1,1,1,1,0,0,20261201,20261231",
	)
	builder.add("calendar_dates.txt",
		"service_id,date,exception_type",
		"office,20261225,2",
		"office,20261226,1",
		"special,20261223,1",
	)
	builder.add("booking_rules.txt",
		"booking_rule_id,booking_type,prior_notice_last_day,prior_notice_last_time,prior_notice_start_day,prior_notice_start_time,prior_notice_service_id",
		"office_window,2,1,17:00:00,2,09:00:00,office",
		"any_day,2,1,17:00:00,,,",
		"special_day,2,1,16:00:00,,,special",
		"unknown_calendar,2,1,17:00:00,,,unknown",
		"missing_time,2,1,,,,",
		"inverted,2,2,17:00:00,1,09:00:00,",
		"instant,0,,,,,",
	)
	feed, err := ParseStatic(builder.build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rules := make(map[string]BookingRule)
	for _, rule := range feed.BookingRules {
		rules[rule.Id] = rule
	}
	tz, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, time.December, 28, 13, 30, 0, 0, tz)
	parseLocal := func(s string) time.Time {
		if s == "" {
			return time.Time{}
		}
		v, err := time.ParseInLocation("2006-01-02 15:04", s, tz)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, tt := range []struct {
		id, opens, closes string
		ok                bool
	}{
		{"office_window", "2026-12-24 09:00", "2026-12-26 17:00", true},
		{"any_day", "", "2026-12-27 17:00", true},
		{"special_day", "", "2026-12-23 16:00", true},
		{"unknown_calendar", "", "", false},
		{"missing_time", "", "", false},
		{"inverted", "", "", false},
		{"instant", "", "", false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			rule, ok := rules[tt.id]
			if !ok {
				t.Fatalf("rule %q did not parse", tt.id)
			}
			window, ok := feed.PriorDayBookingWindow(rule, monday)
			if ok != tt.ok || !window.OpensAt.Equal(parseLocal(tt.opens)) || !window.ClosesAt.Equal(parseLocal(tt.closes)) {
				t.Fatalf("window = %+v, %v; want opens %q, closes %q, ok %v", window, ok, tt.opens, tt.closes, tt.ok)
			}
		})
	}
	t.Run("cannot count before start of service", func(t *testing.T) {
		if _, ok := feed.PriorDayBookingWindow(rules["office_window"], time.Date(2026, time.December, 1, 0, 0, 0, 0, tz)); ok {
			t.Fatal("opening or closing should not be guessed before calendar coverage")
		}
	})
	t.Run("booking uses GTFS offsets on a clock-change day", func(t *testing.T) {
		travel := time.Date(2026, time.March, 9, 0, 0, 0, 0, tz)
		window, ok := feed.PriorDayBookingWindow(rules["any_day"], travel)
		if want := time.Date(2026, time.March, 8, 17, 0, 0, 0, tz); !ok || !window.ClosesAt.Equal(want) {
			t.Fatalf("closing = %v, want %v", window.ClosesAt, want)
		}
	})
}
