package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenFieldExtraction(seed int64, capacity uint32) string {
	n := seed % 1000
	flag := n%2 == 0
	events := []int64{}
	step := func(tag, value int64) int64 { events = append(events, tag); return value }
	fresh := func(tag, n int64) [2]int64 { step(tag, 0); return [2]int64{n, n + 1} }
	use := func(p, tag, n int64) int64 { step(tag, 0); return p + n }
	r := fresh(1, n)
	a := use(r[0], 2, step(3, 3))
	r = fresh(4, n+1)
	b := use(r[1], 5, step(6, 5))
	r = fresh(7, n+2)
	direct := use(r[0], 8, step(9, 7))
	returned := fresh(10, n+3)[0]
	forwarded := fresh(11, n+4)[1]
	step(12, 0)
	r = fresh(13, n+5)
	step(14, 0)
	repacked := use(r[0], 15, step(16, 11))
	replaced := fresh(17, n+7)[1]
	selected := int64(0)
	if flag {
		selected = fresh(18, n+8)[0]
	} else {
		selected = fresh(19, n+9)[1]
	}
	left, right := fresh(20, n+10), fresh(21, n+11)
	r = right
	if flag {
		r = left
	}
	selectedValue := use(r[1], 22, step(23, 13))
	if flag {
		r = fresh(24, n+12)
	} else {
		r = fresh(25, n+13)
	}
	pairChoice := use(r[0], 26, step(27, 17))
	gate := int64(0)
	if flag {
		gate = fresh(28, n+14)[0]
	} else {
		gate = fresh(29, n+15)[1]
	}
	r = fresh(30, n+16)
	v := use(r[0], 31, step(32, 19))
	ok, pool := int64(0), int64(0)
	if capacity > 0 {
		ok, pool = 1, v
	}
	r = fresh(33, n+17)
	native := use(r[1], 34, step(35, 23))
	r = fresh(36, -n)
	cb := use(r[0], 37, step(38, 29))
	packed := fresh(39, n+18)[0]
	loop := int64(0)
	for j := int64(0); j < 3; j++ {
		r = fresh(40, n+j)
		loop += use(r[1], 41, step(42, 1))
	}
	r = fresh(43, n+19)
	mutable := use(r[0], 44, step(45, 31))
	values := []int64{a, b, direct, returned, forwarded, repacked, replaced, selected, selectedValue, pairChoice, gate, ok, pool, native, cb, packed, loop, mutable, int64(len(events))}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, e := range events {
		trace.WriteString(strconv.FormatInt(e, 10))
		trace.WriteByte(',')
	}
	return strings.Join(parts, "|") + "|" + trace.String() + "|extraction\x00" + strconv.FormatInt(n, 10)
}
