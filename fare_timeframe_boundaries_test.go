package gtfs

import (
	"testing"

	"github.com/OneBusAway/go-gtfs/warnings"
)

func TestTimeframeRejectsEmptyAndReversedIntervals(t *testing.T) {
	parsed := parseFaresV2Feed(t, legRuleFiles(map[string][]string{
		"timeframes.txt": {
			"timeframe_group_id,start_time,end_time,service_id",
			"reversed,09:00:00,07:00:00,service_id",
			"empty,08:00:00,08:00:00,service_id",
			"valid,07:00:00,09:00:00,service_id",
		},
		"fare_leg_rules.txt": {
			"leg_group_id,from_timeframe_group_id,fare_product_id",
			"reverse-rule,reversed,Bus",
			"empty-rule,empty,Bus",
			"valid-rule,valid,Bus",
		},
	}))
	if len(parsed.Timeframes) != 1 || parsed.Timeframes[0].GroupId != "valid" {
		t.Fatalf("timeframes = %+v, want only valid", parsed.Timeframes)
	}
	if len(parsed.FareLegRules) != 1 || parsed.FareLegRules[0].LegGroupId != "valid-rule" {
		t.Fatalf("fare rules = %+v, want only valid-rule", parsed.FareLegRules)
	}
	invalid := map[string]bool{}
	for _, warning := range warningKinds(parsed.Warnings) {
		if detail, ok := warning.(warnings.TimeframeInvalid); ok && detail.Reason == "start_time must be before end_time" {
			invalid[detail.TimeframeGroupID] = true
		}
	}
	if !invalid["reversed"] || !invalid["empty"] {
		t.Errorf("expected both rejected intervals to be reported, saw %v", warningKinds(parsed.Warnings))
	}
}
