package gtfs

import (
	"strconv"
	"testing"
)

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

func TestParseRouteType_ExtendedTaxiAndFunicular(t *testing.T) {
	if got := parseRouteType_GTFSStatic("1500"); got != RouteType_TaxiService {
		t.Errorf("parseRouteType_GTFSStatic(\"1500\") = %v (%s), want RouteType_TaxiService", got, got)
	}
	if got := parseRouteType_GTFSStatic(" 1500 "); got != RouteType_TaxiService {
		t.Errorf("parseRouteType_GTFSStatic(\" 1500 \") = %v (%s), want RouteType_TaxiService", got, got)
	}

	raw := int32(1500)
	if got := parseRouteType_GTFSRealtime(&raw); got != RouteType_TaxiService {
		t.Errorf("parseRouteType_GTFSRealtime(1500) = %v (%s), want RouteType_TaxiService", got, got)
	}

	static := parseFaresV2Feed(t, map[string][]string{
		"routes.txt": {"route_id,route_type", "route_id,3", "taxi_route,1500"},
	})
	if len(static.Routes) != 2 || static.Routes[1].Type != RouteType_TaxiService {
		t.Errorf("static routes = %+v, want taxi_route with Type=RouteType_TaxiService", static.Routes)
	}

	if got := RouteType_Funicular_1.String(); got != "FUNICULAR_1" {
		t.Errorf("RouteType_Funicular_1.String() = %q, want \"FUNICULAR_1\"", got)
	}

	for code := RouteType_Tram; code <= RouteType_HorseDrawnCarriage; code++ {
		name := code.String()
		if name == "UNKNOWN" {
			continue
		}
		if got := parseRouteType_GTFSStatic(strconv.Itoa(int(code))); got != code {
			t.Errorf("round-trip parseRouteType_GTFSStatic(%d) = %v, want %v", code, got, code)
		}
	}
	if got := parseRouteType_GTFSStatic(strconv.Itoa(int(RouteType_Funicular_1))); got != RouteType_Funicular_1 {
		t.Errorf("round-trip RouteType_Funicular_1 = %v", got)
	}
}
