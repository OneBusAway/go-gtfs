package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestAlertImpactsAtUsesOnlyPublishedImpactPeriods(t *testing.T) {
	const start = 1800000000
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: proto.String("detour"),
			Alert: &gtfsrt.Alert{
				CommunicationPeriod: []*gtfsrt.TimeRange{{Start: proto.Uint64(start), End: proto.Uint64(start + 3600)}},
				ImpactPeriod:        []*gtfsrt.TimeRange{{Start: proto.Uint64(start + 900), End: proto.Uint64(start + 1800)}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := ParseRealtime(wire, nil)
	if err != nil || len(feed.Alerts) != 1 {
		t.Fatalf("parse realtime = %+v, %v, want one alert", feed, err)
	}
	alert := feed.Alerts[0]
	for _, instant := range []int64{start + 899, start + 900, start + 1799, start + 1800} {
		at := time.Unix(instant, 0)
		want := instant >= start+900 && instant < start+1800
		if !alert.ActiveAt(at) || alert.ImpactsAt(at) != want {
			t.Errorf("at %v, got displayed=%t affected=%t, want displayed=true affected=%t",
				at, alert.ActiveAt(at), alert.ImpactsAt(at), want)
		}
	}
	inside := time.Unix(start+1200, 0)
	alert.IsDeleted = true
	if alert.ImpactsAt(inside) {
		t.Error("deleted alert was returned as an active impact")
	}
	alert.IsDeleted = false
	alert.ImpactPeriods = nil
	if !alert.ActiveAt(inside) || alert.ImpactsAt(inside) {
		t.Error("an informative window alone should not declare a service impact")
	}
}
