package gtfs_test

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestActiveAlertsForUsesTargetTimeAndDeletions(t *testing.T) {
	makeAlert := func(id, route string, start, end uint64) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: ptr(id), Alert: &gtfsrt.Alert{
			CommunicationPeriod: []*gtfsrt.TimeRange{{Start: ptr(start), End: ptr(end)}},
			InformedEntity:      []*gtfsrt.EntitySelector{{RouteId: ptr(route)}},
		}}
	}
	deleted := makeAlert("deleted", "R", 100, 300)
	deleted.IsDeleted = ptr(true)
	feed := testutil.MustParse(t, nil, []*gtfsrt.FeedEntity{
		makeAlert("current", "R", 100, 300),
		makeAlert("other-route", "Q", 100, 300),
		makeAlert("ended", "R", 100, 200),
		makeAlert("future", "R", 201, 300),
		makeAlert("withdrawn", "R", 100, 300),
		{Id: ptr("withdrawn"), IsDeleted: ptr(true)},
		deleted,
	}, nil)
	got := feed.ActiveAlertsFor(gtfs.AlertTarget{RouteID: "R", DirectionID: gtfs.DirectionID_Unspecified}, time.Unix(200, 0))
	if len(got) != 1 || got[0].ID != "current" {
		t.Fatalf("display alerts = %+v, want the current alert for route R", got)
	}
}
