package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestJournalStartTimeAcrossClockChange(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, time.March, 8, 0, 0, 0, 0, loc)
	want := time.Date(2026, time.March, 8, 3, 0, 0, 0, loc)
	for _, relationship := range []gtfsrt.TripDescriptor_ScheduleRelationship{
		gtfsrt.TripDescriptor_SCHEDULED, gtfsrt.TripDescriptor_DUPLICATED,
	} {
		t.Run(relationship.String(), func(t *testing.T) {
			trip := &gtfs.Trip{
				ID: gtfs.TripID{
					ID:                   "base",
					ScheduleRelationship: relationship,
					StartDate:            day,
					StartTime:            3 * time.Hour,
				},
			}
			if relationship == gtfsrt.TripDescriptor_DUPLICATED {
				trip.TripProperties = &gtfsrt.TripUpdate_TripProperties{
					TripId: ptr("copy"), StartDate: ptr("20260308"), StartTime: ptr("03:00:00"),
				}
			}
			_, _, got := journalTripIdentity(trip, day)
			if !got.Equal(want) {
				t.Errorf("start time = %s, want %s", got, want)
			}
		})
	}
}

func TestJournalDuplicatedTripWithOneDigitStartHour(t *testing.T) {
	trip := &gtfs.Trip{
		ID: gtfs.TripID{ID: "base", ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED},
		TripProperties: &gtfsrt.TripUpdate_TripProperties{
			TripId: ptr("copy"), StartDate: ptr("20261226"), StartTime: ptr("8:05:00"),
		},
	}
	_, id, start := journalTripIdentity(trip, time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, time.December, 26, 8, 5, 0, 0, time.UTC)
	if id != "copy" || !start.Equal(want) {
		t.Errorf("got trip %q starting %s, want %q starting %s", id, start, "copy", want)
	}
}
