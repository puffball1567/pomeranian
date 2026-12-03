package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenBorrowSwitch(seed int64) string {
	n := seed % 1000
	key := seed % 5
	if key < 0 {
		key = -key
	}
	flag := seed%2 == 0
	r := projectionReferenceFresh(n)
	var total, trace int64
	mark := func(tag, value int64) int64 { trace = trace*11 + tag; return value + r.owner }
	subject := mark(1, key)
	switch subject {
	case mark(2, 0):
		local := projectionReferenceFresh(n + 3)
		view := &local.owner
		if flag {
			view = &r.owner
		}
		total += *view
		r.owner = n + 10
		total += local.owner + local.tag
		fallthrough
	case mark(3, 1):
		local := n + 4
		view := &local
		total += *view
		total += local
		r.tag++
	default:
		local := n + 5
		view := &local
		total += *view
		r.owner = n + 20
		fallthrough
	case mark(4, 2):
		if flag {
			view := &r.second
			total += *view
		} else {
			r.second += 2
			total += r.second
		}
		r.tag += 2
	case mark(5, 3):
		view := &r.owner
		for i := 0; i < 2; i++ {
			total += *view
		}
	}
	values := []int64{total, trace, r.owner, r.second, r.tag}
	observed := r.second
	if flag {
		view := &r.owner
		observed = *view
	}
	var textResult, textTrace int64
	textMark := func(tag int64, text string) string {
		textTrace = textTrace*11 + tag
		return text + strconv.FormatInt(r.owner, 10)
	}
	text := "missing\x00"
	if seed%3 == 0 {
		text = "key\x00"
	} else if seed%3 == 1 {
		text = "other\x00"
	}
	switch textMark(1, text) {
	case textMark(2, "key\x00"):
		view := &r.owner
		textResult = *view
	default:
		local := r.owner + 40
		textResult = local
	case textMark(3, "other\x00"):
		local := r.owner + 30
		textResult = local
	}

	var loopSum int64
	for i := int64(0); i < 4; i++ {
		switch i {
		case 0:
			local := r.owner + i
			view := &local
			loopSum += *view
			fallthrough
		case 1:
			r.tag++
			if i == 1 {
				continue
			}
		case 2:
			local := projectionReferenceFresh(i)
			view := &local.owner
			loopSum += *view
			r.second++
		default:
			local := i
			loopSum += local
		}
		loopSum += 10
	}
	late := r.owner + r.tag
	var noMatch int64
	switch int64(99) {
	case r.owner:
		noMatch = 7
	}
	produced := n + 3
	if n%3 == 0 {
		produced = n + 1
	} else if n%3 == 1 {
		produced = n + 2
	}
	callback := func(v int64) int64 {
		own := v
		var snapshot int64
		switch v % 2 {
		case 0:
			view := &own
			snapshot = *view
		default:
			local := v + 1
			snapshot = local
		}
		own = v + 2
		return snapshot + own
	}
	values = append(values, observed, textResult, textTrace, loopSum, r.tag, r.second, late, noMatch, produced, callback(n), callback(-n), 0, n+90, r.tag, r.data[0], r.lookup["key\x00"], 1)
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + r.label + "|" + r.metaText + "|" + strings.Join(items, ",")
}
