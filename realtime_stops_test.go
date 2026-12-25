package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeAddedStops(t *testing.T) {
	stop := &gtfsrt.Stop{
		StopId:      ptr("temporary"),
		StopName:    temporaryStopText("Temporary Oak Street", "en"),
		TtsStopName: temporaryStopText("Temporary Oak Street platform", "en"),
		StopLat:     ptr(float32(40.7)), StopLon: ptr(float32(-74.1)),
		WheelchairBoarding: gtfsrt.Stop_AVAILABLE.Enum(),
	}
	update := &gtfsrt.TripUpdate{
		Trip: &gtfsrt.TripDescriptor{TripId: ptr("trip")},
		StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
			StopId: stop.StopId, StopSequence: ptr(uint32(1)),
			Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Time: ptr(int64(1798200000))},
		}},
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{{Id: ptr("stop-entity"), Stop: stop}, {Id: ptr("trip"), TripUpdate: update}}, nil)
	if len(got.Stops) != 1 || !proto.Equal(got.Stops[0], stop) {
		t.Fatalf("dynamic stops = %v", got.Stops)
	}
	if len(got.Trips) != 1 || *got.Trips[0].StopTimeUpdates[0].StopID != got.Stops[0].GetStopId() {
		t.Error("prediction no longer references the temporary stop")
	}
}

func temporaryStopText(text, language string) *gtfsrt.TranslatedString {
	return &gtfsrt.TranslatedString{Translation: []*gtfsrt.TranslatedString_Translation{
		{Text: ptr(text), Language: ptr(language)},
	}}
}
