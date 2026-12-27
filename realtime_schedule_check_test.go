package gtfs

import (
	"slices"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestCheckScheduleIdentifiesMismatchedVersionAndStaticTrips(t *testing.T) {
	schedule, err := ParseStatic(newZipBuilderWithDefaults().
		add("feed_info.txt", "feed_publisher_name,feed_publisher_url,feed_lang,feed_version", "Transit,https://example.org,en,December").
		build(), ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	makeUpdate := func(id string, relationship gtfsrt.TripDescriptor_ScheduleRelationship) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: ptr(id), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{TripId: ptr(id), ScheduleRelationship: relationship.Enum()},
		}}
	}
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0"), FeedVersion: ptr("November")},
		Entity: []*gtfsrt.FeedEntity{
			makeUpdate("trip_id", gtfsrt.TripDescriptor_SCHEDULED),
			makeUpdate("extra", gtfsrt.TripDescriptor_NEW),
			makeUpdate("old-route-trip", gtfsrt.TripDescriptor_SCHEDULED),
			{Id: ptr("detour"), TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{
				ModifiedTrip: &gtfsrt.TripDescriptor_ModifiedTripSelector{ModificationsId: ptr("construction"), AffectedTripId: ptr("old-branch")},
			}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	realtime, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := realtime.CheckSchedule(schedule)
	if got.StaticVersion != "December" || got.RealtimeVersion != "November" {
		t.Errorf("versions = %+v, want December and November", got)
	}
	if matching, known := got.VersionsMatch(); matching || !known {
		t.Errorf("version match = %t, %t; want known mismatch", matching, known)
	}
	if want := []string{"old-branch", "old-route-trip"}; !slices.Equal(got.UnknownTripIDs, want) {
		t.Errorf("unknown trips = %v, want %v", got.UnknownTripIDs, want)
	}
}
