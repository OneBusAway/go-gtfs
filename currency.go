package gtfs

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// CurrencyAmount is an exact amount of money: Units of 10^-Scale of
// Currency. For example, 2.75 USD is {Units: 275, Scale: 2, Currency: "USD"}.
// It keeps the precision the feed gave, so 2.50 has Scale 2 and 2.5 has
// Scale 1, and never rounds the way a float64 would.
type CurrencyAmount struct {
	Units    int64
	Scale    int
	Currency string
}

// String renders the amount as the feed wrote it, followed by the currency,
// such as "2.75 USD".
func (a CurrencyAmount) String() string {
	digits := strconv.FormatInt(a.Units, 10)
	sign := ""
	if a.Units < 0 {
		sign, digits = "-", digits[1:]
	}
	if a.Scale < 0 && a.Units != 0 {
		digits += strings.Repeat("0", -a.Scale)
	} else if a.Scale > 0 {
		if pad := a.Scale + 1 - len(digits); pad > 0 {
			digits = strings.Repeat("0", pad) + digits
		}
		digits = digits[:len(digits)-a.Scale] + "." + digits[len(digits)-a.Scale:]
	}
	if a.Currency == "" {
		return sign + digits
	}
	return sign + digits + " " + a.Currency
}

// Float64 returns the amount as a float64, for display or approximate
// arithmetic. Use Units and Scale when exactness matters.
func (a CurrencyAmount) Float64() float64 {
	return float64(a.Units) / math.Pow10(a.Scale)
}

// Add returns the exact sum using the finer of the two input scales. It
// reports false if the currencies differ, either currency is empty, or the
// total cannot be represented at that scale.
func (a CurrencyAmount) Add(b CurrencyAmount) (CurrencyAmount, bool) {
	if a.Currency == "" || a.Currency != b.Currency {
		return CurrencyAmount{}, false
	}
	scale := max(a.Scale, b.Scale)
	aUnits, aOK := a.unitsAtScale(scale)
	bUnits, bOK := b.unitsAtScale(scale)
	if !aOK || !bOK {
		return CurrencyAmount{}, false
	}
	sum := aUnits.Add(aUnits, bUnits)
	if !sum.IsInt64() {
		return CurrencyAmount{}, false
	}
	return CurrencyAmount{Units: sum.Int64(), Scale: scale, Currency: a.Currency}, true
}

func (a CurrencyAmount) unitsAtScale(scale int) (*big.Int, bool) {
	units := big.NewInt(a.Units)
	// Add supplies a scale at least as large as this amount's scale.
	// Unsigned subtraction also handles the full range of int scales.
	places := uint(scale) - uint(a.Scale)
	if places == 0 || a.Units == 0 {
		return units, true
	}
	// At twenty places even one rescaled unit cannot fit in int64 after
	// cancellation by the other operand, which is already at this scale.
	if places > 19 {
		return nil, false
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	return units.Mul(units, factor), true
}

// parseCurrencyAmount reads a decimal such as "2.75" or "-1.5", ignoring
// surrounding whitespace. ok is false unless s is an optional minus sign,
// digits, and optionally a point and more digits, that fit in an int64.
func parseCurrencyAmount(s, currency string) (a CurrencyAmount, ok bool) {
	s = strings.TrimSpace(s)
	negative := strings.HasPrefix(s, "-")
	whole, fraction, hasPoint := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	if !allDigits(whole) || (hasPoint && !allDigits(fraction)) {
		return CurrencyAmount{}, false
	}
	units, err := strconv.ParseInt(whole+fraction, 10, 64)
	if err != nil {
		return CurrencyAmount{}, false
	}
	if negative {
		units = -units
	}
	return CurrencyAmount{Units: units, Scale: len(fraction), Currency: currency}, true
}

// allDigits reports whether s is one or more ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
