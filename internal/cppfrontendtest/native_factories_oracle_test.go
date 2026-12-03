package cppfrontendtest

import (
	"strconv"
	"strings"
)

type goFactoryCounter struct {
	value int64
	alive bool
}
type goNativeFactoryModel struct {
	capacity          uint32
	created, released int64
	events            []int64
}

func (m *goNativeFactoryModel) create(value int64) *goFactoryCounter {
	m.created++
	return &goFactoryCounter{value, true}
}
func (m *goNativeFactoryModel) read(c *goFactoryCounter) int64 {
	if !c.alive {
		panic("oracle read after transfer")
	}
	return c.value
}
func (m *goNativeFactoryModel) release(c *goFactoryCounter) { m.read(c); c.alive = false; m.released++ }
func (m *goNativeFactoryModel) snapshot(value int64) int64 {
	if m.capacity == 0 {
		return 0
	}
	return value
}
func (m *goNativeFactoryModel) pool(c *goFactoryCounter, tag, delta int64, mutate, consume bool) int64 {
	m.events = append(m.events, tag)
	value := m.read(c) + delta
	if mutate {
		c.value = value
	}
	if consume {
		m.release(c)
	}
	return m.snapshot(value)
}
func (m *goNativeFactoryModel) heap(c *goFactoryCounter, tag, delta int64, consume bool) int64 {
	m.events = append(m.events, tag)
	value := m.read(c) + delta
	if consume {
		m.release(c)
	}
	return value
}
func handwrittenNativeFactories(seed int64, capacity uint32) string {
	m := goNativeFactoryModel{capacity: capacity}
	n := seed % 1000
	even := n%2 == 0
	parent, input := m.create(n), m.create(n+10)
	observe := func(value int64) int64 { return m.read(parent) + value }
	a := observe(m.pool(input, 1, 1, false, false))
	b := observe(m.pool(input, 2, 2, true, false))
	c := observe(m.pool(parent, 3, 3, false, false))
	disposable := m.create(n + 20)
	d := observe(m.pool(disposable, 4, 4, false, true))
	releasedAfterDrop := m.released
	e := observe(m.pool(input, 5, 5, false, false))
	var selected int64
	if even {
		selected = observe(m.pool(input, 6, 6, false, false))
	} else {
		selected = observe(m.pool(input, 7, 7, true, false))
	}
	current := m.read(input)
	m.pool(input, 8, 0, false, false)
	has := n - 19
	if capacity > 0 {
		has = n + 17
	}
	guarded := int64(0)
	if even {
		m.pool(input, 9, 0, false, false)
		if capacity > 0 {
			guarded = 1
		}
	}
	var chosenBox int64
	if even {
		chosenBox = m.heap(input, 10, 10, false)
	} else {
		chosenBox = m.heap(input, 11, 11, false)
	}
	other := m.create(n + 30)
	var recordValue, recordTag int64
	if even {
		recordValue = m.heap(input, 12, 12, false)
		recordTag = 12
	} else {
		recordValue = m.heap(other, 13, 13, true)
		recordTag = 13
	}
	transfer := m.create(n + 40)
	var consumedBox int64
	if even {
		consumedBox = m.heap(transfer, 14, 14, true)
	} else {
		consumedBox = m.heap(transfer, 15, 15, true)
	}
	local := m.create(n)
	callback := m.read(local) + m.pool(local, 16, 16, false, false)
	m.release(local)
	genericMutated := observe(m.pool(input, 17, 3, true, false))
	afterMutation := m.read(input)
	during := observe(m.pool(input, 18, 18, false, false))
	if capacity > 0 {
		during += 1000
	}
	dropped := observe(m.pool(input, 19, 19, false, false))
	m.release(parent)
	ok, last := int64(0), int64(0)
	if capacity > 0 {
		ok, last = 1, 42
	}
	values := []int64{a, b, c, d, releasedAfterDrop, e, selected, current, has, guarded, chosenBox, recordValue, recordValue + 1, recordTag, consumedBox, callback, genericMutated, afterMutation, during, dropped, ok, last, m.created, m.released, m.created - m.released, int64(len(m.events))}
	texts := make([]string, len(values))
	for i, v := range values {
		texts[i] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range m.events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(texts, "|") + "|native\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|factories\x00"
}
func handwrittenNativeFactoryTyped(name string, seed int64, capacity uint32) []int64 {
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
		return []int64{n, 0, n, n, 0, 0, 1, 4}
	}
	first, second := left, right
	if n%2 != 0 {
		first, second = right, left
	}
	return []int64{n + first, 1, n + second, n + second, right, 1, 1, 4}
}

func handwrittenNativeLazy(seed int64) []int64 {
	m := goNativeFactoryModel{}
	n := seed % 1000
	even := n%2 == 0
	c := m.create(n)
	mutate := func(c *goFactoryCounter, tag, delta int64) int64 {
		m.events = append(m.events, tag)
		c.value = m.read(c) + delta
		return c.value
	}
	take := func(c *goFactoryCounter, tag, delta int64) int64 { return m.heap(c, tag, delta, true) }
	var a int64
	if even {
		a = mutate(c, 30, 1)
	} else {
		a = m.heap(c, 31, 2, false)
	}
	after := m.read(c)
	guarded := even && mutate(c, 32, 3) > 0
	optional := even || mutate(c, 33, 4) > 0
	seen := m.read(c)
	consumed := m.create(n + 10)
	var selected int64
	if even {
		selected = take(consumed, 34, 5)
	} else {
		selected = m.heap(consumed, 35, 6, false)
	}
	logical := m.create(n + 20)
	consumedGuard := even && take(logical, 36, 1) > 0
	bit := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	return []int64{a, after, bit(guarded), bit(optional), seen, selected, bit(consumedGuard), m.released, int64(len(m.events)), m.created - m.released}
}
