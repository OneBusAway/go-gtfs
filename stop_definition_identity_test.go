package gtfs

import "testing"

func TestRepeatedStopDoesNotRebindTrip(t *testing.T) {
	data := newZipBuilderWithDefaults().add("stops.txt", "stop_id,stop_name,location_type,parent_station", "hub,Station,1,", "stop_id,Platform A,0,hub", "stop_id,Different street,0,").add("stop_times.txt", "stop_id,trip_id,stop_sequence,arrival_time,departure_time", "stop_id,trip_id,1,10:00:00,10:00:00").build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stop := feed.Trips[0].StopTimes[0].Stop
	if len(feed.Stops) != 2 || len(feed.Warnings) != 1 || stop.Name != "Platform A" || stop.Parent != &feed.Stops[0] {
		t.Fatalf("boarding stop=%+v, definitions=%d warnings=%v", stop, len(feed.Stops), feed.Warnings)
	}
}
