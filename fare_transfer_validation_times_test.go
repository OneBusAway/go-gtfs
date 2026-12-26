package gtfs

import (
	"testing"
	"time"
)

func TestTransferDurationUsesTheSelectedFareValidations(t *testing.T) {
	start := time.Date(2026, 10, 31, 23, 30, 0, 0, time.UTC)
	firstArrival, lastDeparture, lastArrival := start.Add(40*time.Minute), start.Add(45*time.Minute), start.Add(time.Hour)
	for _, tc := range []struct {
		kind    DurationLimitType
		seconds int32
	}{
		{DurationLimitType_DepartureToArrival, 3600},
		{DurationLimitType_DepartureToDeparture, 2700},
		{DurationLimitType_ArrivalToDeparture, 300},
		{DurationLimitType_ArrivalToArrival, 1200},
	} {
		t.Run(tc.kind.String(), func(t *testing.T) {
			r := FareTransferRule{DurationLimitType: tc.kind, DurationLimit: &tc.seconds}
			if !r.WithinDurationLimit(start, firstArrival, lastDeparture, lastArrival) {
				t.Fatal("rejected a transfer at its limit")
			}
			if r.WithinDurationLimit(start, firstArrival, lastDeparture.Add(time.Nanosecond), lastArrival.Add(time.Nanosecond)) {
				t.Fatal("accepted a transfer beyond its limit")
			}
		})
	}
	if !(FareTransferRule{}).WithinDurationLimit(time.Time{}, time.Time{}, time.Time{}, time.Time{}) {
		t.Fatal("an unlimited rule requires no timestamps")
	}
	seconds := int32(600)
	r := FareTransferRule{DurationLimit: &seconds, DurationLimitType: DurationLimitType_ArrivalToDeparture}
	if r.WithinDurationLimit(start, time.Time{}, lastDeparture, lastArrival) || r.WithinDurationLimit(start, lastArrival, lastDeparture, lastArrival) {
		t.Fatal("missing or reversed validation interval accepted")
	}
}
