package cppfrontendtest

import "math"

type floatingOwnerInput struct {
	a64, b64 uint64
	a32, b32 uint32
	flag     bool
}

func floatingOwnerInputs() []floatingOwnerInput {
	v := floatingClassificationInputs()
	var cases []floatingOwnerInput
	for i := 0; i < 16; i++ {
		for j := 0; j < 16; j++ {
			cases = append(cases, floatingOwnerInput{v[i].wide, v[j].wide, v[i].narrow, v[j].narrow, (i+j)%2 == 0})
		}
	}
	for _, x := range v[16:] {
		cases = append(cases, floatingOwnerInput{x.wide, ^x.wide, x.narrow, ^x.narrow, x.wide&1 == 0})
	}
	for i := uint64(1); i <= 64; i++ {
		cases = append(cases, floatingOwnerInput{0x7ff0000000000000 | i, 0xfff8000000000000 | i<<8, 0x7f800000 | uint32(i), 0xffc00000 | uint32(i)<<4, i%2 == 0})
	}
	return cases
}

// Explicit slots and strong-owner counts model lifetime independently of Go GC.
func floatingOwnerModel[T any](a, b T, other T, bits func(T) uint64, capacity uint32, flag bool) []uint64 {
	type token struct {
		slot  int
		value T
	}
	slots := make([]bool, capacity)
	alloc := func(value T) *token {
		for i, v := range slots {
			if !v {
				slots[i] = true
				return &token{i, value}
			}
		}
		return nil
	}
	drop := func(p *token) {
		if p != nil {
			if !slots[p.slot] {
				panic("duplicate pool release")
			}
			slots[p.slot] = false
		}
	}
	read := func(p *token) (uint64, uint64) {
		if p == nil {
			return 0, 0
		}
		if !slots[p.slot] {
			panic("pool use after release")
		}
		return 1, bits(p.value)
	}
	ab, bb := bits(a), bits(b)
	selected := bb
	if flag {
		selected = ab
	}
	out := []uint64{ab, ab, bb, bb, ab, bits(other), bb, ab, bb, selected}
	p := alloc(a)
	ok, first := read(p)
	q := alloc(b)
	ok2, second := read(q)
	drop(q)
	changed := uint64(0)
	if p != nil {
		p.value = b
		changed = 1
	}
	_, written := read(p)
	_, passed := read(p)
	drop(p)
	q = alloc(b)
	reuseOK, reuse := read(q)
	drop(q)
	q = alloc(a)
	factoryOK, factory := read(q)
	drop(q)
	out = append(out, ok, first, ok2, second, changed, written, passed, reuseOK, reuse, factoryOK, factory)
	type allocation struct {
		value  T
		strong int
	}
	create := func(v T) *allocation { return &allocation{v, 1} }
	copyOwner := func(p *allocation) *allocation { p.strong++; return p }
	release := func(p *allocation) {
		p.strong--
		if p.strong < 0 {
			panic("duplicate strong release")
		}
	}
	observe := func(p *allocation) (uint64, uint64) {
		if p == nil || p.strong == 0 {
			return 0, 0
		}
		return 1, bits(p.value)
	}
	strong := create(a)
	clone := copyOwner(strong)
	weak := strong
	_, copied := observe(clone)
	_, weakBits := observe(weak)
	release(strong)
	_, live := observe(weak)
	release(clone)
	expiredOK, expired := observe(weak)
	fresh := create(b)
	freshClone := copyOwner(fresh)
	distinct := create(b)
	dead := create(a)
	release(dead)
	deadOK, deadValue := observe(dead)
	identity := uint64(0)
	if fresh == freshClone {
		identity += 1
	}
	if fresh != distinct {
		identity += 2
	}
	if weak == clone {
		identity += 4
	}
	if weak != nil {
		identity += 8
	}
	identity += 16 + 32
	_, newBits := observe(fresh)
	release(freshClone)
	release(fresh)
	release(distinct)
	out = append(out, copied, weakBits, live, expiredOK, expired, 0, 0, 0, 0, identity, newBits, deadOK, deadValue, ab, ab)
	for _, occupied := range slots {
		if occupied {
			panic("model leaked a slot")
		}
	}
	return out
}
func handwrittenFloatingOwners(c floatingOwnerInput, capacity uint32) ([]uint64, []uint64, []uint64) {
	wide := floatingOwnerModel(math.Float64frombits(c.a64), math.Float64frombits(c.b64), math.Float64frombits(^c.a64), math.Float64bits, capacity, c.flag)
	narrow := floatingOwnerModel(math.Float32frombits(c.a32), math.Float32frombits(c.b32), math.Float32frombits(^c.a32), func(v float32) uint64 { return uint64(math.Float32bits(v)) }, capacity, c.flag)
	mixed := []uint64{0, 0, 0, 0}
	if capacity > 0 {
		mixed[0], mixed[1] = 1, c.a64
	}
	if capacity > 1 {
		mixed[2], mixed[3] = 1, uint64(c.a32)
	}
	return wide, narrow, mixed
}
