package gtfs

import (
	"testing"
	"time"
)

func TestRealtimeAlertActiveAt(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	end := now.Add(time.Hour)
	later := end.Add(time.Hour)
	for _, c := range []struct {
		alert Alert
		at    time.Time
		want  bool
	}{
		{Alert{}, now, true},
		{Alert{IsDeleted: true}, now, false},
		{Alert{ActivePeriods: []AlertActivePeriod{{StartsAt: &now, EndsAt: &end}, {StartsAt: &later}}}, now, true},
		{Alert{ActivePeriods: []AlertActivePeriod{{StartsAt: &now, EndsAt: &end}, {StartsAt: &later}}}, end, false},
		{Alert{ActivePeriods: []AlertActivePeriod{{StartsAt: &later}}}, later, true},
		{Alert{ActivePeriods: []AlertActivePeriod{{EndsAt: &end}}}, now, true},
	} {
		lookup, ok := any(c.alert).(interface{ ActiveAt(time.Time) bool })
		if !ok {
			t.Fatal("Alert has no active-period lookup")
		}
		if got := lookup.ActiveAt(c.at); got != c.want {
			t.Errorf("at %v: got %t, want %t", c.at, got, c.want)
		}
	}
}
