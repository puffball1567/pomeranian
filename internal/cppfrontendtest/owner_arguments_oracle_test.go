package cppfrontendtest

import (
	"strconv"
	"strings"
)

// The oracle uses ordinary Go values, explicit calls and a scalar event log.
func handwrittenOwnerArguments(seed int64) string {
	n := seed % 1000
	events := []int64{}
	step := func(tag, value int64) int64 { events = append(events, tag); return value }
	p := n
	r := projectionReferenceFresh(n + 10)
	a := p + step(1, 3)
	p += step(2, 5)
	b := p
	c := r.owner + r.tag + step(3, 7)
	delta := step(4, 11)
	r.owner += delta
	r.tag += 2
	d := r.owner + r.tag
	before := p + step(5, 13)
	e := p + step(6, 17)
	f := r.owner + r.tag + step(7, 19)
	kept := n + 20 + step(8, 23)
	left, right := step(9, 1), step(10, 2)
	last := step(11, 3)
	ordered := kept + left + right + last
	target, other := n+30, n+40
	target += other + step(12, 2)
	direct := n + 50 + 3
	staged := n + 50 + step(13, 3)
	consumed := other + step(14, 5)
	callback := n + step(15, 7)
	values := []int64{a, b, c, d, before, e, f, kept, ordered, target, 0, direct, staged, 2, 2, consumed, callback, int64(len(events))}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	var log strings.Builder
	for _, tag := range events {
		log.WriteString(strconv.FormatInt(tag, 10))
		log.WriteByte(',')
	}
	return strings.Join(text, "|") + "|" + log.String() + "|arguments\x00"
}
