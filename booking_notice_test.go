package gtfs

import (
	"reflect"
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestParseStaticClearsUnusableSameDayBookingNotices(t *testing.T) {
	const (
		badMinimum = "prior_notice_duration_min must be a non-negative integer when provided"
		badMaximum = "prior_notice_duration_max must be a non-negative integer when provided"
		reversed   = "prior_notice_duration_max is less than prior_notice_duration_min"
	)
	for _, tc := range []struct {
		desc             string
		minimum, maximum string
		wantMin, wantMax *int32
		wantReasons      []string
	}{
		{desc: "valid", minimum: "60", maximum: "180", wantMin: ptr(int32(60)), wantMax: ptr(int32(180))},
		{desc: "zero", minimum: "0", wantMin: ptr(int32(0))},
		{desc: "omitted minimum", maximum: "120", wantMax: ptr(int32(120))},
		{desc: "malformed minimum", minimum: "soon", maximum: "120", wantMax: ptr(int32(120)), wantReasons: []string{badMinimum}},
		{desc: "negative minimum", minimum: "-30", maximum: "120", wantMax: ptr(int32(120)), wantReasons: []string{badMinimum}},
		{desc: "malformed maximum", minimum: "30", maximum: "soon", wantMin: ptr(int32(30)), wantReasons: []string{badMaximum}},
		{desc: "both unusable", minimum: "soon", maximum: "-1", wantReasons: []string{badMinimum, badMaximum}},
		{desc: "reversed", minimum: "90", maximum: "30", wantReasons: []string{reversed}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			feed, err := ParseStatic(newFlexZipBuilder().add("booking_rules.txt",
				"booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_duration_max,message,phone_number,info_url,booking_url",
				"rule,1,"+tc.minimum+","+tc.maximum+",Call us,555-0100,https://example.com/info,https://example.com/book",
			).add("stop_times.txt", flexStopTimesHeader,
				"trip_id,1,stop_1,,,,,,,2,0,rule,,",
			).build(), ParseStaticOptions{})
			if err != nil {
				t.Fatal(err)
			}
			want := []BookingRule{{
				Id:                     "rule",
				Type:                   BookingType_SameDay,
				PriorNoticeDurationMin: tc.wantMin,
				PriorNoticeDurationMax: tc.wantMax,
				Message:                "Call us",
				PhoneNumber:            "555-0100",
				InfoUrl:                "https://example.com/info",
				BookingUrl:             "https://example.com/book",
			}}
			if !reflect.DeepEqual(feed.BookingRules, want) {
				t.Errorf("got booking rules %+v, want %+v", feed.BookingRules, want)
			}
			if got := feed.Trips[0].StopTimes[0].PickupBookingRule(); got == nil || got.Id != "rule" {
				t.Errorf("stop time links to %+v, want the kept rule", got)
			}
			var reasons []string
			for _, warning := range feed.Warnings {
				item, ok := warning.Kind.(warnings.BookingRuleInvalid)
				if !ok || item.BookingRuleID != "rule" {
					t.Errorf("unexpected warning %v", warning.Kind)
				}
				reasons = append(reasons, item.Reason)
			}
			if !reflect.DeepEqual(reasons, tc.wantReasons) {
				t.Errorf("got reasons %q, want %q", reasons, tc.wantReasons)
			}
		})
	}
}

func TestParseStaticReportsReferenceToInvalidBookingRule(t *testing.T) {
	feed, err := ParseStatic(newFlexZipBuilder().add("booking_rules.txt",
		"booking_rule_id,booking_type",
		"rejected,9",
	).add("stop_times.txt", flexStopTimesHeader,
		"trip_id,1,stop_1,,,,,,,2,0,rejected,,",
	).build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := warnings.StopTimeInvalidReference{Reason: `pickup_booking_rule_id "rejected" refers to an invalid booking rule`}
	for _, warning := range feed.Warnings {
		if warning.Kind == want {
			return
		}
	}
	t.Errorf("got warnings %+v, want %v", feed.Warnings, want)
}
