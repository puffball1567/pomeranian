package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenNativeSelection(seed int64, capacity uint32) string {
	m := goNativeFactoryModel{capacity: capacity}
	n := seed % 1000
	flag := n%2 == 0
	makeOwner := func(tag, value int64) *goFactoryCounter { m.events = append(m.events, tag); return m.create(value) }
	choose := func(flag bool, a, b *goFactoryCounter) *goFactoryCounter {
		if flag {
			m.release(b)
			return a
		}
		m.release(a)
		return b
	}
	a, b := makeOwner(1, n), makeOwner(2, n+1)
	picked := a
	if !flag {
		picked = b
	}
	first := m.read(picked)
	stillTwo := m.created - m.released
	picked.value += 3
	modified := m.read(picked)
	// Rebinding destroys only the old unselected active resource.
	if a != picked {
		m.release(a)
	}
	a = makeOwner(3, n+2)
	if b != picked {
		m.release(b)
	}
	b = makeOwner(4, n+3)
	resetLive, resetFreed := m.created-m.released, m.released
	returned := choose(n < 0, a, b)
	second := m.read(returned)
	returnedLive, returnedFreed := m.created-m.released, m.released
	same := picked
	third := m.read(same)
	var nested *goFactoryCounter
	if n%3 == 0 {
		if flag {
			nested = makeOwner(5, n+4)
		} else {
			nested = makeOwner(6, n+5)
		}
	} else {
		nested = makeOwner(7, n+6)
	}
	var varOrNew *goFactoryCounter
	if flag {
		varOrNew = returned
	} else {
		varOrNew = makeOwner(8, n+7)
	}
	left, right := makeOwner(9, n+8), makeOwner(10, n+9)
	if flag {
		m.events = append(m.events, 26)
	} else {
		m.events = append(m.events, 27)
	}
	generic := choose(flag, left, right)
	genericLive, genericFreed := m.created-m.released, m.released
	replacement := makeOwner(11, n+10)
	beforeReplace := m.released
	var next *goFactoryCounter
	if flag {
		next = makeOwner(12, n+11)
	} else {
		next = makeOwner(13, m.read(same)+12)
	}
	m.release(replacement)
	replacement = next
	replaced := m.released - beforeReplace
	mutInput := makeOwner(14, n+13)
	var changed *goFactoryCounter
	if flag {
		m.events = append(m.events, 15)
		mutInput.value += 2
		changed = mutInput
	} else {
		changed = makeOwner(16, m.read(same)+4)
	}
	x, y := makeOwner(17, -n), makeOwner(18, -n+1)
	z := x
	if -n >= 0 {
		z = y
	}
	callback := m.read(z)
	m.release(x)
	m.release(y)
	guardObject := makeOwner(19, n+14)
	m.events = append(m.events, 20)
	var guarded *goFactoryCounter
	if m.read(guardObject) >= 0 {
		if flag {
			guarded = makeOwner(21, n+15)
		} else {
			guarded = makeOwner(22, m.read(same)+5)
		}
	} else {
		guarded = makeOwner(23, n+16)
	}
	checked := m.read(same) + m.pool(generic, 24, 0, false, false)
	during := m.read(same) + m.pool(generic, 25, 0, false, false)
	if capacity > 0 {
		during += 1000
	}
	values := []int64{first, modified, stillTwo, resetLive, resetFreed, second, returnedLive, returnedFreed, third, m.read(nested), m.read(varOrNew), m.read(generic), genericLive, genericFreed, replaced, m.read(replacement), m.read(changed), callback, m.read(guarded), checked, during, m.created, m.released, m.created - m.released, int64(len(m.events))}
	fields := make([]string, len(values))
	for i, v := range values {
		fields[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range m.events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(fields, "|") + "|select\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|native\x00"
}
