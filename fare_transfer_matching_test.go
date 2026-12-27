package gtfs

import (
	"slices"
	"testing"
	"time"
)

func TestMatchingFareTransferRules(t *testing.T) {
	feed := parseFaresV2Feed(t, transferRuleFiles(map[string][]string{
		"fare_leg_rules.txt": {"leg_group_id,network_id,fare_product_id", "g1,n1,Bus", "g2,n2,Bus2", "g3,,Bus"},
		"fare_transfer_rules.txt": {
			"from_leg_group_id,to_leg_group_id,transfer_count,duration_limit,duration_limit_type,fare_transfer_type,fare_product_id",
			"g1,g1,-1,,,2,Bus",
			"g1,g1,1,900,2,0,",
			"g1,g1,2,1800,2,1,Bus2",
			"g1,g1,2,1800,2,0,Bus",
			"g1,g2,,600,2,2,Bus2",
			"g2,,,,,1,Bus",
			",,,,,2,",
		},
	}))
	if len(feed.FareTransferRules) != 7 {
		t.Fatalf("got %d parsed rules, want 7 (%v)", len(feed.FareTransferRules), feed.Warnings)
	}

	base := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name, from, to string
		count          int
		wait           time.Duration
		want           []string
	}{
		{"smallest allowance and inclusive time", "g1", "g1", 1, 15 * time.Minute, []string{""}},
		{"select over an expired lower allowance", "g1", "g1", 1, 15*time.Minute + time.Second, []string{"Bus2", "Bus"}},
		{"retain tied options in file order", "g1", "g1", 2, 27 * time.Minute, []string{"Bus2", "Bus"}},
		{"unlimited after finite allowance exhausted", "g1", "g1", 3, 0, []string{"Bus"}},
		{"unlimited after duration exhausted", "g1", "g1", 1, 31 * time.Minute, []string{"Bus"}},
		{"directional exact pair", "g1", "g2", 1, 10 * time.Minute, []string{"Bus2"}},
		{"expired exact pair has no blank fallback", "g1", "g2", 1, 11 * time.Minute, nil},
		{"blank destination excludes named groups", "g2", "g1", 1, 0, nil},
		{"blank destination covers unnamed group", "g2", "g3", 1, 0, []string{"Bus"}},
		{"blank sides cover groups left out on both sides", "g3", "g3", 1, 0, []string{""}},
		{"unknown groups are ineligible", "missing", "g3", 1, 0, nil},
		{"cross-group rule only covers one transfer", "g1", "g2", 2, 0, nil},
		{"zero transfers", "g1", "g1", 0, 0, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			var products []string
			for _, rule := range feed.MatchingFareTransferRules(FareTransferQuery{
				FromLegGroupID: test.from,
				ToLegGroupID:   test.to,
				TransferCount:  test.count,
				FirstDeparture: base.Add(-15 * time.Minute),
				FirstArrival:   base,
				LastDeparture:  base.Add(test.wait),
				LastArrival:    base.Add(test.wait + 20*time.Minute),
			}) {
				products = append(products, rule.FareProductId)
			}
			if !slices.Equal(products, test.want) {
				t.Fatalf("matched products = %q, want %q", products, test.want)
			}
		})
	}
}
