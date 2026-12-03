package cppfrontendtest

import (
	"strconv"
	"strings"
)

type setterState struct {
	n     int64
	text  string
	rows  []int64
	tag   int64
	meta  string
	minus bool
}

func (p setterState) clone() setterState { p.rows = append([]int64(nil), p.rows...); return p }
func (p setterState) total() int64 {
	call := int64(6)
	if p.minus {
		call = 1
	}
	return p.n + int64(len(p.text)+len(p.rows)+len(p.meta)) + p.tag + call
}
func (p *setterState) number(v int64) {
	if v < 0 {
		p.n = -v
		return
	}
	p.n = v + 1
}
func (p *setterState) word(v string) { p.text = v + "!" }

// Go models a setter as an update of an independently owned value, committed
// only after its body succeeds. Slices are copied explicitly at value seams.
func handwrittenClassSetters(seed int64) string {
	n := seed % 1000
	text := "long-owned-abcdefghijklmnopqrstuvwxyz\x00\xff" + strconv.FormatInt(seed, 10)
	p := setterState{n, text, []int64{n, n + 1}, n + 2, text + "meta", false}
	before := p.clone()
	bound := before.total
	saved := func(v int64) int64 { return v + 3 }
	p.number(n - 5)
	first := p.n
	p.word(text)
	p.rows = append([]int64{n + 1, n + 2}, p.n)
	p.tag = n + 3 + p.n
	p.meta = text + "detail"
	p.minus = true
	rows := append([]int64(nil), p.rows...)
	tag, meta := p.tag, p.meta
	snapshot := p.clone()
	changed := p.clone()
	changed.number(n + 7)
	changed.word("helper")
	failed := p.clone()
	old := failed.n
	failed.n = -1
	failed.n = old
	error := int64(0)
	// The setter handles its source error internally and restores its numeric field.
	p = failed
	failure := p.clone()
	p.number(n + 2)
	next := p.n
	positive := n
	if positive < 0 {
		positive = -positive
	}
	positive += 10
	p.n = positive
	p.text = "checked"
	values := []int64{before.n, before.total(), bound(), first, snapshot.n, snapshot.total(), int64(len(rows)), rows[0], rows[1], rows[2], tag, changed.n, changed.total(), saved(2), 0, failure.n, failure.total(), error, next, p.n, p.total()}
	var parts []string
	for _, v := range values {
		parts = append(parts, strconv.FormatInt(v, 10))
	}
	return strings.Join(parts, "|") + "|" + before.text + "|" + snapshot.text + "|" + changed.text + "|" + failure.text + "|" + p.text + "|" + meta
}
