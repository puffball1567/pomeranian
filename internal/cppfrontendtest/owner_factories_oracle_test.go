package cppfrontendtest

import (
	"strconv"
	"strings"
)

// Occupancy and resource transfers are explicit, independent of Go GC timing.
func handwrittenOwnerFactories(seed int64, capacity uint32) string {
	n := seed % 1000
	present := capacity > 0
	even := n%2 == 0
	var events []int64
	value := func(v int64) int64 {
		if present {
			return v
		}
		return 0
	}
	step := func(tag, v int64) int64 { events = append(events, tag); return value(v) }
	a := n + step(1, n+11)
	b := n + step(2, n+12)
	c := n + step(3, n+23)
	d := n + step(4, n+24)
	e := n + step(5, 3*n+72)
	f := n + step(6, 3*n+73)
	g := n + step(7, n+19)
	h := n + step(8, n+8)
	generic := step(9, n+9)
	borrowedValue := step(10, n+31)
	if capacity < 2 {
		borrowedValue = 0
	}
	borrowed := n + borrowedValue
	passed := n + step(11, n+30)
	afterPass := n + step(12, n+32)
	replacedValue := step(13, n+41)
	if capacity < 2 {
		replacedValue = 0
	}
	replaced := n + replacedValue
	afterReplace := n + step(14, n+42)
	during := n + step(15, n+50)
	if present {
		during += 1000
	}
	var selected, next int64
	if even {
		selected = n + step(16, n+60)
	} else {
		selectedValue := step(17, n+61)
		if capacity < 2 {
			selectedValue = 0
		}
		selected = n + selectedValue
	}
	nextValue := step(18, n+62)
	if !even && capacity < 2 {
		nextValue = 0
	}
	next = n + nextValue
	callback := n + step(19, n+19)
	touched := n + step(20, n+73)
	current := n + 73
	observed := n + step(21, n+84)
	step(23, n+80)
	has := n - 19
	if present {
		has = n + 17
	}
	native := n + 100 + step(24, n+85)
	dropped := n + step(22, n+90)
	ok, last := int64(0), int64(0)
	if present {
		ok = 1
		last = 42
	}
	values := []int64{a, b, c, d, e, f, g, h, ok, generic, borrowed, passed, afterPass, replaced, afterReplace, during, selected, next, callback, touched, current, observed, has, native, dropped, ok, last, int64(len(events))}
	texts := make([]string, len(values))
	for i, v := range values {
		texts[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(texts, "|") + "|hint\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|factories\x00"
}

func handwrittenOwnerFactoryTyped(name string, seed int64, capacity uint32) []int64 {
	n := seed % 1000
	var left, right int64
	if name == "boolean" {
		if seed >= 0 {
			left = 1
		}
		if seed < 0 {
			right = 1
		}
	} else {
		left = ownerSelectionInteger(name, seed)
		right = ownerSelectionInteger(name, ^seed)
	}
	if capacity == 0 {
		return []int64{n, n - 19, n, n, n, n, right, 6}
	}
	return []int64{n + left, n + 17, n + right, n + right, n + right, n + right, right, 6}
}
