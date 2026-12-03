package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenNativeArguments(seed int64, capacity uint32) string {
	m := goNativeFactoryModel{capacity: capacity}
	n := seed % 1000
	flag := n%2 == 0
	makeOwner := func(tag, value int64) *goFactoryCounter { m.events = append(m.events, tag); return m.create(value) }
	phase := func(tag, value int64) int64 {
		m.events = append(m.events, tag)
		return value + (m.created-m.released)*1000
	}
	use := func(p *goFactoryCounter, tag, delta int64, mut bool) int64 {
		m.events = append(m.events, tag)
		value := m.read(p) + delta
		if mut {
			p.value = value
		}
		value += (m.created - m.released) * 10000
		m.release(p)
		return value
	}
	x := makeOwner(1, n)
	a := use(x, 2, phase(3, 1), false)
	x = makeOwner(4, n+2)
	b := use(x, 5, phase(6, 3), true)
	x = makeOwner(7, n+4)
	c := use(x, 8, phase(9, 5), false)
	x, y := makeOwner(10, n+6), makeOwner(11, n+7)
	delta := phase(13, 7)
	m.events = append(m.events, 12)
	pair := m.read(x) + m.read(y) + delta + (m.created-m.released)*10000
	m.release(x)
	m.release(y)
	x = makeOwner(14, n+8)
	nested := use(x, 15, phase(16, 9), false)
	left, right := makeOwner(17, n+10), makeOwner(18, n+11)
	pick := func() *goFactoryCounter {
		if flag {
			return left
		}
		return right
	}
	readSelected := use(pick(), 19, phase(20, 11), false)
	if left.alive {
		m.release(left)
	}
	if right.alive {
		m.release(right)
	}
	left, right = makeOwner(21, n+12), makeOwner(22, n+13)
	mutSelected := use(pick(), 23, phase(24, 13), true)
	if left.alive {
		m.release(left)
	}
	if right.alive {
		m.release(right)
	}
	left, right = makeOwner(25, n+14), makeOwner(26, n+15)
	takeSelected := use(pick(), 27, phase(28, 15), false)
	if left.alive {
		m.release(left)
	}
	if right.alive {
		m.release(right)
	}
	afterBlock := m.created - m.released
	x = makeOwner(29, n+16)
	x.value += phase(30, 17)
	m.release(x)
	var raw int64
	if flag {
		x = makeOwner(31, n+18)
	} else {
		x = makeOwner(32, n+19)
	}
	raw = m.read(x)
	m.release(x)
	x = makeOwner(33, n)
	guard := m.read(x) >= 0
	m.release(x)
	var guarded int64
	if guard {
		x = makeOwner(34, n+20)
		guarded = use(x, 35, phase(36, 19), false)
	} else {
		x = makeOwner(37, n+21)
		guarded = use(x, 38, phase(39, 21), false)
	}
	x = makeOwner(40, -n)
	callback := use(x, 41, phase(42, 23), false)
	x = makeOwner(43, n+22)
	generic := phase(45, 25)
	m.events = append(m.events, 44)
	m.read(x)
	m.release(x)
	x = makeOwner(46, n+24)
	slot := m.pool(x, 47, 0, false, false)
	m.release(x)
	x = makeOwner(48, n+26)
	y = makeOwner(49, n+27)
	value := m.pool(y, 50, 0, false, false)
	m.release(y)
	during := m.read(x) + value + (m.created-m.released)*10000
	if capacity > 0 {
		during += 1000
	}
	m.release(x)
	for i := int64(0); i < 3; i++ {
		x = makeOwner(54, n+i)
		x.value += phase(55, 1)
		m.release(x)
	}
	x = makeOwner(56, n+30)
	m.events = append(m.events, 57)
	boxed := m.read(x)
	m.release(x)
	ok := int64(0)
	if capacity > 0 {
		ok = 1
	}
	values := []int64{a, b, c, pair, nested, readSelected, mutSelected, takeSelected, afterBlock, raw, guarded, callback, generic, ok, slot, during, boxed, m.created, m.released, m.created - m.released, int64(len(m.events))}
	fields := make([]string, len(values))
	for i, v := range values {
		fields[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range m.events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(fields, "|") + "|temp\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|arguments\x00"
}
