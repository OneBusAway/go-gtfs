package gtfs

import (
	"cmp"
	"slices"
	"testing"
)

func TestStableParsedServiceOrder(t *testing.T) {
	feed := newZipBuilderWithDefaults().add("calendar_dates.txt", "service_id,date,exception_type",
		"zulu,20260101,1", "echo,20260101,1", "delta,20260101,1", "charlie,20260101,1", "bravo,20260101,1", "alpha,20260101,1").build()
	for range 8 {
		parsed, err := ParseStatic(feed, ParseStaticOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(parsed.Services) != 7 || !slices.IsSortedFunc(parsed.Services, func(a, b Service) int { return cmp.Compare(a.Id, b.Id) }) {
			t.Fatalf("want stable sorted service IDs, got %+v", parsed.Services)
		}
	}
}
