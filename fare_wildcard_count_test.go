package gtfs

import (
	"testing"
)

func TestWildcardFareTransferCount(t *testing.T) {
	out := parseFaresV2Feed(t, transferRuleFiles(map[string][]string{
		"fare_transfer_rules.txt": {
			"from_leg_group_id,to_leg_group_id,transfer_count,fare_transfer_type",
			",,2,1", ",,,1",
		},
	}))
	if len(out.FareTransferRules) != 1 || out.FareTransferRules[0].TransferCount != nil {
		t.Fatalf("want one wildcard rule without a count, got %+v", out.FareTransferRules)
	}
	if len(out.Warnings) != 1 {
		t.Errorf("want one warning, got %v", out.Warnings)
	}
}
