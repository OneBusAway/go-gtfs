package gtfs

import (
	"bytes"
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestAuditStaticServiceDateSurvivesSkippedMidnight(t *testing.T) {
	for _, date := range []string{"20181104", "20181105"} {
		t.Run(date, func(t *testing.T) {
			wire := newZipBuilder().
				add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "agency,Example,https://example.com,America/Sao_Paulo").
				add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
					"service,1,1,1,1,1,1,0,"+date+",20181108").
				add("calendar_dates.txt", "service_id,date,exception_type", "service,"+date+",1").build()
			for _, tt := range []struct {
				name  string
				parse func() (*Static, error)
			}{
				{name: "ParseStatic", parse: func() (*Static, error) { return ParseStatic(wire, ParseStaticOptions{}) }},
				{name: "ParseStaticStream", parse: func() (*Static, error) {
					stream, err := ParseStaticStream(bytes.NewReader(wire), int64(len(wire)), ParseStaticOptions{})
					if err != nil {
						return nil, err
					}
					return stream.Static, nil
				}},
			} {
				t.Run(tt.name, func(t *testing.T) {
					got, err := tt.parse()
					if err != nil {
						t.Fatal(err)
					}
					if len(got.Services) != 1 || len(got.Services[0].AddedDates) != 1 {
						t.Fatalf("expected one calendar with one exception, got %+v", got.Services)
					}
					service := got.Services[0]
					t.Logf("calendar start=%s, added date=%s", service.StartDate.Format(time.RFC3339), service.AddedDates[0].Format(time.RFC3339))
					if start := service.StartDate.Format("20060102"); start != date {
						t.Errorf("got calendar start %s, want published date %s", start, date)
					}
					if added := service.AddedDates[0].Format("20060102"); added != date {
						t.Errorf("got added date %s, want published date %s", added, date)
					}
				})
			}
		})
	}
}

func TestAuditRealtimeServiceDateSurvivesSkippedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	for _, date := range []string{"20181104", "20181105"} {
		t.Run(date, func(t *testing.T) {
			wire, err := proto.Marshal(&gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
				Entity: []*gtfsrt.FeedEntity{{Id: proto.String("prediction"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{TripId: proto.String("trip"), StartDate: proto.String(date)},
					StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
						StopSequence: proto.Uint32(1), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Delay: proto.Int32(5)},
					}},
				}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := ParseRealtime(wire, &ParseRealtimeOptions{Timezone: loc})
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Trips) != 1 {
				t.Fatalf("got %d trips, want one", len(got.Trips))
			}
			trip := got.Trips[0].ID
			if !trip.HasStartDate || trip.StartDate.Format("20060102") != date {
				t.Errorf("parsed HasStartDate=%t, StartDate=%s for valid start_date %s", trip.HasStartDate, trip.StartDate, date)
			}
		})
	}
}
