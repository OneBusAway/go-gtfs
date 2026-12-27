package gtfs

import (
	"testing"
	"time"
)

func TestInvalidCalendarCannotReplaceOperatingService(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date", "service_id,1,1,1,1,1,0,0,20260101,20261231", "service_id,0,0,0,0,0,1,1,20261231,20260101", "special,1,1,1,1,1,0,0,20261231,20260101").add("calendar_dates.txt", "service_id,date,exception_type", "special,20260606,1").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if len(out.Warnings) != 2 || len(out.Services) != 2 || !out.Services[0].ActiveOn(monday) || !out.Services[1].ActiveOn(monday.AddDate(0, 0, 5)) {
		t.Fatalf("services=%+v warnings=%v", out.Services, out.Warnings)
	}
}
