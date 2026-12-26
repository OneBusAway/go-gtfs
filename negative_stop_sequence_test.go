package gtfs

import (
	"bytes"
	"testing"
)

func TestNegativeStopSequenceCannotLeadItinerary(t *testing.T) {
	data := newZipBuilderWithDefaults().add("stops.txt", "stop_id", "stop_id", "other").add("stop_times.txt", "trip_id,stop_id,stop_sequence,arrival_time,departure_time", "trip_id,other,-1,08:00:00,08:00:00", "trip_id,stop_id,0,08:10:00,08:10:00").build()
	full, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	compact, err := ParseStatic(data, ParseStaticOptions{StopTimes: StopTimesStopsOnly})
	if err != nil {
		t.Fatal(err)
	}
	stream, err := ParseStaticStream(bytes.NewReader(data), int64(len(data)), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	validate := func(times []ScheduledStopTime) {
		t.Helper()
		if len(times) != 1 || times[0].StopSequence != 0 || times[0].Stop.Id != "stop_id" {
			t.Errorf("unexpected itinerary: %+v", times)
		}
	}
	validate(full.Trips[0].StopTimes)
	if len(compact.Trips[0].Stops) != 1 || compact.Trips[0].Stops[0].Id != "stop_id" || stream.StopTimeCount(0) != 1 {
		t.Errorf("compact=%v stream row count=%d", compact.Trips[0].Stops, stream.StopTimeCount(0))
	}
	if err := stream.EachTripStopTimes(func(_ int, times []ScheduledStopTime) error { validate(times); return nil }); err != nil {
		t.Fatal(err)
	}
}
