package gtfs

import (
	"hash/fnv"
	"testing"
	"time"
)

func TestTripHashTiming(t *testing.T) {
	digest := func(d *time.Duration, ts *time.Time) uint64 {
		trip := Trip{Delay: d, Timestamp: ts}
		h := fnv.New64a()
		trip.Hash(h)
		return h.Sum64()
	}
	when := time.Unix(1730000000, 0)
	later := when.Add(time.Minute)
	zero := time.Duration(0)
	late := 2 * time.Minute
	if digest(&late, &when) == digest(&zero, &when) ||
		digest(nil, &when) == digest(&zero, &when) ||
		digest(&late, &when) == digest(&late, &later) ||
		digest(&late, &when) == digest(&late, nil) {
		t.Fatal("Trip.Hash did not distinguish a delay or timestamp change")
	}
}
