package gtfs

import (
	"container/heap"
	"math"
	"slices"
	"time"
)

// PathwayStep is a pathway travelled in a particular direction, with the
// signage for that direction. The pathway still describes the original edge.
type PathwayStep struct {
	Pathway *Pathway
	From    *Stop
	To      *Stop
	Sign    string
}

// PathwayRoute finds a route with the fewest pathway links between two stops
// in this feed. It respects one-way connections and preserves directional
// signage. When allow is not nil only steps it accepts may be used. The stops
// must be the pointers from this feed. A stop routed to itself needs no steps.
func (feed *Static) PathwayRoute(from, to *Stop, allow func(PathwayStep) bool) ([]PathwayStep, bool) {
	if from == nil || to == nil {
		return nil, false
	}
	if from == to {
		return nil, true
	}

	outgoing := feed.pathwaysByEndpoint()

	previous := map[*Stop]PathwayStep{from: {}}
	queue := []*Stop{from}
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, pathway := range outgoing[current] {
			next, sign, ok := pathway.TraverseFrom(current)
			if !ok {
				continue
			}
			if _, visited := previous[next]; visited {
				continue
			}
			step := PathwayStep{Pathway: pathway, From: current, To: next, Sign: sign}
			if allow != nil && !allow(step) {
				continue
			}
			previous[next] = step
			if next == to {
				return assemblePathwayRoute(previous, from, to), true
			}
			queue = append(queue, next)
		}
	}
	return nil, false
}

// FastestPathwayRoute finds a station route with the shortest published
// travel time. It considers only directed traversals with positive times
// and applies allow when it is non-nil. Missing times cannot establish a
// comparable route and are excluded.
func (feed *Static) FastestPathwayRoute(from, to *Stop, allow func(PathwayStep) bool) ([]PathwayStep, time.Duration, bool) {
	if from == nil || to == nil {
		return nil, 0, false
	}
	if from == to {
		return nil, 0, true
	}
	outgoing := feed.pathwaysByEndpoint()
	best := map[*Stop]int64{from: 0}
	previous := make(map[*Stop]PathwayStep)
	queue := pathwayTimeQueue{{stop: from}}
	for len(queue) > 0 {
		current := heap.Pop(&queue).(pathwayTimeVisit)
		if current.seconds != best[current.stop] {
			continue
		}
		if current.stop == to {
			return assemblePathwayRoute(previous, from, to), time.Duration(current.seconds) * time.Second, true
		}
		for _, pathway := range outgoing[current.stop] {
			seconds := pathway.TraversalTime
			if seconds == nil || *seconds <= 0 {
				continue
			}
			next, sign, ok := pathway.TraverseFrom(current.stop)
			if !ok {
				continue
			}
			total := current.seconds + int64(*seconds)
			if known, exists := best[next]; (exists && total >= known) || total > int64(math.MaxInt64/time.Second) {
				continue
			}
			step := PathwayStep{Pathway: pathway, From: current.stop, To: next, Sign: sign}
			if allow != nil && !allow(step) {
				continue
			}
			best[next], previous[next] = total, step
			heap.Push(&queue, pathwayTimeVisit{stop: next, seconds: total})
		}
	}
	return nil, 0, false
}

func (feed *Static) pathwaysByEndpoint() map[*Stop][]*Pathway {
	outgoing := make(map[*Stop][]*Pathway)
	for i := range feed.Pathways {
		pathway := &feed.Pathways[i]
		if pathway.From == nil || pathway.To == nil {
			continue
		}
		outgoing[pathway.From] = append(outgoing[pathway.From], pathway)
		if pathway.IsBidirectional {
			outgoing[pathway.To] = append(outgoing[pathway.To], pathway)
		}
	}
	return outgoing
}

func assemblePathwayRoute(previous map[*Stop]PathwayStep, from, to *Stop) []PathwayStep {
	var route []PathwayStep
	for to != from {
		step := previous[to]
		route = append(route, step)
		to = step.From
	}
	slices.Reverse(route)
	return route
}

type pathwayTimeVisit struct {
	stop    *Stop
	seconds int64
}

type pathwayTimeQueue []pathwayTimeVisit

func (q pathwayTimeQueue) Len() int           { return len(q) }
func (q pathwayTimeQueue) Less(i, j int) bool { return q[i].seconds < q[j].seconds }
func (q pathwayTimeQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }

func (q *pathwayTimeQueue) Push(entry any) {
	*q = append(*q, entry.(pathwayTimeVisit))
}

func (q *pathwayTimeQueue) Pop() any {
	last := len(*q) - 1
	entry := (*q)[last]
	(*q)[last] = pathwayTimeVisit{}
	*q = (*q)[:last]
	return entry
}
