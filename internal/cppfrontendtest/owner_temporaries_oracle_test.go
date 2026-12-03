package cppfrontendtest

import (
	"strconv"
	"strings"
)

// The model allocates explicit pool slots and checks every release independently
// of the generated runtime. Ordinary boxes/records are scalar Go values here.
type temporaryPoolToken struct {
	slot  int
	value int64
}
type temporaryPoolModel struct {
	slots  []bool
	events []int64
}

func (m *temporaryPoolModel) step(tag, n int64) int64 { m.events = append(m.events, tag); return n }
func (m *temporaryPoolModel) make(n int64) *temporaryPoolToken {
	for i, b := range m.slots {
		if !b {
			m.slots[i] = true
			return &temporaryPoolToken{i, n}
		}
	}
	return nil
}
func (m *temporaryPoolModel) drop(p *temporaryPoolToken) {
	if p != nil {
		if !m.slots[p.slot] {
			panic("duplicate model release")
		}
		m.slots[p.slot] = false
	}
}
func (m *temporaryPoolModel) read(p *temporaryPoolToken) int64 {
	if p == nil {
		return 0
	}
	if !m.slots[p.slot] {
		panic("model use after release")
	}
	return p.value
}
func (m *temporaryPoolModel) probe(tag, n int64) int64 {
	m.step(tag, 0)
	p := m.make(n)
	v := m.read(p)
	if p != nil {
		v += 100
	}
	m.drop(p)
	return v
}
func handwrittenOwnerTemporaries(seed int64, capacity uint32) string {
	m := temporaryPoolModel{slots: make([]bool, capacity)}
	n := seed % 1000
	flag := n%2 == 0
	makeBox := func(tag, n int64) int64 { return m.step(tag, n) }
	fresh := func(tag, n int64) [2]int64 { m.step(tag, 0); return [2]int64{n, n + 1} }
	borrow := func(v, tag, delta int64) int64 { m.step(tag, 0); return v + delta }
	record := func(r [2]int64, tag, delta int64, mut bool) int64 {
		m.step(tag, 0)
		v := r[0] + r[1] + delta
		if mut {
			v += 2
		}
		return v
	}
	pool := func(tag, n int64) *temporaryPoolToken { m.step(tag, 0); return m.make(n) }
	usePool := func(p *temporaryPoolToken, tag, delta int64, mut bool) int64 {
		m.step(tag, 0)
		v := m.read(p)
		if mut {
			if p != nil {
				p.value = v + delta
				v = p.value + 100
			}
		} else {
			v += delta
			if p != nil {
				v += 100
			}
			q := m.make(0)
			if q != nil {
				v += 1000
			}
			m.drop(q)
		}
		m.drop(p)
		return v
	}
	a := borrow(n, 1, m.step(2, 3))
	v := makeBox(3, n+1)
	b := borrow(v, 4, m.step(5, 5))
	v = makeBox(6, n+2)
	c := borrow(v, 7, m.step(8, 7))
	d := record([2]int64{n + 3, 4}, 9, m.step(10, 11), false)
	r := fresh(11, n+4)
	e := record(r, 12, m.step(13, 13), true)
	r = fresh(14, n+5)
	f := record(r, 15, m.step(16, 17), false)
	v = n + 7
	if flag {
		v = n + 6
	}
	sb := borrow(v, 17, m.step(18, 19))
	left, right := fresh(19, n+8), fresh(20, n+9)
	r = right
	if flag {
		r = left
	}
	sr := record(r, 21, m.step(22, 23), true)
	lp, rp := pool(23, n+10), pool(24, n+11)
	pick, other := rp, lp
	if flag {
		pick, other = lp, rp
	}
	sp := usePool(pick, 25, m.step(26, 29), true)
	m.drop(other)
	p := pool(27, n+12)
	g := usePool(p, 28, m.probe(29, 31), false)
	p = m.make(n + 13)
	h := usePool(p, 30, m.probe(31, 37), true)
	p = pool(32, n+14)
	i := usePool(p, 33, m.probe(34, 41), false)
	lp, rp = pool(35, n+15), pool(36, n+16)
	p = pool(37, n+17)
	snap := m.read(p)
	m.drop(p)
	delta := snap + m.probe(38, 43)
	pair := m.read(lp) + m.read(rp) + delta
	m.drop(lp)
	m.drop(rp)
	v = makeBox(40, n+19)
	r = fresh(41, n+20)
	snapshot := borrow(n+18, 39, v+r[0]+m.step(42, 47))
	lp = m.make(n + 21)
	p = pool(44, n+22)
	snap = m.read(p)
	m.drop(p)
	after := usePool(lp, 43, snap+m.probe(45, 53), false)
	v = makeBox(46, n+24)
	p = pool(47, n+25)
	r = fresh(48, n+26)
	mixed := n + 23 + v + m.read(p) + r[0] + r[1] + n + 27 + m.step(49, 59) + 10000
	m.drop(p)
	r = fresh(50, n+28)
	p = m.make(r[0] + r[1])
	fromRecord := usePool(p, 51, m.probe(52, 61), false)
	cb := borrow(-n, 53, m.step(54, 67))
	hint := m.step(55, 71)
	m.step(56, 0)
	loop := int64(0)
	for j := int64(0); j < 3; j++ {
		loop += borrow(n+j, 57, m.step(58, 1))
	}
	for _, used := range m.slots {
		if used {
			panic("model leaked pool slot")
		}
	}
	values := []int64{a, b, c, d, e, f, sb, sr, sp, g, h, i, pair, snapshot, after, mixed, fromRecord, cb, hint, loop, int64(len(m.events))}
	parts := make([]string, len(values))
	for j, v := range values {
		parts[j] = strconv.FormatInt(v, 10)
	}
	var trace strings.Builder
	for _, tag := range m.events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(parts, "|") + "|hint\x00" + strconv.FormatInt(n, 10) + "|" + trace.String() + "|temporaries\x00"
}
