package gtfs

import (
	"math"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// Simple helper: parse "08:00:00" to time.Duration
func dur(s string) time.Duration {
	t, _ := time.Parse("15:04:05", s)
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second
}
func almostEq(a, b time.Duration) bool {
	return math.Abs(float64(a-b)) < float64(time.Second)
}

// --- Tests for interpolateStopTimes (equal, no distance) ---

func TestInterpolateStopTimes_Normal(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:05:00"), ExactTimes: true},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 4, ArrivalTime: dur("08:30:00"), DepartureTime: dur("08:35:00"), ExactTimes: true},
	}
	// Evenly spaced from the 08:05 departure to the 08:30 arrival.
	wantArr := []time.Duration{dur("08:00:00"), dur("08:13:20"), dur("08:21:40"), dur("08:30:00")}
	wantDep := []time.Duration{dur("08:05:00"), dur("08:13:20"), dur("08:21:40"), dur("08:35:00")}
	wantTimePoint := []bool{true, false, false, true}

	got := interpolateStopTimes(st)
	for i := range got {
		if !almostEq(got[i].ArrivalTime, wantArr[i]) {
			t.Errorf("normal: arrival %d: want %v got %v", i, wantArr[i], got[i].ArrivalTime)
		}
		if !almostEq(got[i].DepartureTime, wantDep[i]) {
			t.Errorf("normal: depart %d: want %v got %v", i, wantDep[i], got[i].DepartureTime)
		}
		if got[i].ExactTimes != wantTimePoint[i] {
			t.Errorf("timepoint %d: want %v got %v", i, wantTimePoint[i], got[i].ExactTimes)
		}
	}
}

func TestInterpolateStopTimes_MissingFirst(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: dur("08:30:00"), DepartureTime: dur("08:35:00")},
	}
	got := interpolateStopTimes(st)
	// The first two should remain missingTime, last should be as input
	if got[0].ArrivalTime != missingTime || got[1].ArrivalTime != missingTime {
		t.Errorf("first missing: arrivals should remain missingTime, got: %v %v", got[0].ArrivalTime, got[1].ArrivalTime)
	}
	if got[0].DepartureTime != missingTime || got[1].DepartureTime != missingTime {
		t.Errorf("first missing: departures should remain missingTime, got: %v %v", got[0].DepartureTime, got[1].DepartureTime)
	}
	if !almostEq(got[2].ArrivalTime, dur("08:30:00")) {
		t.Errorf("first missing: last arrival wrong, got %v", got[2].ArrivalTime)
	}
	if !almostEq(got[2].DepartureTime, dur("08:35:00")) {
		t.Errorf("first missing: last depart wrong, got %v", got[2].DepartureTime)
	}
}

func TestInterpolateStopTimes_MissingLast(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:05:00")},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime},
	}
	got := interpolateStopTimes(st)
	// The first should be as input, the last two should remain missingTime
	if !almostEq(got[0].ArrivalTime, dur("08:00:00")) {
		t.Errorf("last missing: first arrival wrong, got %v", got[0].ArrivalTime)
	}
	if !almostEq(got[0].DepartureTime, dur("08:05:00")) {
		t.Errorf("last missing: first depart wrong, got %v", got[0].DepartureTime)
	}
	if got[1].ArrivalTime != missingTime || got[2].ArrivalTime != missingTime {
		t.Errorf("last missing: arrivals should remain missingTime, got: %v %v", got[1].ArrivalTime, got[2].ArrivalTime)
	}
	if got[1].DepartureTime != missingTime || got[2].DepartureTime != missingTime {
		t.Errorf("last missing: departures should remain missingTime, got: %v %v", got[1].DepartureTime, got[2].DepartureTime)
	}
}

func TestInterpolateStopTimes_EqualBoundingTimes(t *testing.T) {
	// Minute-granularity schedules often repeat a time across timepoints; the
	// stops between them are at that same time, not left untimed.
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00")},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 4, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00")},
	}
	got := interpolateStopTimes(st)
	for i := 1; i <= 2; i++ {
		if got[i].ArrivalTime != dur("08:00:00") || got[i].DepartureTime != dur("08:00:00") {
			t.Errorf("record %d = %v/%v, want 08:00:00", i+1, got[i].ArrivalTime, got[i].DepartureTime)
		}
	}
}

// --- Tests for interpolateStopTimesByShapeDist (distance-weighted) ---

func TestInterpolateStopTimesByShapeDist_Normal(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:05:00"), ShapeDistanceTraveled: ptr(0.0), ExactTimes: true},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(3.5)},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(7.0)},
		{StopSequence: 4, ArrivalTime: dur("08:30:00"), DepartureTime: dur("08:35:00"), ShapeDistanceTraveled: ptr(10.5), ExactTimes: true},
	}
	// Evenly spaced from the 08:05 departure to the 08:30 arrival.
	wantArr := []time.Duration{dur("08:00:00"), dur("08:13:20"), dur("08:21:40"), dur("08:30:00")}
	wantDep := []time.Duration{dur("08:05:00"), dur("08:13:20"), dur("08:21:40"), dur("08:35:00")}
	wantTimePoint := []bool{true, false, false, true}

	got := interpolateStopTimesByShapeDist(st)
	for i := range got {
		if !almostEq(got[i].ArrivalTime, wantArr[i]) {
			t.Errorf("shape normal: arrival %d: want %v got %v", i, wantArr[i], got[i].ArrivalTime)
		}
		if !almostEq(got[i].DepartureTime, wantDep[i]) {
			t.Errorf("shape normal: depart %d: want %v got %v", i, wantDep[i], got[i].DepartureTime)
		}
		if got[i].ExactTimes != wantTimePoint[i] {
			t.Errorf("timepoint %d: want %v got %v", i, wantTimePoint[i], got[i].ExactTimes)
		}
	}
}

func TestInterpolateStopTimesByShapeDist_MissingFirst(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(0.0)},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(3.5)},
		{StopSequence: 3, ArrivalTime: dur("08:30:00"), DepartureTime: dur("08:35:00"), ShapeDistanceTraveled: ptr(10.5)},
	}
	got := interpolateStopTimesByShapeDist(st)
	// The first two should remain missingTime, last should be as input
	if got[0].ArrivalTime != missingTime || got[1].ArrivalTime != missingTime {
		t.Errorf("shape first missing: arrivals should remain missingTime, got: %v %v", got[0].ArrivalTime, got[1].ArrivalTime)
	}
	if got[0].DepartureTime != missingTime || got[1].DepartureTime != missingTime {
		t.Errorf("shape first missing: departures should remain missingTime, got: %v %v", got[0].DepartureTime, got[1].DepartureTime)
	}
	if !almostEq(got[2].ArrivalTime, dur("08:30:00")) {
		t.Errorf("shape first missing: last arrival wrong, got %v", got[2].ArrivalTime)
	}
	if !almostEq(got[2].DepartureTime, dur("08:35:00")) {
		t.Errorf("shape first missing: last depart wrong, got %v", got[2].DepartureTime)
	}
}

func TestInterpolateStopTimesByShapeDist_MissingLast(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:05:00"), ShapeDistanceTraveled: ptr(0.0)},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(3.5)},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(10.5)},
	}
	got := interpolateStopTimesByShapeDist(st)
	// The first should be as input, the last two should remain missingTime
	if !almostEq(got[0].ArrivalTime, dur("08:00:00")) {
		t.Errorf("shape last missing: first arrival wrong, got %v", got[0].ArrivalTime)
	}
	if !almostEq(got[0].DepartureTime, dur("08:05:00")) {
		t.Errorf("shape last missing: first depart wrong, got %v", got[0].DepartureTime)
	}
	if got[1].ArrivalTime != missingTime || got[2].ArrivalTime != missingTime {
		t.Errorf("shape last missing: arrivals should remain missingTime, got: %v %v", got[1].ArrivalTime, got[2].ArrivalTime)
	}
	if got[1].DepartureTime != missingTime || got[2].DepartureTime != missingTime {
		t.Errorf("shape last missing: departures should remain missingTime, got: %v %v", got[1].DepartureTime, got[2].DepartureTime)
	}
}

func TestInterpolateStopTimesByShapeDist_NilDistanceFallsBackToEven(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: ptr(0.0), ExactTimes: true},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(9.0)},
		{StopSequence: 4, ArrivalTime: dur("08:30:00"), DepartureTime: dur("08:30:00"), ShapeDistanceTraveled: ptr(10.0), ExactTimes: true},
	}
	wantArr := []time.Duration{dur("08:00:00"), dur("08:10:00"), dur("08:20:00"), dur("08:30:00")}

	got := interpolateStopTimesByShapeDist(st)
	for i := range got {
		if !almostEq(got[i].ArrivalTime, wantArr[i]) {
			t.Errorf("nil distance: arrival %d: want %v got %v", i, wantArr[i], got[i].ArrivalTime)
		}
		if !almostEq(got[i].DepartureTime, wantArr[i]) {
			t.Errorf("nil distance: depart %d: want %v got %v", i, wantArr[i], got[i].DepartureTime)
		}
	}
}

func TestInterpolateStopTimesByShapeDist_NilEndpointDistanceFallsBackToEven(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00")},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(9.0)},
		{StopSequence: 3, ArrivalTime: dur("08:20:00"), DepartureTime: dur("08:20:00"), ShapeDistanceTraveled: ptr(10.0)},
	}
	got := interpolateStopTimesByShapeDist(st)
	if !almostEq(got[1].ArrivalTime, dur("08:10:00")) {
		t.Errorf("nil endpoint distance: want 08:10:00 got %v", got[1].ArrivalTime)
	}
}

func TestScheduledStopTime_IsWindowedAndIsFlex(t *testing.T) {
	window := dur("08:00:00")
	for _, tc := range []struct {
		desc         string
		st           ScheduledStopTime
		wantWindowed bool
		wantFlex     bool
	}{
		{desc: "timed stop", st: ScheduledStopTime{Stop: &Stop{Id: "s"}}, wantWindowed: false, wantFlex: false},
		{desc: "windowed stop", st: ScheduledStopTime{Stop: &Stop{Id: "s"}, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}}, wantWindowed: true, wantFlex: true},
		{desc: "only start window", st: ScheduledStopTime{Flex: &FlexStopTime{StartPickupDropOffWindow: &window}}, wantWindowed: false, wantFlex: false},
		{desc: "location without windows", st: ScheduledStopTime{Flex: &FlexStopTime{Location: &Location{Id: "l"}}}, wantWindowed: false, wantFlex: true},
		{desc: "group without windows", st: ScheduledStopTime{Flex: &FlexStopTime{LocationGroup: &LocationGroup{Id: "g"}}}, wantWindowed: false, wantFlex: true},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			if got := tc.st.IsWindowed(); got != tc.wantWindowed {
				t.Errorf("IsWindowed() = %v, want %v", got, tc.wantWindowed)
			}
			if got := tc.st.IsFlex(); got != tc.wantFlex {
				t.Errorf("IsFlex() = %v, want %v", got, tc.wantFlex)
			}
		})
	}
}

func TestInterpolateTimedStopTimes_SkipsWindowedRecords(t *testing.T) {
	window := dur("08:00:00")
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ExactTimes: true},
		{StopSequence: 2, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 4, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}},
		{StopSequence: 5, ArrivalTime: dur("08:40:00"), DepartureTime: dur("08:40:00"), ExactTimes: true},
	}
	got := interpolateTimedStopTimes(st, false)

	if len(got) != 5 {
		t.Fatalf("got %d records, want 5", len(got))
	}
	for i, want := range []int{1, 2, 3, 4, 5} {
		if got[i].StopSequence != want {
			t.Errorf("record %d has stop_sequence %d, want %d (stop_sequence order must be preserved)", i, got[i].StopSequence, want)
		}
	}
	if !almostEq(got[2].ArrivalTime, dur("08:20:00")) || !almostEq(got[2].DepartureTime, dur("08:20:00")) {
		t.Errorf("timed record 3 = %v/%v, want 08:20:00 (even interpolation over the timed records only)", got[2].ArrivalTime, got[2].DepartureTime)
	}
	for _, i := range []int{1, 3} {
		if got[i].ArrivalTime != 0 || got[i].DepartureTime != 0 {
			t.Errorf("windowed record %d got times %v/%v, want none", i+1, got[i].ArrivalTime, got[i].DepartureTime)
		}
		if !got[i].IsWindowed() {
			t.Errorf("windowed record %d lost its window", i+1)
		}
	}
}

func TestInterpolateTimedStopTimes_ByShapeDistanceIgnoresWindowedRecordWithoutDistance(t *testing.T) {
	// A windowed record has no shape_dist_traveled. Before partitioning, the
	// shape-distance interpolation dereferenced it and panicked.
	window := dur("08:00:00")
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: ptr(0.0)},
		{StopSequence: 2, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(7.5)},
		{StopSequence: 4, ArrivalTime: dur("08:40:00"), DepartureTime: dur("08:40:00"), ShapeDistanceTraveled: ptr(10.0)},
	}
	got := interpolateTimedStopTimes(st, true)
	if !almostEq(got[2].ArrivalTime, dur("08:30:00")) {
		t.Errorf("timed record 3 = %v, want 08:30:00 (distance-weighted: 7.5 of 10)", got[2].ArrivalTime)
	}
	if got[1].ArrivalTime != 0 {
		t.Errorf("windowed record got time %v, want none", got[1].ArrivalTime)
	}
}

func TestInterpolateTimedStopTimes_AllWindowedIsUnchanged(t *testing.T) {
	window := dur("08:00:00")
	st := []ScheduledStopTime{
		{StopSequence: 1, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}},
		{StopSequence: 2, Flex: &FlexStopTime{StartPickupDropOffWindow: &window, EndPickupDropOffWindow: &window}},
	}
	got := interpolateTimedStopTimes(st, true)
	if len(got) != 2 || got[0].StopSequence != 1 || got[1].StopSequence != 2 {
		t.Errorf("all-windowed trip changed: %+v", got)
	}
}

func TestInterpolateTimedStopTimes_EmptyIsNil(t *testing.T) {
	if got := interpolateTimedStopTimes(nil, false); got != nil {
		t.Errorf("got %v, want nil so cmp.Diff on Static keeps matching", got)
	}
}

func TestInterpolateTimedStopTimes_AllTimedMatchesInterpolator(t *testing.T) {
	newTrip := func() []ScheduledStopTime {
		return []ScheduledStopTime{
			{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: ptr(0.0)},
			{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(2.5)},
			{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(5.0)},
			{StopSequence: 4, ArrivalTime: dur("08:40:00"), DepartureTime: dur("08:40:00"), ShapeDistanceTraveled: ptr(10.0)},
		}
	}
	for _, tc := range []struct {
		desc         string
		byShapeDist  bool
		interpolator func([]ScheduledStopTime) []ScheduledStopTime
	}{
		{desc: "even", byShapeDist: false, interpolator: interpolateStopTimes},
		{desc: "by shape distance", byShapeDist: true, interpolator: interpolateStopTimesByShapeDist},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			got := interpolateTimedStopTimes(newTrip(), tc.byShapeDist)
			if diff := cmp.Diff(got, tc.interpolator(newTrip())); diff != "" {
				t.Errorf("interpolateTimedStopTimes mismatch (-got +want):\n%s", diff)
			}
		})
	}
}

func TestInterpolateTimedStopTimes_AllTimedDoesNotAllocate(t *testing.T) {
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00")},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 3, ArrivalTime: missingTime, DepartureTime: missingTime},
		{StopSequence: 4, ArrivalTime: dur("08:40:00"), DepartureTime: dur("08:40:00")},
	}
	// interpolateStopTimes works in place; partitioning an all-timed trip
	// must not add a copy.
	allocs := testing.AllocsPerRun(100, func() {
		interpolateTimedStopTimes(st, false)
	})
	if allocs != 0 {
		t.Errorf("got %v allocations per call, want 0", allocs)
	}
}

func TestInterpolateStopTimesByShapeDist_OutOfRangeDistanceFallsBackToEven(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: f(0)},
		// A distance past the end bound would put this stop after 08:20.
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: f(300)},
		{StopSequence: 3, ArrivalTime: dur("08:20:00"), DepartureTime: dur("08:20:00"), ShapeDistanceTraveled: f(100)},
	}
	got := interpolateStopTimesByShapeDist(st)
	if !almostEq(got[1].ArrivalTime, dur("08:10:00")) || !almostEq(got[1].DepartureTime, dur("08:10:00")) {
		t.Errorf("got %v/%v, want 08:10:00 (even interpolation)", got[1].ArrivalTime, got[1].DepartureTime)
	}
}

func TestInterpolateStopTimesByShapeDist_EqualBoundingTimes(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	st := []ScheduledStopTime{
		{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: f(0)},
		{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: f(40)},
		{StopSequence: 3, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: f(100)},
	}
	got := interpolateStopTimesByShapeDist(st)
	if got[1].ArrivalTime != dur("08:00:00") || got[1].DepartureTime != dur("08:00:00") {
		t.Errorf("got %v/%v, want 08:00:00", got[1].ArrivalTime, got[1].DepartureTime)
	}
}

func TestInterpolateStopTimesByShapeDist_NonFiniteDistanceFallsBack(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		desc  string
		dists [3]float64
	}{
		{desc: "NaN middle", dists: [3]float64{0, math.NaN(), 100}},
		{desc: "NaN start", dists: [3]float64{math.NaN(), 50, 100}},
		{desc: "+Inf end", dists: [3]float64{0, 50, math.Inf(1)}},
		{desc: "-Inf start", dists: [3]float64{math.Inf(-1), 50, 100}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			st := []ScheduledStopTime{
				{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: f(tc.dists[0])},
				{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: f(tc.dists[1])},
				{StopSequence: 3, ArrivalTime: dur("08:20:00"), DepartureTime: dur("08:20:00"), ShapeDistanceTraveled: f(tc.dists[2])},
			}
			got := interpolateStopTimesByShapeDist(st)
			if !almostEq(got[1].ArrivalTime, dur("08:10:00")) || !almostEq(got[1].DepartureTime, dur("08:10:00")) {
				t.Errorf("got %v/%v, want 08:10:00 (even interpolation)", got[1].ArrivalTime, got[1].DepartureTime)
			}
		})
	}
}

func TestInterpolateStopTimesByShapeDist_RequiresStrictlyIncreasingDistances(t *testing.T) {
	f := func(v float64) *float64 {
		return &v
	}

	tests := []struct {
		name      string
		distances [4]float64
		want      [2]time.Duration
	}{
		{
			name:      "increasing distances use shape interpolation",
			distances: [4]float64{0, 300, 700, 1000},
			want: [2]time.Duration{
				dur("08:18:00"),
				dur("08:42:00"),
			},
		},
		{
			name:      "decreasing intermediate distance falls back to even",
			distances: [4]float64{0, 700, 300, 1000},
			want: [2]time.Duration{
				dur("08:20:00"),
				dur("08:40:00"),
			},
		},
		{
			name:      "repeated intermediate distance falls back to even",
			distances: [4]float64{0, 300, 300, 1000},
			want: [2]time.Duration{
				dur("08:20:00"),
				dur("08:40:00"),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := []ScheduledStopTime{
				{
					StopSequence:          1,
					ArrivalTime:           dur("08:00:00"),
					DepartureTime:         dur("08:00:00"),
					ShapeDistanceTraveled: f(tc.distances[0]),
				},
				{
					StopSequence:          2,
					ArrivalTime:           missingTime,
					DepartureTime:         missingTime,
					ShapeDistanceTraveled: f(tc.distances[1]),
				},
				{
					StopSequence:          3,
					ArrivalTime:           missingTime,
					DepartureTime:         missingTime,
					ShapeDistanceTraveled: f(tc.distances[2]),
				},
				{
					StopSequence:          4,
					ArrivalTime:           dur("09:00:00"),
					DepartureTime:         dur("09:00:00"),
					ShapeDistanceTraveled: f(tc.distances[3]),
				},
			}

			got := interpolateStopTimesByShapeDist(st)

			for i := 1; i <= 2; i++ {
				want := tc.want[i-1]

				if got[i].ArrivalTime != want {
					t.Errorf(
						"stop %d arrival = %v, want %v",
						i+1, got[i].ArrivalTime, want,
					)
				}

				if got[i].DepartureTime != want {
					t.Errorf(
						"stop %d departure = %v, want %v",
						i+1, got[i].DepartureTime, want,
					)
				}
			}
		})
	}
}

func TestInterpolate_DwellAtTimedStopStaysThere(t *testing.T) {
	// The vehicle waits 20 minutes at stop 3, so an untimed stop before it must
	// be left before 08:10, and one after it can't be reached before 08:30.
	for _, tc := range []struct {
		desc        string
		byShapeDist bool
		want2       string
		want4       string
	}{
		{desc: "even", byShapeDist: false, want2: "08:05:00", want4: "08:35:00"},
		{desc: "by shape distance", byShapeDist: true, want2: "08:08:00", want4: "08:32:00"},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			got := interpolateTimedStopTimes([]ScheduledStopTime{
				{StopSequence: 1, ArrivalTime: dur("08:00:00"), DepartureTime: dur("08:00:00"), ShapeDistanceTraveled: ptr(0.0)},
				{StopSequence: 2, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(8.0)},
				{StopSequence: 3, ArrivalTime: dur("08:10:00"), DepartureTime: dur("08:30:00"), ShapeDistanceTraveled: ptr(10.0)},
				{StopSequence: 4, ArrivalTime: missingTime, DepartureTime: missingTime, ShapeDistanceTraveled: ptr(12.0)},
				{StopSequence: 5, ArrivalTime: dur("08:40:00"), DepartureTime: dur("08:40:00"), ShapeDistanceTraveled: ptr(20.0)},
			}, tc.byShapeDist)
			for i, want := range map[int]string{1: tc.want2, 3: tc.want4} {
				if !almostEq(got[i].ArrivalTime, dur(want)) || !almostEq(got[i].DepartureTime, dur(want)) {
					t.Errorf("stop %d = %v/%v, want %s", i+1, got[i].ArrivalTime, got[i].DepartureTime, want)
				}
			}
			for i := 1; i < len(got); i++ {
				if got[i].ArrivalTime < got[i-1].DepartureTime {
					t.Errorf("stop %d arrival %v is before stop %d departure %v", i+1, got[i].ArrivalTime, i, got[i-1].DepartureTime)
				}
			}
		})
	}
}
