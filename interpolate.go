package gtfs

import (
	"math"
	"time"
)

// missingTime marks a stop time with neither arrival nor departure time so
// interpolation can distinguish an untimed stop from a 00:00:00 timepoint.
const missingTime = time.Duration(-1)

// interpolateStopTimes fills missing times evenly; see fillGaps. It modifies
// times in place and returns it, or nil when times is empty.
func interpolateStopTimes(times []ScheduledStopTime) []ScheduledStopTime {
	return fillGaps(times, false)
}

// interpolateStopTimesByShapeDist fills missing times using
// shape_dist_traveled as the weight; see fillGaps. A gap in which any record
// (including the two bounding timed records) has no distance falls back to
// even interpolation for that gap. It modifies times in place and returns it,
// or nil when times is empty.
func interpolateStopTimesByShapeDist(times []ScheduledStopTime) []ScheduledStopTime {
	return fillGaps(times, true)
}

// fillGaps gives each untimed stop between two timed ones a time between the
// departure from the one before and the arrival at the one after. The stop's
// arrival and departure are both that time, so a dwell at a timed stop isn't
// spread over its neighbors, where a departure could end up later than the
// arrival at the next stop. Untimed stops at either end of the trip, or
// between times that decrease, stay missing.
func fillGaps(times []ScheduledStopTime, byShapeDist bool) []ScheduledStopTime {
	n := len(times)
	if n == 0 {
		return nil
	}
	for i := 0; i < n; {
		if !isUntimed(&times[i]) {
			i++
			continue
		}
		startIdx, endIdx := i-1, i
		for endIdx < n && isUntimed(&times[endIdx]) {
			endIdx++
		}
		i = endIdx
		if startIdx < 0 || endIdx >= n {
			continue
		}
		startTime, endTime := times[startIdx].DepartureTime, times[endIdx].ArrivalTime
		if endTime < startTime {
			continue
		}
		intervals := endIdx - startIdx
		var dists []float64
		weighted := false
		if byShapeDist {
			dists, weighted = gapShapeDistances(times[startIdx : endIdx+1])
		}
		for j := 1; j < intervals; j++ {
			t := startTime + time.Duration(j)*((endTime-startTime)/time.Duration(intervals))
			if weighted {
				w := (dists[j] - dists[0]) / (dists[intervals] - dists[0])
				t = startTime + time.Duration(float64(endTime-startTime)*w)
			}
			times[startIdx+j].ArrivalTime = t
			times[startIdx+j].DepartureTime = t
		}
	}
	return times
}

// isUntimed reports whether a stop time has neither an arrival nor a
// departure. parseArrivalDeparture never leaves only one of them missing.
func isUntimed(stopTime *ScheduledStopTime) bool {
	return stopTime.ArrivalTime == missingTime && stopTime.DepartureTime == missingTime
}

// gapShapeDistances returns the shape distances of every record in gap, or
// false when any record has a missing or non-finite distance, or when the
// distances do not strictly increase across the gap.
func gapShapeDistances(gap []ScheduledStopTime) ([]float64, bool) {
	dists := make([]float64, len(gap))
	for i := range gap {
		if gap[i].ShapeDistanceTraveled == nil {
			return nil, false
		}
		d := *gap[i].ShapeDistanceTraveled
		if math.IsNaN(d) || math.IsInf(d, 0) {
			return nil, false
		}
		dists[i] = d
	}
	for i := 1; i < len(dists); i++ {
		if dists[i] <= dists[i-1] {
			return nil, false
		}
	}
	return dists, true
}

// interpolateTimedStopTimes fills in missing arrival/departure times on the
// timed records of a trip. Windowed records legitimately carry no times, so
// they are removed from the interpolation input (not merely skipped when
// writing) and put back in stop_sequence order afterwards. stopTimes must
// already be sorted by StopSequence.
func interpolateTimedStopTimes(stopTimes []ScheduledStopTime, byShapeDist bool) []ScheduledStopTime {
	if len(stopTimes) == 0 {
		return nil
	}
	interpolate := interpolateStopTimes
	if byShapeDist {
		interpolate = interpolateStopTimesByShapeDist
	}
	// Most trips have no windowed records, and the interpolator works in
	// place, so partitioning them would only add copies.
	if !hasWindowedStopTime(stopTimes) {
		return interpolate(stopTimes)
	}
	timed := make([]ScheduledStopTime, 0, len(stopTimes))
	windowed := make([]ScheduledStopTime, 0, len(stopTimes))
	for _, stopTime := range stopTimes {
		if stopTime.IsWindowed() {
			windowed = append(windowed, stopTime)
		} else {
			timed = append(timed, stopTime)
		}
	}
	if len(timed) == 0 {
		return stopTimes
	}
	return mergeByStopSequence(interpolate(timed), windowed)
}

// hasWindowedStopTime reports whether any record carries a pickup/drop-off
// window.
func hasWindowedStopTime(stopTimes []ScheduledStopTime) bool {
	for i := range stopTimes {
		if stopTimes[i].IsWindowed() {
			return true
		}
	}
	return false
}

// mergeByStopSequence merges two StopSequence-sorted slices into one.
func mergeByStopSequence(a, b []ScheduledStopTime) []ScheduledStopTime {
	merged := make([]ScheduledStopTime, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i].StopSequence <= b[j].StopSequence {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}
