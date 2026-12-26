package gtfs

import (
	"iter"
	"strings"
)

// languageTagFallbacks tries the tag and its less specific forms. Drop
// extension singletons with their final subtag, as in RFC 4647 lookup.
func languageTagFallbacks(preference string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for tag := preference; tag != ""; {
			if !yield(tag) {
				return
			}
			separator := strings.LastIndexByte(tag, '-')
			if separator < 0 {
				return
			}
			tag = tag[:separator]
			tail := strings.LastIndexByte(tag, '-')
			if len(tag)-tail == 2 {
				if tail < 0 {
					return
				}
				tag = tag[:tail]
			}
		}
	}
}
