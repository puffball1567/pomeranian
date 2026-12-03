package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenFieldRefs(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s, t := projectionReferenceFresh(n), projectionReferenceFresh(n+10), projectionReferenceFresh(n)
	read := func(v *int64) int64 {
		if v == nil {
			return 0
		}
		return *v
	}
	truth := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	observe := func(v *projectionReferenceResource) int64 { return read(&v.owner) + v.tag }
	view, alias, second, foreign := &r.owner, &r.owner, &r.second, &t.owner
	var missing *int64
	observed, copied, other := read(view), read(alias), read(second)
	same, different, differentField := truth(view == alias), truth(view == foreign), truth(view == second)
	present, missingValue, nullSame := truth(view != nil), read(missing), truth(missing == nil)
	snapshot, nested := read(view), read(alias)
	s.owner = read(view) + 7
	s.tag++
	independent := s.owner
	gate, lazy := truth(r.gate), read(second)
	if flag {
		lazy = read(view)
	}
	andValue, orValue := truth(view != nil && read(view) > 0), truth(missing != nil || read(second) > 0)
	during := observe(&r)
	r.owner = n + 20
	r.tag += 2
	after := observe(&r)
	immediate := read(&r.owner)
	r.owner = n + 30
	r.tag += read(&r.owner)
	movedValue := observe(&r)
	values := []int64{observed, copied, other, same, different, differentField, present, missingValue, nullSame, snapshot, nested, independent, gate, lazy, andValue, orValue, during, after, immediate, movedValue, s.tag, 2*n + 9, -2*n + 9, s.owner, r.lookup["key\x00"]}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + r.label + "|" + r.label + "|" + s.metaText + "|" + strings.Join(items, ",")
}
