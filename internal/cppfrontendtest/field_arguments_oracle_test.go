package cppfrontendtest

import (
	"strconv"
	"strings"
)

// Ordinary Go values model the packet payloads; the event log is independent of
// KIR checking, C++ emission and allocator timing.
func handwrittenFieldArguments(seed int64) string {
	n := seed % 1000
	var events []int64
	step := func(tag, value int64) int64 { events = append(events, tag); return value }
	left, right, otherLeft, otherRight := n, n+1, n+10, n+11
	a := left + step(1, 3)
	left += step(2, 5)
	b := left
	left += step(3, otherRight+7)
	c := left
	d := left + right + step(5, 11)
	left += step(6, 2)
	e := left + otherRight
	for i := 0; i < 3; i++ {
		left += step(4, 1)
	}
	f := left
	g := left + step(7, otherLeft)
	h := n + 20 + otherRight + step(8, 3)
	copied := right + step(9, 5)
	callbackLeft := n + step(10, 7)
	callback := n + 1 + step(11, 9) + callbackLeft
	var accumulated int64
	for i := 0; i < 3; i++ {
		left += step(12, 1)
		accumulated += left
	}
	var switched int64
	if n%3 == 0 {
		switched = right + step(13, 2)
	} else {
		otherLeft += step(14, 4)
		switched = otherLeft
	}
	aliasRead := right + right + step(15, 1)
	readonly := n + 30 + step(16, 6)
	var lazy, flag int64
	if n%2 == 0 {
		otherLeft += step(17, 2)
		lazy = otherLeft
		if right+step(19, 0) > 0 {
			flag = 1
		}
	} else {
		lazy = otherRight + step(18, 3)
		if otherRight+step(20, 0) > 0 {
			flag = 1
		}
	}
	consumed := left + right + n + 2 + otherRight + step(21, 7)
	values := []int64{a, b, c, d, e, f, g, h, copied, callback, accumulated, switched, aliasRead, readonly, lazy, flag, consumed, int64(len(events))}
	text := make([]string, len(values))
	for i, value := range values {
		text[i] = strconv.FormatInt(value, 10)
	}
	var trace strings.Builder
	for _, tag := range events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(text, "|") + "|" + trace.String() + "|fields\x00"
}
