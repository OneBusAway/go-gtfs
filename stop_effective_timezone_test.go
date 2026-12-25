package gtfs

import (
	"testing"
)

func TestEffectiveStopTimezone(t *testing.T) {
	station := &Stop{Type: StopType_Station, Timezone: "Europe/Paris"}
	parentWithoutTimezone := &Stop{Type: StopType_Station}
	for _, c := range []struct {
		stop *Stop
		want string
	}{
		{&Stop{Parent: station, Timezone: "Europe/London"}, "Europe/Paris"},
		{&Stop{Parent: parentWithoutTimezone, Timezone: "Europe/London"}, "Europe/Berlin"},
		{&Stop{Timezone: "Europe/London"}, "Europe/London"},
	} {
		if got := c.stop.EffectiveTimezone("Europe/Berlin"); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
