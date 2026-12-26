package gtfs_test

import (
	"testing"
	"time"

	gtfs "github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeStartOffsetForTripOccurrence(t *testing.T) {
	day := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	trip := &gtfs.ScheduledTrip{
		ID: "trip", Route: &gtfs.Route{Id: "route"}, DirectionId: gtfs.DirectionID_False,
		Service:   &gtfs.Service{StartDate: day, EndDate: day, Saturday: true},
		StopTimes: []gtfs.ScheduledStopTime{{DepartureTime: 8 * time.Hour}},
	}
	exact := gtfs.Frequency{StartTime: 8 * time.Hour, EndTime: 9 * time.Hour, Headway: 10 * time.Minute, ExactTimes: gtfs.ScheduleBased}
	headway := gtfs.Frequency{StartTime: 25 * time.Hour, EndTime: 26 * time.Hour, Headway: 10 * time.Minute, ExactTimes: gtfs.FrequencyBased}
	for _, tt := range []struct {
		name, date, start string
		route             *string
		relationship      gtfsrt.TripDescriptor_ScheduleRelationship
		frequencies       []gtfs.Frequency
		want              time.Duration
		ok                bool
	}{
		{name: "fixed comes from stop times", want: 8 * time.Hour, ok: true},
		{name: "fixed start is inconsistent", start: "08:01:00"},
		{name: "wrong route", route: proto.String("another")},
		{name: "exact run", date: "20261226", start: "08:20:00", frequencies: []gtfs.Frequency{exact}, want: 8*time.Hour + 20*time.Minute, ok: true},
		{name: "exact start off the grid", date: "20261226", start: "08:21:00", frequencies: []gtfs.Frequency{exact}},
		{name: "exact window end", date: "20261226", start: "09:00:00", frequencies: []gtfs.Frequency{exact}},
		{name: "missing frequency start date", start: "08:20:00", frequencies: []gtfs.Frequency{exact}},
		{name: "missing frequency start time", date: "20261226", frequencies: []gtfs.Frequency{exact}},
		{name: "different service day", date: "20261227", start: "08:20:00", frequencies: []gtfs.Frequency{exact}},
		{name: "irregular headway start after midnight", date: "20261226", start: "25:07:00", frequencies: []gtfs.Frequency{headway},
			relationship: gtfsrt.TripDescriptor_UNSCHEDULED, want: 25*time.Hour + 7*time.Minute, ok: true},
		{name: "headway is not scheduled", date: "20261226", start: "25:20:00", frequencies: []gtfs.Frequency{headway}},
		{name: "duplicated trip is a separate occurrence", date: "20261226", start: "08:00:00", relationship: gtfsrt.TripDescriptor_DUPLICATED},
	} {
		t.Run(tt.name, func(t *testing.T) {
			trip.Frequencies = tt.frequencies
			descriptor := &gtfsrt.TripDescriptor{TripId: proto.String(trip.ID), RouteId: tt.route, ScheduleRelationship: tt.relationship.Enum()}
			if tt.date != "" {
				descriptor.StartDate = proto.String(tt.date)
			}
			if tt.start != "" {
				descriptor.StartTime = proto.String(tt.start)
			}
			feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: proto.String("update"), TripUpdate: &gtfsrt.TripUpdate{Trip: descriptor}}}, nil)
			if len(feed.Trips) != 1 {
				t.Fatalf("parsed trips = %v", feed.Trips)
			}
			got, ok := trip.RealtimeStartOffset(feed.Trips[0].ID, day)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("RealtimeStartOffset = %s, %t, want %s, %t", got, ok, tt.want, tt.ok)
			}
		})
	}
}
