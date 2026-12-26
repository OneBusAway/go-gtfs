package gtfs

import "testing"

func TestLocalizedBoardingHeadsignUsesTheSelectedVisit(t *testing.T) {
	tr := NewTranslator([]Translation{{TableName: "trips", FieldName: "trip_headsign", RecordId: "t", Language: "fr", Translation: "Gare"}, {TableName: "stop_times", FieldName: "stop_headsign", RecordId: "t", RecordSubId: "20", Language: "fr", Translation: "Aéroport"}})
	trip := ScheduledTrip{ID: "t", Headsign: "Station", StopTimes: []ScheduledStopTime{{StopSequence: 10}, {StopSequence: 20, Headsign: "Airport"}, {StopSequence: 30, Headsign: "Harbor"}, {StopSequence: 40}}}
	for i, want := range []string{"Gare", "Aéroport", "Harbor", "Gare"} {
		if got := trip.BoardingHeadsign(trip.StopTimes[i], tr, "fr"); got != want {
			t.Errorf("stop %d: got %q, want %q", i, got, want)
		}
	}
	if got := trip.BoardingHeadsign(trip.StopTimes[1], nil, "fr"); got != "Airport" {
		t.Fatalf("untranslated sign %q", got)
	}
}
