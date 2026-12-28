package gtfs

import (
	"strings"
	"testing"
	"time"
)

func TestInvalidCalendarDateExceptionReportsIgnoredRow(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date", "service_id,1,1,1,1,1,0,0,20261201,20261231").
		add("calendar_dates.txt", "service_id,date,exception_type", "service_id,20261228,3", "service_id,20261229,2").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	if service := feed.Trips[0].Service; !service.ActiveOn(monday) || service.ActiveOn(monday.AddDate(0, 0, 1)) {
		t.Fatalf("unexpected service membership for invalid and valid exception: %+v", service)
	}
	for _, warning := range feed.Warnings {
		if warning.File == "calendar_dates.txt" && warning.RowNumber == 1 {
			if strings.Contains(warning.Kind.Error(), "invalid exception_type") {
				return
			}
		}
	}
	t.Fatalf("warnings = %+v, want a row warning for the ignored exception", feed.Warnings)
}
