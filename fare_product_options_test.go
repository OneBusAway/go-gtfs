package gtfs

import (
	"slices"
	"testing"
)

func TestFareProductOptions(t *testing.T) {
	feed := parseFaresV2Feed(t, map[string][]string{
		"rider_categories.txt": {"rider_category_id,rider_category_name,is_default_fare_category", "adult,Adult,1", "youth,Youth,0"},
		"fare_media.txt":       {"fare_media_id,fare_media_name,fare_media_type", "card,Transit card,2", "cash,,0"},
		"fare_products.txt": {
			"fare_product_id,fare_product_name,rider_category_id,fare_media_id,amount,currency",
			"ride,Adult card,adult,card,3.00,USD",
			"ride,Youth card,youth,card,1.25,USD",
			"ride,Cash any rider,,cash,2.50,USD",
			"ride,Adult media unknown,adult,,4.00,USD",
			"youth_pass,Youth pass,youth,card,15.00,USD",
		},
	})
	if len(feed.FareProducts) != 5 {
		t.Fatalf("parsed %d fare products, want five", len(feed.FareProducts))
	}
	for _, tt := range []struct {
		name, id, category, media string
		want                      []string
	}{
		{"default and general", "ride", "", "", []string{"Adult card", "Cash any rider", "Adult media unknown"}},
		{"default card", "ride", "", "card", []string{"Adult card"}},
		{"youth and general", "ride", "youth", "", []string{"Youth card", "Cash any rider"}},
		{"youth card", "ride", "youth", "card", []string{"Youth card"}},
		{"explicit cash without media", "ride", "", "cash", []string{"Cash any rider"}},
		{"restricted fare is not a default", "youth_pass", "", "", nil},
		{"unknown medium", "ride", "adult", "app", nil},
		{"unknown fare", "unknown", "", "", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var names []string
			for _, product := range feed.FareProductOptions(tt.id, tt.category, tt.media) {
				names = append(names, product.Name)
			}
			if !slices.Equal(names, tt.want) {
				t.Fatalf("product options = %v, want %v", names, tt.want)
			}
		})
	}
}
