package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeAlertCommunicationAndImpactPeriods(t *testing.T) {
	const start = 1800000000
	alert := &gtfsrt.Alert{}
	var periods []byte
	for _, tc := range []struct {
		tag         protowire.Number
		from, until uint64
	}{
		{2, start, start + 3600},
		{3, start + 900, start + 1800},
	} {
		value, err := proto.Marshal(&gtfsrt.TimeRange{Start: proto.Uint64(tc.from), End: proto.Uint64(tc.until)})
		if err != nil {
			t.Fatal(err)
		}
		periods = protowire.AppendTag(periods, tc.tag, protowire.BytesType)
		periods = protowire.AppendBytes(periods, value)
	}
	alert.ProtoReflect().SetUnknown(periods)
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{Id: proto.String("planned-detour"), Alert: alert}},
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Alerts) != 1 {
		t.Fatalf("got %d alerts, want 1", len(parsed.Alerts))
	}
	got := parsed.Alerts[0]
	if impacts := got.ImpactPeriods; len(impacts) != 1 || impacts[0].StartsAt == nil ||
		impacts[0].StartsAt.Unix() != start+900 || impacts[0].EndsAt == nil || impacts[0].EndsAt.Unix() != start+1800 {
		t.Errorf("impact periods = %+v, want the separate service disruption window", impacts)
	}
	if len(got.ActivePeriods) != 0 || len(got.CommunicationPeriods) != 1 {
		t.Errorf("legacy and communication periods = %+v, %+v; want only the communication period", got.ActivePeriods, got.CommunicationPeriods)
	}
	for _, tc := range []struct {
		at      int64
		visible bool
	}{
		{start - 1, false}, {start, true}, {start + 1800, true}, {start + 3600, false},
	} {
		if visible := got.ActiveAt(time.Unix(tc.at, 0)); visible != tc.visible {
			t.Errorf("ActiveAt(%d) = %t, want %t", tc.at, visible, tc.visible)
		}
	}
}
