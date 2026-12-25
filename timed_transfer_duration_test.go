package gtfs

import (
	"testing"
)

func TestTimedTransferDuration(t *testing.T) {
	out := parseTransfersFeed(t, "from_stop_id,to_stop_id,transfer_type,min_transfer_time",
		"S1,S2,2,", "S1,S2,2,-1", "S1,S2,2,abc", "S1,S2,2,120", "S1,S2,0,")
	if len(out.Transfers) != 2 || out.Transfers[0].MinTransferTime == nil || *out.Transfers[0].MinTransferTime != 120 {
		t.Fatalf("want the valid timed and recommended transfers, got %+v", out.Transfers)
	}
	if len(out.Warnings) != 3 {
		t.Errorf("want three timing warnings, got %v", out.Warnings)
	}
}
