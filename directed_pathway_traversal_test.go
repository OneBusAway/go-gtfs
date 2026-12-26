package gtfs

import (
	"testing"
)

func TestDirectedPathwayTraversal(t *testing.T) {
	from, to := &Stop{Id: "platform"}, &Stop{Id: "entrance"}
	for _, c := range []struct {
		twoWay      bool
		start, want *Stop
		sign        string
	}{
		{false, from, to, "Exit"},
		{false, to, nil, ""},
		{true, to, from, "Platform"},
		{true, &Stop{Id: "other"}, nil, ""},
	} {
		pathway := Pathway{From: from, To: to, IsBidirectional: c.twoWay, SignpostedAs: "Exit", ReversedSignpostedAs: "Platform"}
		traverse, ok := any(pathway).(interface {
			TraverseFrom(*Stop) (*Stop, string, bool)
		})
		if !ok {
			t.Fatal("Pathway has no directed traversal lookup")
		}
		end, sign, ok := traverse.TraverseFrom(c.start)
		if end != c.want || sign != c.sign || ok != (c.want != nil) {
			t.Errorf("from %v: got %v, %q, %t", c.start, end, sign, ok)
		}
	}
}
