package gtfs

import (
	"testing"
)

func TestEffectiveWheelchairBoarding(t *testing.T) {
	station := Stop{Type: StopType_Station, WheelchairBoarding: WheelchairBoarding(1)}
	for _, c := range []struct {
		stop Stop
		want WheelchairBoarding
	}{
		{Stop{Parent: &station}, 1},
		{Stop{Parent: &station, WheelchairBoarding: 2}, 2},
		{Stop{}, 0},
	} {
		if got := c.stop.EffectiveWheelchairBoarding(); got != c.want {
			t.Errorf("got %v, want %v", got, c.want)
		}
	}
}
