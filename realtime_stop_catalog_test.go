package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeStopCatalog(t *testing.T) {
	builder := newZipBuilderWithDefaults().add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon",
		"stop_id,Platform A,47.60,-122.33", "platform-b,Platform B,47.61,-122.33")
	static, err := ParseStatic(builder.build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	position := func(id string) *gtfsrt.Stop {
		return &gtfsrt.Stop{StopId: proto.String(id), StopLat: proto.Float32(47.625), StopLon: proto.Float32(-122.32)}
	}
	message := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{
			{Id: proto.String("wire-new-stop"), Stop: position("detour-stop")},
			{Id: proto.String("wire-deleted-stop"), Stop: position("deleted-stop"), IsDeleted: proto.Bool(true)},
			{Id: proto.String("wire-withdrawn-stop"), Stop: position("withdrawn-stop")},
			{Id: proto.String("wire-withdrawn-stop"), IsDeleted: proto.Bool(true)},
			{Id: proto.String("invalid-shadow"), Stop: position("platform-b")},
			{Id: proto.String("trip"), TripUpdate: &gtfsrt.TripUpdate{
				Trip: &gtfsrt.TripDescriptor{TripId: proto.String("base")},
				StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
					{StopSequence: proto.Uint32(1), StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{AssignedStopId: proto.String("platform-b")}},
					{StopSequence: proto.Uint32(2), StopId: proto.String("detour-stop")},
					{StopSequence: proto.Uint32(3)},
					{StopSequence: proto.Uint32(1), StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{AssignedStopId: proto.String("missing")}},
					{StopSequence: proto.Uint32(1), StopId: proto.String("stop_id"), StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{AssignedStopId: proto.String("platform-b")}},
					{StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{AssignedStopId: proto.String("platform-b")}},
				},
			}},
		},
	}
	encoded, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	realtime, err := ParseRealtime(encoded, nil)
	if err != nil {
		t.Fatal(err)
	}
	catalog := NewRealtimeStopCatalog(static, realtime)

	detour, ok := catalog.Lookup("detour-stop")
	if !ok || detour.Dynamic == nil || detour.Dynamic.EntityID != "wire-new-stop" || detour.Dynamic.Stop.GetStopLat() != 47.625 {
		t.Fatalf("detour = %+v, %v", detour, ok)
	}
	for _, id := range []string{"wire-new-stop", "deleted-stop", "withdrawn-stop", ""} {
		if _, ok := catalog.Lookup(id); ok {
			t.Errorf("unexpected match for %q", id)
		}
	}
	original, ok := catalog.Lookup("stop_id")
	if !ok || original.Scheduled == nil {
		t.Fatalf("scheduled stop = %+v, %v", original, ok)
	}
	first := ScheduledStopTime{Stop: original.Scheduled, StopSequence: 1}
	third := ScheduledStopTime{Stop: original.Scheduled, StopSequence: 3}
	updates := realtime.Trips[0].StopTimeUpdates
	assigned, ok := catalog.ResolveUpdate(updates[0], &first)
	if !ok || assigned.Scheduled == nil || assigned.Scheduled.Id != "platform-b" || assigned.Dynamic != nil {
		t.Fatalf("assigned platform = %+v, %v", assigned, ok)
	}
	resolved, ok := catalog.ResolveUpdate(updates[1], nil)
	if !ok || resolved != detour {
		t.Fatalf("detour update = %+v, %v", resolved, ok)
	}
	if resolved, ok = catalog.ResolveUpdate(updates[2], &third); !ok || resolved != original {
		t.Fatalf("scheduled sequence fallback = %+v, %v", resolved, ok)
	}
	for _, index := range []int{2, 3, 4, 5} {
		if _, ok := catalog.ResolveUpdate(updates[index], &first); ok {
			t.Errorf("malformed or unresolved update %d matched", index)
		}
	}
}
