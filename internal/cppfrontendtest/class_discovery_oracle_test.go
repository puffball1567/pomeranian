package cppfrontendtest

import (
	"fmt"
	"strings"
)

type classModelResource struct {
	value  uint64
	active bool
}
type classModelMemory struct{ live, created, released uint64 }

func (m *classModelMemory) create(value uint64) *classModelResource {
	m.live++
	m.created++
	return &classModelResource{value, true}
}
func (m *classModelMemory) release(p *classModelResource) {
	if p != nil && p.active {
		p.active = false
		m.live--
		m.released++
	}
}

// Track logical resource lifetime independently of Go's nondeterministic GC.
// Native allocation/deallocation safety is checked separately by memory tools.
func handwrittenClassDiscovery(x, y uint64) []uint64 {
	m := classModelMemory{}
	a := m.create(x)
	first := a.value
	a.value += y
	updated := a.value
	mutable := a.value ^ 85
	b := a
	a = nil
	b.value++
	a = m.create(x ^ y)
	retained := b.value
	m.release(b)
	flag := uint64(3)
	if x&1 != 0 {
		flag = 7
	}
	b = m.create(flag)
	if y&1 != 0 {
		b.value += 5
	} else {
		b.value += 2
	}
	flagValue := b.value
	scratch := m.create(x + 1)
	m.release(scratch)
	discarded := m.create(y)
	m.release(discarded)
	row := []uint64{first, updated, mutable, retained, a.value, flagValue, 41, m.live, m.created, m.released, 1, 1}
	m.release(b)
	m.release(a)
	balanced := uint64(0)
	if m.created == m.released {
		balanced = 1
	}
	return append(row, m.live, m.created, m.released, balanced)
}

func classDiscoveryVectors() (string, string) {
	var input, want strings.Builder
	for _, c := range taskDataInputs() {
		fmt.Fprintln(&input, c.x, c.y)
		for _, v := range handwrittenClassDiscovery(c.x, c.y) {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
