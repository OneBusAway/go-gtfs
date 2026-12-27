package gtfs

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestDuplicateWeeklyCalendarKeepsFirstValidSchedule(t *testing.T) {
	input := newZipBuilderWithDefaults().
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"service_id,1,0,0,0,0,0,0,20270101,20260101",
			"service_id,1,1,1,1,1,0,0,20260101,20260131",
			"service_id,0,0,0,0,0,1,1,20260101,20260131").
		build()
	feed, err := ParseStatic(input, ParseStaticOptions{})
	if err != nil || len(feed.Trips) != 1 {
		t.Fatalf("parse static = %+v, %v; want one trip", feed, err)
	}
	service := feed.Trips[0].Service
	monday := time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)
	if !service.ActiveOn(monday) || service.ActiveOn(monday.AddDate(0, 0, 5)) {
		t.Error("duplicate weekend row replaced the valid weekday service")
	}
	if len(feed.Warnings) != 2 || feed.Warnings[1].RowNumber != 3 ||
		feed.Warnings[1].Kind != (warnings.CalendarDuplicateServiceID{ServiceID: "service_id"}) {
		t.Errorf("want inverted-range and duplicate-row warnings, got %+v", feed.Warnings)
	}
	var hasRangeWarning bool
	for _, warning := range feed.Warnings {
		if _, ok := warning.Kind.(warnings.CalendarInvalidRange); ok {
			hasRangeWarning = true
		}
	}
	if !hasRangeWarning {
		t.Error("inverted first row should still report its range warning")
	}
}
