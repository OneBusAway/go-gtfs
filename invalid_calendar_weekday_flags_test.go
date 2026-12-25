package gtfs

import (
	"testing"
)

func TestCalendarInvalidWeekday(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("calendar.txt",
		"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
		"service_id,1,0,0,0,0,0,0,20260101,20260131", "invalid,2,0,0,0,0,0,0,20260101,20260131").build()
	out, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Services) != 1 || out.Services[0].Id != "service_id" || !out.Services[0].Monday || len(out.Warnings) != 1 {
		t.Fatalf("want a usable schedule and invalid-flag warning, got %+v and %v", out.Services, out.Warnings)
	}
}
