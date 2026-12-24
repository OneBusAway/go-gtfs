package gtfs

import "testing"

func TestParseExactTimes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  ExactTimes
		valid bool
	}{
		{"empty defaults to frequency based", "", FrequencyBased, true},
		{"zero is frequency based", "0", FrequencyBased, true},
		{"one is schedule based", "1", ScheduleBased, true},
		{"two is invalid", "2", FrequencyBased, false},
		{"nonnumeric is invalid", "abc", FrequencyBased, false},
		{"whitespace is trimmed", " 1 ", ScheduleBased, true},
		{"whitespace defaults to frequency based", "   ", FrequencyBased, true},
		{"whitespace around zero is accepted", " 0 ", FrequencyBased, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, valid := parseExactTimes(tc.input)

			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}

			if valid != tc.valid {
				t.Errorf("got valid=%v, want %v", valid, tc.valid)
			}
		})
	}
}
