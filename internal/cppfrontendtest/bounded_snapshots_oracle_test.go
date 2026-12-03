package cppfrontendtest

import (
	"strconv"
	"strings"
)

// Each checked temporary is released before the next argument or callee runs.
// The Go model uses explicit capacity/occupancy rather than GC timing.
func handwrittenBoundedSnapshots(seed int64, capacity uint32) string {
	n := seed % 1000
	even := n%2 == 0
	present := capacity > 0
	var events []int64
	value := func(v int64) int64 {
		if present {
			return v
		}
		return 0
	}
	makeValue := func(tag, v int64) int64 { events = append(events, tag); return value(v) }
	p := n
	a := p + value(n+1)
	p += makeValue(1, 5)
	b := p
	first, second := makeValue(2, n+2), makeValue(3, n+3)
	if !present {
		first, second = -101, -103
	}
	c := p + first + second
	makeValue(4, n+4)
	flagDelta := int64(-19)
	if present {
		flagDelta = 17
	}
	d := p + flagDelta
	tag, chosen := int64(6), n+6
	if even {
		tag, chosen = 5, n+5
	}
	e := n + 10 + makeValue(tag, chosen)
	owner := n + 10 + value(n+7)
	f := owner
	g := owner + (n + 11) + (n + 12) + makeValue(7, n+8)
	h := n + 20 + makeValue(8, n+9)
	callback := n + makeValue(9, 3)
	tag, chosen = 11, n+11
	if even {
		tag, chosen = 10, n+10
	}
	lazy := p + makeValue(tag, chosen)
	var andValue, orValue int64
	if even {
		makeValue(12, 1)
		if p+flagDelta > 0 {
			andValue = 1
		}
		orValue = 1
	} else {
		makeValue(13, 2)
		if p+flagDelta > 0 {
			orValue = 1
		}
	}
	x, y := capacity > 0, capacity > 1
	selectedValue := int64(0)
	if even && x {
		selectedValue = n + 30
	}
	if !even && y {
		selectedValue = n + 40
	}
	remaining := uint32(0)
	if even && y || !even && x {
		remaining = 1
	}
	afterValue := makeValue(14, n+50)
	if capacity <= remaining {
		afterValue = 0
	}
	selected, after := p+selectedValue, p+afterValue
	during := p + makeValue(15, n+15)
	if present {
		during += 1000
	}
	native := n + 20 + makeValue(16, n+16)
	dropped := p + makeValue(17, n+17)
	values := []int64{a, b, c, d, e, f, g, h, callback, lazy, andValue, orValue, selected, after, during, native, dropped, int64(len(events))}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(text, "|") + "|" + trace.String() + "|snapshots\x00"
}

func handwrittenBoundedSnapshotTyped(name string, seed int64, capacity uint32) []int64 {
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
		return []int64{n, n - 19, n, 0, 0, n}
	}
	chosen := right
	if n%2 == 0 {
		chosen = left
	}
	extra := int64(0)
	if capacity > 1 {
		extra = right
	}
	return []int64{n + left, n + 17, n + chosen, left + extra, left + extra, n + right}
}
