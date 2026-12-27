package gtfs

import "slices"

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
	if to == nil {
		return nil, false
	}
	return feed.pathwayRoute(from, func(stop *Stop) bool { return stop == to }, allow)
}

func (feed *Static) pathwayRoute(from *Stop, destination func(*Stop) bool, allow func(PathwayStep) bool) ([]PathwayStep, bool) {
	if from == nil {
		return nil, false
	}
	if destination(from) {
		return nil, true
	}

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
			if destination(next) {
				var route []PathwayStep
				for next != from {
					step = previous[next]
					route = append(route, step)
					next = step.From
				}
				slices.Reverse(route)
				return route, true
			}
			queue = append(queue, next)
		}
	}
	return nil, false
}

// LocalizedSign returns the sign for the actual direction of the step. Pass
// the feed's default language and requested languages, in preference order.
// Without a matching translation, it returns the sign from the pathway.
func (step PathwayStep) LocalizedSign(translator *Translator, defaultLanguage string, preferences ...string) string {
	if translator == nil || step.Pathway == nil {
		return step.Sign
	}
	field := "signposted_as"
	if step.From == step.Pathway.To && step.From != step.Pathway.From {
		field = "reversed_signposted_as"
	}
	if sign, ok := translator.TranslatePreferred(TranslationLookup{
		TableName:  "pathways",
		FieldName:  field,
		RecordId:   step.Pathway.Id,
		FieldValue: step.Sign,
		Language:   defaultLanguage,
	}, preferences...); ok {
		return sign
	}
	return step.Sign
}
