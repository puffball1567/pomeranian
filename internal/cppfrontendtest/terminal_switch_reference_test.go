package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenTerminalSwitch(seed int64) string {
	n := seed % 1000
	flag := seed%2 == 0
	a, b := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	oldLabel := a.label
	var picked projectionReferenceResource
	switch seed % 4 {
	case 0:
		picked = a
	case 1:
		a.owner += 3
		picked = a
	case 2:
		if seed%3 == 0 {
			picked = b
		} else {
			picked = a
		}
	default:
		if seed > 0 {
			picked = a
		} else {
			picked = b
		}
	}
	ba, bb := projectionReferenceFresh(n+20), projectionReferenceFresh(n+30)
	var boolPicked projectionReferenceResource
	switch flag {
	case true:
		if ba.tag > 0 {
			boolPicked = ba
		} else {
			boolPicked = bb
		}
	default:
		switch ba.tag % 3 {
		case 0:
			boolPicked = bb
		default:
			boolPicked = ba
		}
	}
	ta, tb := projectionReferenceFresh(n+40), projectionReferenceFresh(n+50)
	key := "missing\x00"
	if seed%3 == 0 {
		key = ta.label
	} else if seed%3 == 1 {
		key = tb.label
	}
	var textPicked projectionReferenceResource
	switch key {
	case ta.label:
		textPicked = ta
	case tb.label:
		tb.second += 4
		textPicked = tb
	default:
		tb.tag += 7
		textPicked = tb
	}
	r := projectionReferenceFresh(n + 60)
	var partial int64
	switch seed % 3 {
	case 0:
		partial = r.owner + r.tag
	case 1:
		r.owner += 5
		partial = r.owner + r.tag
	default:
		r.tag += 2
		partial = r.owner + r.tag
	}
	conditional := projectionReferenceFresh(n + 70)
	switch flag {
	case true:
		if conditional.tag > 0 {
			conditional.tag += 9
		}
	}
	depth := seed % 4
	if depth < 0 {
		depth = -depth
	}
	recursive := projectionReferenceFresh(n + 80)
	for i := int64(0); i < depth; i++ {
		recursive.tag++
	}
	fromLoop := projectionReferenceFresh(n + 90)
	if (n+90)%2 != 0 {
		fromLoop.tag++
	}
	after := projectionReferenceFresh(n + 100)
	if seed%2 == 0 {
		after.tag += 11
	}
	cb := func(v int64) int64 {
		switch v % 2 {
		case 0:
			return v + 3
		default:
			return v + 4
		}
	}
	var gate int64
	if picked.gate {
		gate = 1
	}
	values := []int64{picked.owner, picked.tag, picked.second, picked.owner + picked.tag, boolPicked.owner, boolPicked.tag, textPicked.owner, textPicked.tag, textPicked.second, partial, conditional.owner, conditional.tag, recursive.owner, recursive.tag, fromLoop.owner, fromLoop.tag, after.owner + after.tag, 0, depth, picked.data[0], boolPicked.items[0], textPicked.lookup["key\x00"], gate, int64(len(key)), cb(n), cb(-n)}
	dispose := 2*(n+110) + 2
	if flag {
		dispose += 5
	} else {
		dispose += 7
	}
	values = append(values, dispose)
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(recursive.items))
	for i, v := range recursive.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + oldLabel + "|" + picked.label + "|" + boolPicked.metaText + "|" + key + "|" + textPicked.label + "|" + strings.Join(items, ",")
}
