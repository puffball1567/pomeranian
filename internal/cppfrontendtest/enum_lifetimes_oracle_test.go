package cppfrontendtest

// The Go models use explicit logical retain/release and a bounded slot table.
// They do not depend on Go GC scheduling or generated C++ runtime helpers.
type enumSharedCell[T enumFlagInteger] struct {
	value T
	refs  int
}

func enumSharedGo[T enumFlagInteger](x, y uint64) []uint64 {
	a, b := T(x), T(y)
	makeCell := func(v T) *enumSharedCell[T] { return &enumSharedCell[T]{v, 1} }
	release := func(p *enumSharedCell[T]) {
		if p != nil {
			p.refs--
		}
	}
	read := func(p *enumSharedCell[T]) (uint64, uint64) {
		if p == nil || p.refs == 0 {
			return 0, 0
		}
		return 1, uint64(p.value)
	}
	owner := makeCell(a)
	alias := owner
	alias.refs++
	watch, copied := owner, owner
	i, iv := read(owner)
	mi, mv := read(nil)
	ni, nv := read(nil)
	release(owner)
	owner = nil
	r, rv := read(watch)
	owner = makeCell(b)
	different := owner != alias
	snapshot := alias.value
	next := owner
	release(owner)
	owner = nil
	e, ev := read(next)
	release(alias)
	alias = nil
	d, dv := read(watch)
	rebound := makeCell(a)
	old := rebound
	// A rebinding parameter receives its own retained copy.
	parameter := rebound
	parameter.refs++
	release(parameter)
	parameter = makeCell(b)
	_, changed := read(parameter)
	release(parameter)
	h, hv := read(rebound)
	o, ov := read(old)
	flag := func(v bool) uint64 {
		if v {
			return 1
		}
		return 0
	}
	out := []uint64{i, iv, 1, mi, mv, ni, nv, r, rv, flag(different), uint64(snapshot), e, ev, d, dv, flag(watch == copied), flag(watch == next), 1, 1, changed, hv, h, o, ov}
	release(rebound)
	return out
}

func enumBoundedGo[T enumFlagInteger](x, y uint64, capacity uint32) []uint64 {
	slots := make([]*T, capacity)
	create := func(v T) int {
		for i, p := range slots {
			if p == nil {
				copy := v
				slots[i] = &copy
				return i
			}
		}
		return -1
	}
	read := func(p int) (uint64, uint64) {
		if p < 0 {
			return 0, 0
		}
		return 1, uint64(*slots[p])
	}
	write := func(p int, v T) uint64 {
		if p < 0 {
			return 0
		}
		*slots[p] = v
		return 1
	}
	release := func(p int) {
		if p >= 0 {
			slots[p] = nil
		}
	}
	a, b := T(x), T(y)
	p, q := create(a), create(b)
	i, iv := read(p)
	s, sv := read(q)
	third := create(a | b)
	e, ev := read(third)
	w := write(p, a^b)
	post, pv := read(p)
	_, taken := read(p)
	release(p)
	p = -1
	replacement := create(b)
	r, rv := read(replacement)
	// The new right hand side is evaluated before assignment releases old q.
	newQ := create(a)
	release(q)
	q = newQ
	assigned, av := read(q)
	kept, kv := read(third)
	last := write(replacement, ^b)
	final, fv := read(replacement)
	out := []uint64{i, iv, s, sv, e, ev, w, post, pv, taken, r, rv, assigned, av, kept, kv, iv, last, final, fv, assigned, r}
	release(q)
	release(third)
	release(replacement)
	for _, p := range slots {
		if p != nil {
			panic("oracle leaked a slot")
		}
	}
	return out
}

var enumSharedOracles = []func(uint64, uint64) []uint64{
	enumSharedGo[int8], enumSharedGo[int16], enumSharedGo[int32], enumSharedGo[int64], enumSharedGo[uint8], enumSharedGo[uint16], enumSharedGo[uint32], enumSharedGo[uint64],
}
var enumBoundedOracles = []func(uint64, uint64, uint32) []uint64{
	enumBoundedGo[int8], enumBoundedGo[int16], enumBoundedGo[int32], enumBoundedGo[int64], enumBoundedGo[uint8], enumBoundedGo[uint16], enumBoundedGo[uint32], enumBoundedGo[uint64],
}
