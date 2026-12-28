package gtfs

import (
	"strings"
	"testing"
)

// A service date which is not a valid YYYYMMDD date drops the whole row, so
// the row has to be reported like every other ignored calendar row.
func TestInvalidCalendarStartDateReportsIgnoredRow(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("calendar.txt",
			"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"service_id,1,1,1,1,1,0,0,2026-12-01,20261231").
		build()

	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}

	if len(feed.Services) != 0 {
		t.Fatalf("services = %+v, want the row with the invalid start_date to be ignored", feed.Services)
	}
	for _, warning := range feed.Warnings {
		if warning.File == "calendar.txt" && strings.Contains(warning.Kind.Error(), "invalid start_date") {
			return
		}
	}
	t.Fatalf("warnings = %+v, want a row warning for the invalid start_date", feed.Warnings)
}

func TestInvalidCalendarEndDateReportsIgnoredRow(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("calendar.txt",
			"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"service_id,1,1,1,1,1,0,0,20261201,").
		build()

	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}

	for _, warning := range feed.Warnings {
		if warning.File == "calendar.txt" && strings.Contains(warning.Kind.Error(), "invalid end_date") {
			return
		}
	}
	t.Fatalf("warnings = %+v, want a row warning for the invalid end_date", feed.Warnings)
}

func TestInvalidCalendarDateReportsIgnoredRow(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("calendar.txt",
			"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
			"service_id,1,1,1,1,1,0,0,20261201,20261231").
		add("calendar_dates.txt",
			"service_id,date,exception_type",
			"service_id,2026-12-28,2").
		build()

	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}

	for _, warning := range feed.Warnings {
		if warning.File == "calendar_dates.txt" && strings.Contains(warning.Kind.Error(), "invalid date") {
			return
		}
	}
	t.Fatalf("warnings = %+v, want a row warning for the invalid date", feed.Warnings)
}
