package gtfs_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestRealtimeKeepsNewestVehiclePositionAndTrip(t *testing.T) {
	position := func(entityID, tripID string, stamp uint64, lat float32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{
			Id: ptr(entityID),
			Vehicle: &gtfsrt.VehiclePosition{
				Vehicle:   &gtfsrt.VehicleDescriptor{Id: ptr("vehicle")},
				Trip:      &gtfsrt.TripDescriptor{TripId: ptr(tripID)},
				Position:  &gtfsrt.Position{Latitude: ptr(lat), Longitude: ptr(float32(-122))},
				Timestamp: ptr(stamp),
			},
		}
	}
	newer := position("new", "current-trip", 1_800_000_060, 47.65)
	older := position("old", "previous-trip", 1_800_000_000, 47.61)
	for _, tc := range []struct {
		name     string
		entities []*gtfsrt.FeedEntity
	}{
		{"newer first", []*gtfsrt.FeedEntity{newer, older}},
		{"older first", []*gtfsrt.FeedEntity{older, newer}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
			feed := testutil.MustParse(t, header, tc.entities, &gtfs.ParseRealtimeOptions{})
			if len(feed.Vehicles) != 1 {
				t.Fatalf("got %d vehicles, want 1", len(feed.Vehicles))
			}
			vehicle := feed.Vehicles[0]
			if vehicle.Timestamp == nil || vehicle.Timestamp.Unix() != int64(newer.Vehicle.GetTimestamp()) {
				t.Errorf("vehicle timestamp = %v, want %d", vehicle.Timestamp, newer.Vehicle.GetTimestamp())
			}
			if vehicle.Position == nil || vehicle.Position.Latitude == nil || *vehicle.Position.Latitude != newer.Vehicle.Position.GetLatitude() {
				t.Errorf("position = %+v, want location of the newest report", vehicle.Position)
			}
			if got := vehicle.GetTrip().ID.ID; got != "current-trip" {
				t.Errorf("vehicle trip = %q, want current-trip", got)
			}
		})
	}
}

// Metro Transit's feed lists a bus again for its next trip, at (0, 0) and with
// no timestamp.
func TestRealtimeKeepsTimestampedPositionOverUntimestamped(t *testing.T) {
	const stamp = 1_800_000_000
	current := &gtfsrt.FeedEntity{
		Id: ptr("current"),
		Vehicle: &gtfsrt.VehiclePosition{
			Vehicle:   &gtfsrt.VehicleDescriptor{Id: ptr("1300")},
			Trip:      &gtfsrt.TripDescriptor{TripId: ptr("current-trip")},
			Position:  &gtfsrt.Position{Latitude: ptr(float32(44.98)), Longitude: ptr(float32(-93.27))},
			Timestamp: ptr(uint64(stamp)),
		},
	}
	next := &gtfsrt.FeedEntity{
		Id: ptr("next"),
		Vehicle: &gtfsrt.VehiclePosition{
			Vehicle:  &gtfsrt.VehicleDescriptor{Id: ptr("1300"), Label: ptr("Bus 1300")},
			Trip:     &gtfsrt.TripDescriptor{TripId: ptr("next-trip")},
			Position: &gtfsrt.Position{Latitude: ptr(float32(0)), Longitude: ptr(float32(0))},
		},
	}
	forEachOrder([]*gtfsrt.FeedEntity{current, next}, func(entities []*gtfsrt.FeedEntity) {
		t.Run(entities[0].GetId()+" first", func(t *testing.T) {
			feed := testutil.MustParse(t, nil, entities, nil)
			if len(feed.Vehicles) != 1 {
				t.Fatalf("got %d vehicles, want 1", len(feed.Vehicles))
			}
			vehicle := feed.Vehicles[0]
			if vehicle.Timestamp == nil || vehicle.Timestamp.Unix() != stamp {
				t.Errorf("timestamp = %v, want %d", vehicle.Timestamp, stamp)
			}
			if vehicle.Position == nil || *vehicle.Position.Latitude != 44.98 {
				t.Errorf("position = %+v, want the timestamped one", vehicle.Position)
			}
			if got := vehicle.GetTrip().ID.ID; got != "current-trip" {
				t.Errorf("trip = %q, want current-trip", got)
			}
			if got := vehicle.GetID().Label; got != "Bus 1300" {
				t.Errorf("label = %q, want the one from the other report", got)
			}
		})
	})
}

func TestRealtimeFillsNewestVehicleDescriptorFromOlderPositions(t *testing.T) {
	type report struct {
		stamp        uint64
		label, plate string
		wheelchair   *gtfs.WheelchairAccessible
	}
	const old, middle, latest = 1_800_000_000, 1_800_000_030, 1_800_000_060
	accessible := ptr(gtfsrt.VehicleDescriptor_WHEELCHAIR_ACCESSIBLE)
	inaccessible := ptr(gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE)
	noValue := ptr(gtfsrt.VehicleDescriptor_NO_VALUE)
	for _, tc := range []struct {
		name string
		// Listed so that every order of the reports must give want.
		reports []report
		want    report
	}{
		{
			name:    "blank fields come from the older report",
			reports: []report{{stamp: latest}, {old, "Bus 7", "ABC123", accessible}},
			want:    report{latest, "Bus 7", "ABC123", accessible},
		},
		{
			name:    "each blank field is filled on its own",
			reports: []report{{stamp: latest, label: "New"}, {old, "Old", "ABC123", accessible}},
			want:    report{latest, "New", "ABC123", accessible},
		},
		{
			name:    "fields the newest report supplies stay",
			reports: []report{{latest, "New", "NEW1", inaccessible}, {old, "Old", "OLD1", accessible}},
			want:    report{latest, "New", "NEW1", inaccessible},
		},
		{
			name:    "NO_VALUE yields to an older value",
			reports: []report{{stamp: latest, wheelchair: noValue}, {stamp: old, wheelchair: accessible}},
			want:    report{stamp: latest, wheelchair: accessible},
		},
		{
			name:    "the more recent of two older reports wins",
			reports: []report{{stamp: latest}, {stamp: middle, label: "Middle"}, {old, "Old", "ABC123", nil}},
			want:    report{latest, "Middle", "ABC123", nil},
		},
		{
			name:    "a report tied for newest comes before an older one",
			reports: []report{{stamp: latest}, {stamp: latest, label: "New"}, {old, "Old", "ABC123", nil}},
			want:    report{latest, "New", "ABC123", nil},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forEachOrder(tc.reports, func(reports []report) {
				var entities []*gtfsrt.FeedEntity
				for i, r := range reports {
					descriptor := &gtfsrt.VehicleDescriptor{Id: ptr("vehicle"), WheelchairAccessible: r.wheelchair}
					if r.label != "" {
						descriptor.Label = ptr(r.label)
					}
					if r.plate != "" {
						descriptor.LicensePlate = ptr(r.plate)
					}
					entities = append(entities, &gtfsrt.FeedEntity{
						Id: ptr(strconv.Itoa(i)),
						Vehicle: &gtfsrt.VehiclePosition{
							Vehicle:   descriptor,
							Trip:      &gtfsrt.TripDescriptor{TripId: ptr(strconv.FormatUint(r.stamp, 10))},
							Position:  &gtfsrt.Position{Latitude: ptr(float32(r.stamp - old)), Longitude: ptr(float32(-122))},
							Timestamp: ptr(r.stamp),
						},
					})
				}
				feed := testutil.MustParse(t, nil, entities, nil)
				if len(feed.Vehicles) != 1 {
					t.Fatalf("got %d vehicles, want 1", len(feed.Vehicles))
				}
				vehicle := feed.Vehicles[0]
				if got, want := vehicle.GetID(), (gtfs.VehicleID{ID: "vehicle", Label: tc.want.label, LicensePlate: tc.want.plate}); got != want {
					t.Errorf("reports %+v: vehicle = %+v, want %+v", reports, got, want)
				}
				if got, want := vehicle.WheelchairAccessible, tc.want.wheelchair; (got == nil) != (want == nil) || (got != nil && *got != *want) {
					t.Errorf("reports %+v: wheelchair accessible = %v, want %v", reports, got, want)
				}
				if vehicle.Timestamp == nil || vehicle.Timestamp.Unix() != latest {
					t.Errorf("reports %+v: timestamp = %v, want %d", reports, vehicle.Timestamp, latest)
				}
				if vehicle.Position == nil || *vehicle.Position.Latitude != latest-old {
					t.Errorf("reports %+v: position = %+v, want the newest", reports, vehicle.Position)
				}
				if got := vehicle.GetTrip().ID.ID; got != strconv.Itoa(latest) {
					t.Errorf("reports %+v: trip = %q, want the newest", reports, got)
				}
			})
		})
	}
}

// forEachOrder calls fn with items in every order.
func forEachOrder[T any](items []T, fn func([]T)) {
	var place func(placed, left []T)
	place = func(placed, left []T) {
		if len(left) == 0 {
			fn(placed)
		}
		for i := range left {
			place(append(slices.Clone(placed), left[i]), slices.Concat(left[:i], left[i+1:]))
		}
	}
	place(nil, items)
}
