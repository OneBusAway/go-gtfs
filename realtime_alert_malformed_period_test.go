package gtfs_test

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestAlertDisplayWindowsKeepMissingAndInvalidSeparate(t *testing.T) {
	at := time.Unix(200, 0)
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		{Id: ptr("unspecified"), Alert: &gtfsrt.Alert{
			ImpactPeriod: []*gtfsrt.TimeRange{{Start: ptr(uint64(253402300800)), End: ptr(uint64(300))}},
		}},
		{Id: ptr("empty"), Alert: &gtfsrt.Alert{CommunicationPeriod: []*gtfsrt.TimeRange{{}}}},
		{Id: ptr("invalid-start"), Alert: &gtfsrt.Alert{CommunicationPeriod: []*gtfsrt.TimeRange{{Start: ptr(uint64(253402300800)), End: ptr(uint64(300))}}}},
		{Id: ptr("open-start"), Alert: &gtfsrt.Alert{CommunicationPeriod: []*gtfsrt.TimeRange{{End: ptr(uint64(300))}}}},
		{Id: ptr("legacy-valid"), Alert: &gtfsrt.Alert{ActivePeriod: []*gtfsrt.TimeRange{{End: ptr(uint64(300))}}}},
		{Id: ptr("malformed-with-legacy"), Alert: &gtfsrt.Alert{CommunicationPeriod: []*gtfsrt.TimeRange{{}},
			ActivePeriod: []*gtfsrt.TimeRange{{End: ptr(uint64(300))}}}},
	}, nil)
	want := map[string]bool{"unspecified": true, "empty": false, "invalid-start": false, "open-start": true, "legacy-valid": true, "malformed-with-legacy": true}
	for _, alert := range feed.Alerts {
		if alert.ID == "unspecified" && len(alert.ImpactPeriods) != 0 {
			t.Error("malformed impact period could imply an operational disruption")
		}
		if got := alert.ActiveAt(at); got != want[alert.ID] {
			t.Errorf("alert %q visibility = %t, want %t", alert.ID, got, want[alert.ID])
		}
		delete(want, alert.ID)
	}
	if len(want) != 0 {
		t.Errorf("missing alerts: %v", want)
	}
}
