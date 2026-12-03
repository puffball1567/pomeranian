package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenFieldReplacement(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	first := r.owner
	r.owner = n + 20
	fresh := r.owner
	install := func(v *projectionReferenceResource, p int64) int64 { v.owner = p; return v.owner }
	forwarded := install(&r, n+30)
	r.owner += 3
	cloned := r.owner
	r.second = n + 50
	if flag {
		r.second = n + 40
	}
	chosen := r.second
	r.gate = !r.gate
	gate := int64(0)
	if r.gate {
		gate = 1
	}
	s.owner = n + 60
	recursive := s.owner
	trace := int64(2)
	r.owner = n + 80
	if flag {
		trace = 1
		r.owner = n + 70
	}
	selected := r.owner
	r.owner = n + 90
	r.tag += 10
	s.owner += 4
	ok := int64(0)
	if r.metaOK {
		ok = 1
	}
	values := []int64{first, fresh, forwarded, cloned, chosen, gate, recursive, selected, r.owner, r.second, r.tag, s.owner, s.second, s.tag, trace, n + 1, -n + 1, r.data[0], r.data[1], r.lookup["key\x00"], r.lookup["key\x00"], int64(len(r.items)), ok, ok}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + r.label + "|" + r.label + "|" + s.metaText + "|" + r.metaText + "|" + strings.Join(items, ",")
}
