package gtfs

import (
	"bytes"
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestStopTimesRejectNonBoardingLocations(t *testing.T) {
	file := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,location_type,parent_station,stop_lat,stop_lon",
			"S,Station,1,,47,-122", "E,Entrance,2,S,47,-122",
			"P,Platform,0,S,47,-122", "D,Destination,,,47,-122").
		add("stop_times.txt", "trip_id,stop_sequence,stop_id,arrival_time,departure_time",
			"trip_id,1,E,08:00:00,08:00:00", "trip_id,2,S,08:01:00,08:01:00",
			"trip_id,3,P,08:02:00,08:02:00", "trip_id,4,D,08:10:00,08:10:00").
		build()
	feed, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Warnings) != 2 {
		t.Fatalf("want warnings for the entrance and station visits, got %+v", feed.Warnings)
	}
	for _, warning := range feed.Warnings {
		if _, ok := warning.Kind.(warnings.StopTimeInvalidReference); !ok {
			t.Errorf("unexpected warning kind: %T", warning.Kind)
		}
	}
	full := feed.Trips[0].StopTimes
	if len(full) != 2 || full[0].Stop.Id != "P" || full[1].Stop.Id != "D" {
		t.Errorf("full parse returned %d visits, want platform and destination", len(full))
	}
	feed, err = ParseStatic(file, ParseStaticOptions{StopTimes: StopTimesStopsOnly})
	if err != nil {
		t.Fatal(err)
	}
	stops := feed.Trips[0].Stops
	if len(stops) != 2 || stops[0].Id != "P" || stops[1].Id != "D" {
		t.Errorf("stops-only parse returned %d visits, want platform and destination", len(stops))
	}
	stream, err := ParseStaticStream(bytes.NewReader(file), int64(len(file)), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if stream.StopTimeCount(0) != 2 {
		t.Errorf("stream counts %d visits, want 2", stream.StopTimeCount(0))
	}
	if err := stream.EachTripStopTimes(func(_ int, visits []ScheduledStopTime) error {
		if len(visits) != 2 || visits[0].Stop.Id != "P" || visits[1].Stop.Id != "D" {
			t.Errorf("stream returned %d visits, want platform and destination", len(visits))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
