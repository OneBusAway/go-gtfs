package gtfs_test

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeShapes(t *testing.T) {
	shape := &gtfsrt.Shape{ShapeId: ptr("detour-west"), EncodedPolyline: ptr("_p~iF~ps|U_ulLnnqC")}
	other := &gtfsrt.Shape{ShapeId: ptr("detour-east"), EncodedPolyline: ptr("_ulLnnqC_mqNvxqA")}
	update := &gtfsrt.TripUpdate{
		Trip: &gtfsrt.TripDescriptor{TripId: ptr("template"), ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED.Enum()},
		TripProperties: &gtfsrt.TripUpdate_TripProperties{
			TripId: ptr("duplicate"), StartDate: ptr("20261225"), StartTime: ptr("10:00:00"), ShapeId: shape.ShapeId,
		},
	}
	got := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		{Id: ptr("shape-1"), Shape: shape}, {Id: ptr("trip"), TripUpdate: update}, {Id: ptr("shape-2"), Shape: other},
	}, nil)
	if len(got.Shapes) != 2 || !proto.Equal(got.Shapes[0], shape) || !proto.Equal(got.Shapes[1], other) {
		t.Fatalf("realtime shapes = %v", got.Shapes)
	}
	if len(got.Trips) != 1 || got.Trips[0].TripProperties.GetShapeId() != got.Shapes[0].GetShapeId() {
		t.Error("realtime trip no longer references its shape")
	}
}
