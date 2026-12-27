package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestResolveRealtimeTripWithoutTripID(t *testing.T) {
	const tripHeader = "route_id,service_id,trip_id,direction_id"
	input := newZipBuilderWithDefaults().
		add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a,City,https://example.org,UTC").
		add("calendar_dates.txt", "service_id,date,exception_type", "service_id,20220504,1").
		add("trips.txt", tripHeader, "route_id,service_id,outbound,0", "route_id,service_id,inbound,1").
		add("stop_times.txt", "trip_id,stop_id,stop_sequence,arrival_time,departure_time",
			"outbound,stop_id,1,25:30:00,25:30:00", "inbound,stop_id,1,25:30:00,25:30:00").
		build()
	schedule, err := ParseStatic(input, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: proto.String("update"),
			TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{
				RouteId: proto.String("route_id"), DirectionId: proto.Uint32(0),
				StartDate: proto.String("20220504"), StartTime: proto.String("25:30:00"),
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	realtime, err := ParseRealtime(wire, nil)
	if err != nil || len(realtime.Trips) != 1 {
		t.Fatalf("parse realtime = %+v, %v", realtime, err)
	}
	descriptor := realtime.Trips[0].ID
	date := time.Date(2022, time.May, 4, 0, 0, 0, 0, time.UTC)
	match, start := schedule.ResolveRealtimeTrip(descriptor, date)
	if match == nil || match.ID != "outbound" || start != 25*time.Hour+30*time.Minute {
		t.Fatalf("resolve = %+v, %v, want the outbound 25:30 run", match, start)
	}
	if match, _ := schedule.ResolveRealtimeTrip(descriptor, date.AddDate(0, 0, 1)); match != nil {
		t.Fatalf("matched a different service date: %+v", match)
	}
	descriptorWithoutDirection := descriptor
	descriptorWithoutDirection.DirectionID = DirectionID_Unspecified
	if match, _ := schedule.ResolveRealtimeTrip(descriptorWithoutDirection, date); match != nil {
		t.Fatalf("matched unsupported selector without a direction: %+v", match)
	}
	duplicate := schedule.Trips[0]
	duplicate.ID = "ambiguous"
	schedule.Trips = append(schedule.Trips, duplicate)
	if match, _ := schedule.ResolveRealtimeTrip(descriptor, date); match != nil {
		t.Fatalf("guessed between valid matches: %+v", match)
	}
	descriptor.ID = "outbound"
	if match, _ := schedule.ResolveRealtimeTrip(descriptor, date); match == nil || match.ID != "outbound" {
		t.Fatalf("explicit ID failed to disambiguate the run: %+v", match)
	}
}
