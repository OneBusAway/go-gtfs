package gtfs

import (
	"slices"
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestPayloadlessRealtimeDeletion(t *testing.T) {
	feed := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0"), Incrementality: gtfsrt.FeedHeader_DIFFERENTIAL.Enum()},
		Entity: []*gtfsrt.FeedEntity{
			{Id: proto.String("retired-shape"), IsDeleted: proto.Bool(true)},
			{Id: proto.String("untagged")},
			{Id: proto.String("retired-stop"), IsDeleted: proto.Bool(true)},
		},
	}
	data, err := proto.Marshal(feed)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRealtime(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"retired-shape", "retired-stop"}
	if !slices.Equal(parsed.PayloadlessDeletions, want) {
		t.Fatalf("got %v, want %v", parsed.PayloadlessDeletions, want)
	}
}
