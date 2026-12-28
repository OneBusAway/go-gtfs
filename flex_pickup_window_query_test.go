package gtfs

import (
	"testing"
	"time"
)

func TestFlexPickupWindowsUseZoneDateAndBoardingRules(t *testing.T) {
	data := newFlexZipBuilder().
		add("calendar_dates.txt", "service_id,date,exception_type", "service_id,20261227,1").
		add("stop_times.txt", flexStopTimesHeader,
			"trip_id,1,,zone_a,,,,23:30:00,25:00:00,2,1,br_1,,",
			"trip_id,2,,zone_a,,,,25:01:00,25:30:00,1,2,,br_1,",
			"trip_id,3,,zone_b,,,,25:31:00,26:00:00,2,1,br_1,,",
			"trip_id,4,stop_2,,,,,26:00:00,26:30:00,1,2,,br_1,",
		).
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	got := feed.FlexPickupWindowsAt(-84.93, 45.02, date)
	if len(got) != 1 || got[0].Visit.StopSequence != 1 || got[0].Visit.PickupBookingRule().Id != "br_1" ||
		!got[0].Start.Equal(date.Add(23*time.Hour+30*time.Minute)) || !got[0].End.Equal(date.Add(25*time.Hour)) {
		t.Fatalf("pickup windows = %+v, want the boardable overnight window for zone A", got)
	}
	if match := feed.FlexPickupWindowsAt(-84.93, 45.02, date.AddDate(0, 0, 1)); len(match) != 0 {
		t.Errorf("inactive day has pickup windows %+v", match)
	}
	if match := feed.FlexPickupWindowsAt(-84.98, 45.09, date); len(match) != 0 {
		t.Errorf("point outside zone A has pickup windows %+v", match)
	}
}
