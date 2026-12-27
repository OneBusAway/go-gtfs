package gtfs_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

// TestPartialTripDescriptorsLink covers feeds such as LIRR's, whose vehicle
// positions leave out trip fields that their trip updates supply.
func TestPartialTripDescriptorsLink(t *testing.T) {
	const (
		scheduled  = gtfsrt.TripDescriptor_SCHEDULED
		added      = gtfsrt.TripDescriptor_ADDED
		canceled   = gtfsrt.TripDescriptor_CANCELED
		duplicated = gtfsrt.TripDescriptor_DUPLICATED
	)
	descriptor := func(set func(*gtfsrt.TripDescriptor)) *gtfsrt.TripDescriptor {
		trip := &gtfsrt.TripDescriptor{TripId: proto.String("trip"), StartDate: proto.String("20261226")}
		if set != nil {
			set(trip)
		}
		return trip
	}
	full := func(direction uint32, relationship gtfsrt.TripDescriptor_ScheduleRelationship) *gtfsrt.TripDescriptor {
		return descriptor(func(trip *gtfsrt.TripDescriptor) {
			trip.RouteId = proto.String("route")
			trip.DirectionId = proto.Uint32(direction)
			trip.ScheduleRelationship = relationship.Enum()
		})
	}

	for _, test := range []struct {
		name     string
		updates  []*gtfsrt.TripDescriptor
		position *gtfsrt.TripDescriptor
		// wantTrips counts every trip in the parsed feed.
		wantTrips        int
		wantRoute        string
		wantDirection    gtfs.DirectionID
		wantRelationship gtfsrt.TripDescriptor_ScheduleRelationship
		// wantPredictions is whether the vehicle's trip has the update's stops.
		wantPredictions bool
	}{
		{
			name:    "position omits route and direction",
			updates: []*gtfsrt.TripDescriptor{full(1, scheduled)}, position: descriptor(nil),
			wantTrips: 1, wantRoute: "route", wantDirection: gtfs.DirectionID_True, wantRelationship: scheduled, wantPredictions: true,
		},
		{
			name:    "position omits only the direction",
			updates: []*gtfsrt.TripDescriptor{full(0, scheduled)},
			position: descriptor(func(trip *gtfsrt.TripDescriptor) {
				trip.RouteId = proto.String("route")
			}),
			wantTrips: 1, wantRoute: "route", wantDirection: gtfs.DirectionID_False, wantRelationship: scheduled, wantPredictions: true,
		},
		{
			name:    "trip update omits route and direction",
			updates: []*gtfsrt.TripDescriptor{descriptor(nil)}, position: full(1, scheduled),
			wantTrips: 1, wantRoute: "route", wantDirection: gtfs.DirectionID_True, wantRelationship: scheduled, wantPredictions: true,
		},
		{
			name:    "position omits that the trip was added",
			updates: []*gtfsrt.TripDescriptor{full(1, added)}, position: descriptor(nil),
			wantTrips: 1, wantRoute: "route", wantDirection: gtfs.DirectionID_True, wantRelationship: added, wantPredictions: true,
		},
		{
			name:    "position omits that the trip was canceled",
			updates: []*gtfsrt.TripDescriptor{full(1, canceled)}, position: descriptor(nil),
			wantTrips: 1, wantRoute: "route", wantDirection: gtfs.DirectionID_True, wantRelationship: canceled, wantPredictions: true,
		},
		{
			name:    "position says the trip is scheduled",
			updates: []*gtfsrt.TripDescriptor{full(1, added)},
			position: descriptor(func(trip *gtfsrt.TripDescriptor) {
				trip.ScheduleRelationship = scheduled.Enum()
			}),
			wantTrips: 2, wantRelationship: scheduled,
		},
		{
			name:    "directions conflict",
			updates: []*gtfsrt.TripDescriptor{full(1, scheduled)},
			position: descriptor(func(trip *gtfsrt.TripDescriptor) {
				trip.DirectionId = proto.Uint32(0)
			}),
			wantTrips: 2, wantDirection: gtfs.DirectionID_False, wantRelationship: scheduled,
		},
		{
			name:    "trip updates disagree on the direction",
			updates: []*gtfsrt.TripDescriptor{full(0, scheduled), full(1, scheduled)}, position: descriptor(nil),
			wantTrips: 3, wantRoute: "route", wantRelationship: scheduled,
		},
		{
			name: "scheduled and added runs share a trip ID",
			updates: []*gtfsrt.TripDescriptor{
				descriptor(func(trip *gtfsrt.TripDescriptor) { trip.RouteId = proto.String("route") }),
				full(1, added),
			},
			position:  descriptor(nil),
			wantTrips: 2, wantRoute: "route", wantRelationship: scheduled, wantPredictions: true,
		},
		{
			name:    "start dates differ",
			updates: []*gtfsrt.TripDescriptor{full(1, added)},
			position: descriptor(func(trip *gtfsrt.TripDescriptor) {
				trip.StartDate = proto.String("20261227")
			}),
			wantTrips: 2, wantRelationship: scheduled,
		},
		{
			name:    "duplicated run names its template",
			updates: []*gtfsrt.TripDescriptor{full(1, duplicated)}, position: descriptor(nil),
			wantTrips: 2, wantRelationship: scheduled,
		},
	} {
		for _, positionFirst := range []bool{false, true} {
			name := test.name + "/update first"
			if positionFirst {
				name = test.name + "/position first"
			}
			t.Run(name, func(t *testing.T) {
				var entities []*gtfsrt.FeedEntity
				for _, trip := range test.updates {
					entities = append(entities, &gtfsrt.FeedEntity{Id: proto.String("update"), TripUpdate: &gtfsrt.TripUpdate{
						Trip: trip,
						StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
							StopSequence: proto.Uint32(1), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Delay: proto.Int32(60)},
						}},
					}})
				}
				position := &gtfsrt.FeedEntity{Id: proto.String("position"), Vehicle: &gtfsrt.VehiclePosition{
					Trip:     test.position,
					Vehicle:  &gtfsrt.VehicleDescriptor{Id: proto.String("train")},
					Position: &gtfsrt.Position{Latitude: proto.Float32(40.7), Longitude: proto.Float32(-73.8)},
				}}
				if positionFirst {
					entities = append([]*gtfsrt.FeedEntity{position}, entities...)
				} else {
					entities = append(entities, position)
				}

				feed := parsePartialTripFeed(t, entities)
				if len(feed.Trips) != test.wantTrips {
					t.Errorf("got %d trips, want %d: %+v", len(feed.Trips), test.wantTrips, feed.Trips)
				}
				if len(feed.Vehicles) != 1 || feed.Vehicles[0].Trip == nil {
					t.Fatalf("want one vehicle with a trip, got %+v", feed.Vehicles)
				}
				trip := feed.Vehicles[0].Trip
				if trip.ID.RouteID != test.wantRoute || trip.ID.DirectionID != test.wantDirection ||
					trip.ID.ScheduleRelationship != test.wantRelationship {
					t.Errorf("vehicle's trip = %+v, want route %q, direction %s, relationship %s",
						trip.ID, test.wantRoute, test.wantDirection, test.wantRelationship)
				}
				if got := len(trip.StopTimeUpdates) > 0; got != test.wantPredictions {
					t.Errorf("vehicle's trip has predictions = %v, want %v", got, test.wantPredictions)
				}
			})
		}
	}
}

func TestPartialTripDescriptorInAlertLinks(t *testing.T) {
	feed := parsePartialTripFeed(t, []*gtfsrt.FeedEntity{
		{Id: proto.String("alert"), Alert: &gtfsrt.Alert{InformedEntity: []*gtfsrt.EntitySelector{
			{Trip: &gtfsrt.TripDescriptor{TripId: proto.String("trip")}},
		}}},
		{Id: proto.String("update"), TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{
			TripId: proto.String("trip"), RouteId: proto.String("route"), DirectionId: proto.Uint32(1),
			ScheduleRelationship: gtfsrt.TripDescriptor_ADDED.Enum(),
		}}},
	})
	if len(feed.Trips) != 1 {
		t.Fatalf("got %d trips, want 1: %+v", len(feed.Trips), feed.Trips)
	}
	informed := feed.Alerts[0].InformedEntities[0].TripID
	if informed == nil || *informed != feed.Trips[0].ID {
		t.Errorf("alert's trip = %+v, want %+v", informed, feed.Trips[0].ID)
	}
}

// TestNewestTripUpdateWinsWithPartialDescriptor covers two trip updates for one
// run whose descriptors differ only in what they leave out.
func TestNewestTripUpdateWinsWithPartialDescriptor(t *testing.T) {
	const older, newer = 1766743200, 1766743260
	full := gtfsrt.TripDescriptor{RouteId: proto.String("route"), DirectionId: proto.Uint32(1)}
	noDirection := gtfsrt.TripDescriptor{RouteId: proto.String("route")}
	noRoute := gtfsrt.TripDescriptor{DirectionId: proto.Uint32(1)}
	update := func(partial *gtfsrt.TripDescriptor, timestamp uint64) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: proto.String(strconv.FormatUint(timestamp, 10)), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{
				TripId: proto.String("trip"), StartDate: proto.String("20261226"), StartTime: proto.String("10:00:00"),
				RouteId: partial.RouteId, DirectionId: partial.DirectionId,
			},
			Timestamp: proto.Uint64(timestamp),
			StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
				StopId:  proto.String("stop"),
				Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Time: proto.Int64(int64(timestamp) + 600)},
			}},
		}}
	}

	for _, test := range []struct {
		name         string
		older, newer *gtfsrt.TripDescriptor
	}{
		{name: "newer omits direction", older: &full, newer: &noDirection},
		{name: "newer omits route", older: &full, newer: &noRoute},
		{name: "older omits direction", older: &noDirection, newer: &full},
		{name: "each omits a different field", older: &noRoute, newer: &noDirection},
	} {
		for _, newerFirst := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, newer first=%v", test.name, newerFirst), func(t *testing.T) {
				entities := []*gtfsrt.FeedEntity{update(test.older, older), update(test.newer, newer)}
				if newerFirst {
					slices.Reverse(entities)
				}

				feed := parsePartialTripFeed(t, entities)
				if len(feed.Trips) != 1 {
					t.Fatalf("got %d trips, want 1: %+v", len(feed.Trips), feed.Trips)
				}
				trip := feed.Trips[0]
				if trip.ID.RouteID != "route" || trip.ID.DirectionID != gtfs.DirectionID_True {
					t.Errorf("trip = %+v, want route %q, direction %s", trip.ID, "route", gtfs.DirectionID_True)
				}
				if trip.Timestamp == nil || trip.Timestamp.Unix() != newer {
					t.Errorf("trip timestamp = %v, want the newer update's %d", trip.Timestamp, newer)
				}
				if len(trip.StopTimeUpdates) != 1 || trip.StopTimeUpdates[0].Arrival.Time.Unix() != newer+600 {
					t.Errorf("stop time updates = %+v, want the newer update's", trip.StopTimeUpdates)
				}
			})
		}
	}
}

func parsePartialTripFeed(t *testing.T, entities []*gtfsrt.FeedEntity) *gtfs.Realtime {
	t.Helper()
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: entities,
	})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := gtfs.ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	return feed
}
