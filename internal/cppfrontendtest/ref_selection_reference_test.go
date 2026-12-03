package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenRefSelection(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	read := func(p *int64) int64 {
		if p == nil {
			return 0
		}
		return *p
	}
	truth := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	guards := int64(0)
	guard := func(v bool) bool { guards++; return v }
	var view *int64
	if guard(flag) {
		view = &r.owner
	} else if guard(!flag) {
		view = &s.owner
	}
	alias := view
	var nullable, inverse *int64
	if flag {
		nullable = alias
	} else {
		inverse = &s.second
	}
	var inner *int64
	if flag {
		if n > 0 {
			inner = &r.second
		} else {
			inner = alias
		}
	} else {
		inner = &s.second
	}
	forward, param := &s.second, &s.second
	if flag {
		forward = alias
		param = &r.second
	}
	values := []int64{read(view), read(alias), read(nullable), read(inverse), read(inner), truth(view == alias), truth(view == &r.owner), truth(view == &s.owner), truth(nullable != nil), 1, truth(nullable != nil && read(nullable) > 0), read(forward), read(param), read(view), guards + 2}
	oldLabel := r.label
	r.owner = n + 40
	s.owner = n + 50
	r.tag++
	s.tag++
	after := s.owner
	if flag {
		after = r.owner
	}
	r.owner = n + 60
	s.owner = n + 70
	callback := func(v int64) int64 {
		a, b := projectionReferenceFresh(v), projectionReferenceFresh(v+1)
		old := b.owner
		if v >= 0 {
			old = a.owner
		}
		a.owner = v + 3
		b.owner = v + 4
		return old + a.owner + b.owner
	}
	values = append(values, after, r.owner, s.owner, r.tag, s.tag, callback(n), callback(-n))
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + oldLabel + "|" + s.label + "|" + strings.Join(items, ",")
}
