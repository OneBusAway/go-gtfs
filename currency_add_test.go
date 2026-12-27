package gtfs

import (
	"math"
	"testing"
)

func TestCurrencyAdditionKeepsParsedFarePrecision(t *testing.T) {
	feed := parseFaresV2Feed(t, map[string][]string{"fare_products.txt": {
		"fare_product_id,fare_product_name,amount,currency",
		"base,Base fare,2.5,USD", "supplement,Zone supplement,0.025,USD", "foreign,Other fare,1.00,CAD",
	}})
	first, second, foreign := feed.FareProducts[0].Amount, feed.FareProducts[1].Amount, feed.FareProducts[2].Amount
	if got, ok := first.Add(second); !ok || got != (CurrencyAmount{Units: 2525, Scale: 3, Currency: "USD"}) {
		t.Fatalf("fare total = %+v, %t; want exactly 2.525 USD", got, ok)
	}
	if _, ok := first.Add(foreign); ok {
		t.Error("added amounts in different currencies")
	}
	if _, ok := (CurrencyAmount{Units: math.MaxInt64, Currency: "USD"}).Add(CurrencyAmount{Units: 1, Currency: "USD"}); ok {
		t.Error("accepted a sum outside the supported amount range")
	}
	a, b := CurrencyAmount{Units: 1, Scale: 0, Currency: "USD"}, CurrencyAmount{Units: -8_000_000_000_000_000_000, Scale: 19, Currency: "USD"}
	if got, ok := a.Add(b); !ok || got.Units != 2_000_000_000_000_000_000 || got.Scale != 19 {
		t.Errorf("sum with an intermediate outside int64 = %+v, %t", got, ok)
	}
}
