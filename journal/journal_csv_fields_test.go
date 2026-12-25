package journal

import (
	"bytes"
	"encoding/csv"
	"testing"
)

func TestJournalCSVQuotedFields(t *testing.T) {
	j := Journal{Trips: []Trip{{
		TripUID: "run,1", TripID: "line \"A\"", RouteID: "outer, city", VehicleID: "vehicle,1",
		StopTimes: []StopTime{{StopID: "stop,3", Track: ptr("Track \"A\""), AssignedStopID: ptr("west,platform")}},
	}}}
	csvs, err := j.ExportToCsv()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		data []byte
		want map[int]string
	}{
		{csvs.TripsCsv, map[int]string{0: "run,1", 1: "line \"A\"", 2: "outer, city", 5: "vehicle,1"}},
		{csvs.StopTimesCsv, map[int]string{0: "run,1", 1: "stop,3", 2: "Track \"A\"", 8: "west,platform"}},
	} {
		rows, err := csv.NewReader(bytes.NewReader(c.data)).ReadAll()
		if err != nil {
			t.Fatalf("read exported CSV: %v", err)
		}
		if len(rows) != 2 {
			t.Fatalf("expected one data row: %v", rows)
		}
		for i, want := range c.want {
			if rows[1][i] != want {
				t.Errorf("column %d: got %q, want %q", i, rows[1][i], want)
			}
		}
	}
}
