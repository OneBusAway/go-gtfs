package main

import (
	"strings"
	"testing"

	"github.com/OneBusAway/go-gtfs"
)

func TestFormatTripAssignedStopID(t *testing.T) {
	assigned := "platform-2"
	stopID := "S2"
	stopSeq1 := uint32(1)
	stopSeq2 := uint32(2)
	trip := gtfs.Trip{
		ID: gtfs.TripID{ID: "T1"},
		StopTimeUpdates: []gtfs.StopTimeUpdate{
			{StopSequence: &stopSeq1, AssignedStopID: &assigned},
			{StopSequence: &stopSeq2, StopID: &stopID},
		},
	}

	got := formatTrip(trip, 0, true)

	lines := strings.Split(got, "\n")
	var stopLines []string
	for _, line := range lines {
		if strings.Contains(line, "StopSeq ") {
			stopLines = append(stopLines, line)
		}
	}
	if len(stopLines) != 2 {
		t.Fatalf("got %d stop lines in %q, want 2", len(stopLines), got)
	}
	if !strings.Contains(stopLines[0], "AssignedStopID platform-2") {
		t.Errorf("first stop line %q missing %q", stopLines[0], "AssignedStopID platform-2")
	}
	if !strings.Contains(stopLines[1], "AssignedStopID <none>") {
		t.Errorf("second stop line %q missing %q", stopLines[1], "AssignedStopID <none>")
	}
}
