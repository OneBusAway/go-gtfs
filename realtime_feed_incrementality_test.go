package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeHeaderIncrementality(t *testing.T) {
	for _, kind := range []gtfsrt.FeedHeader_Incrementality{gtfsrt.FeedHeader_FULL_DATASET, gtfsrt.FeedHeader_DIFFERENTIAL} {
		feed := &gtfsrt.FeedMessage{Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0"), Incrementality: kind.Enum()}}
		wire, err := proto.Marshal(feed)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := ParseRealtime(wire, nil)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.Incrementality == nil || *parsed.Incrementality != kind {
			t.Errorf("lost explicit header incrementality %s", kind)
		}
	}
}
