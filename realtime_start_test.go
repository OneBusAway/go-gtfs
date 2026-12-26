package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestParseStartDateRejectsOutOfRangeDates(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"20240229", true},
		{"20261399", false},
		{"20260231", false},
		{"20260001", false},
		{"20260100", false},
	} {
		got, _ := parseStartDate(&tc.in, time.UTC)
		if got != tc.want {
			t.Errorf("parseStartDate(%q) ok = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseStartTimeRejectsOutOfRangeMinutesAndSeconds(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"25:30:00", true},
		{"8:05:00", true},
		{"8:5:00", false},
		{":05:00", false},
		{"10:75:00", false},
		{"10:00:60", false},
	} {
		got, _ := parseStartTime(&tc.in)
		if got != tc.want {
			t.Errorf("parseStartTime(%q) ok = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseRealtimeKeepsRunsWithOneDigitStartHours(t *testing.T) {
	update := func(id, startTime string) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{
			Id: ptr(id),
			TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{
				TripId: ptr("trip"), StartDate: ptr("20261226"), StartTime: ptr(startTime),
			}},
		}
	}
	content, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")},
		Entity: []*gtfsrt.FeedEntity{update("1", "8:05:00"), update("2", "9:05:00")},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := ParseRealtime(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Trips) != 2 {
		t.Fatalf("got %d trips, want both runs", len(result.Trips))
	}
	for i, want := range []time.Duration{8*time.Hour + 5*time.Minute, 9*time.Hour + 5*time.Minute} {
		if id := result.Trips[i].ID; !id.HasStartTime || id.StartTime != want {
			t.Errorf("trip %d start time = %v (set: %v), want %v", i, id.StartTime, id.HasStartTime, want)
		}
	}
}
