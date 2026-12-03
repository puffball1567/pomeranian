package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenTemporaryFields(seed int64, capacity uint32) string {
	n := seed % 1000
	events := []int64{}
	step := func(tag, v int64) int64 { events = append(events, tag); return v }
	fresh := func(tag, v int64) [2]int64 { step(tag, 0); return [2]int64{v, v + 1} }
	use := func(v, tag, delta int64) int64 { step(tag, 0); return v + delta }
	r := fresh(1, n)
	a := use(r[0], 2, step(3, 3))
	r = fresh(4, n+1)
	b := use(r[1], 5, step(6, 5))
	r = fresh(7, n+2)
	c := use(r[0], 8, step(9, 7))
	r, s := fresh(10, n+3), fresh(11, n+4)
	delta := step(13, 11)
	step(12, 0)
	d := r[0] + delta + s[1]
	r = fresh(14, n+5)
	e := use(r[0], 15, step(16, 13))
	r, s = fresh(17, n+6), fresh(18, n+7)
	chosen := s
	if n%2 == 0 {
		chosen = r
	}
	selected := use(chosen[1], 19, step(20, 17))
	fresh(22, n+8)
	hint := step(23, 19)
	step(24, 0)
	r = fresh(25, -n)
	cb := use(r[0], 26, step(27, 23))
	r = fresh(28, n+9)
	value := r[1] + step(30, 29)
	step(29, 0)
	ok, pooled := int64(0), int64(0)
	if capacity > 0 {
		ok, pooled = 1, value
	}
	r = fresh(31, n+10)
	native := r[0] + step(33, 31)
	step(32, 0)
	r = fresh(34, n+11)
	kept := r[1] + step(36, 37)
	step(35, 0)
	r = fresh(37, n+12)
	s = fresh(39, n+13)
	nested := use(r[0], 38, use(s[1], 40, step(41, 41)))
	r = fresh(42, n+14)
	s = fresh(44, n+15)
	value = s[0] + step(46, 43)
	step(45, 0)
	pool, probe := int64(0), int64(0)
	if capacity > 0 {
		pool, probe = value, 147
	}
	step(47, 0)
	during := use(r[0], 43, pool+probe)
	loop := int64(0)
	for j := int64(0); j < 3; j++ {
		r = fresh(48, n+j)
		loop += use(r[0], 50, step(49, 1))
	}
	values := []int64{a, b, c, d, e, selected, hint, cb, ok, pooled, native, kept, nested, during, loop, int64(len(events))}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(parts, "|") + "|hint\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|field temporaries\x00"
}
