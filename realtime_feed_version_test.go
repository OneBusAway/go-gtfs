package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeFeedVersion(t *testing.T) {
	header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")}
	wire := protowire.AppendTag(nil, 4, protowire.BytesType)
	header.ProtoReflect().SetUnknown(protowire.AppendString(wire, "winter-2026"))
	encoded, err := proto.Marshal(&gtfsrt.FeedMessage{Header: header})
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseRealtime(encoded, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.FeedVersion == nil || *out.FeedVersion != "winter-2026" {
		t.Fatal("parsed realtime feed lost the supplied GTFS Schedule feed version")
	}
}
