package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
)

func enumOrderingReference[T enumInteger](x, y uint64) []uint64 {
	a, b, zero := T(x), T(y), T(0)
	original := [5]T{a, b, zero, a, b}
	dynamic := append([]T(nil), original[:]...)
	fixed := original
	sort.Slice(fixed[:], func(i, j int) bool { return fixed[i] < fixed[j] })
	grown := append([]T(nil), dynamic...)
	sort.Slice(grown, func(i, j int) bool { return grown[i] < grown[j] })
	type row struct {
		key    T
		id     uint64
		values []T
	}
	var rows [5]row
	for i, v := range original {
		rows[i] = row{v, uint64(i), []T{v}}
	}
	clone := func(v row) row { v.values = append([]T(nil), v.values...); return v }
	var fixedKeys [5]row
	var dynamicKeys []row
	for i, v := range rows {
		fixedKeys[i] = clone(v)
		dynamicKeys = append(dynamicKeys, clone(v))
	}
	sort.SliceStable(fixedKeys[:], func(i, j int) bool { return fixedKeys[i].key < fixedKeys[j].key })
	sort.SliceStable(dynamicKeys, func(i, j int) bool { return dynamicKeys[i].key < dynamicKeys[j].key })
	local := clone(dynamicKeys[0])
	local.values = append(local.values, b)
	local.key, local.id = zero, 99
	descending := append([]T(nil), dynamic...)
	sort.SliceStable(descending, func(i, j int) bool { return descending[i] > descending[j] })
	var out []uint64
	add := func(values []T) {
		for _, v := range values {
			out = append(out, uint64(v))
		}
	}
	add(fixed[:])
	add(grown)
	for _, r := range fixedKeys {
		out = append(out, r.id)
	}
	for _, r := range dynamicKeys {
		out = append(out, r.id)
	}
	add(descending)
	add(original[:])
	add(dynamic)
	for _, v := range []bool{a == b, a != b, a < b, a <= b, a > b, a >= b} {
		out = append(out, enumFlag(v))
	}
	lower := func(a, b T) T {
		if a <= b {
			return a
		}
		return b
	}
	minimum := a
	for _, v := range []T{b, zero} {
		if v < minimum {
			minimum = v
		}
	}
	lo, hi := b, zero
	if lo > hi {
		lo, hi = hi, lo
	}
	clamped := a
	if a < lo {
		clamped = lo
	} else if a > hi {
		clamped = hi
	}
	out = append(out, uint64(a), uint64(lower(a, b)), uint64(minimum), uint64(clamped), enumFlag(a >= lo && a <= hi), uint64(clamped), 0, 0, uint64(a), uint64(len(rows[0].values)), uint64(len(dynamicKeys[0].values)), uint64(len(local.values)), rows[0].id, local.id)
	if len(out) != 55 {
		panic("enum ordering oracle observation count changed")
	}
	return out
}

func enumOrderingEffectReference() []uint64 {
	var trace, calls uint64
	step := func(v uint8) enumU8 { trace = trace*10 + uint64(v); calls++; return enumU8(v) }
	reset := func() { trace, calls = 0, 0 }
	defaults := func() []uint64 {
		values := []enumU8{step(3), step(1), step(2)}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		return []uint64{trace, calls, uint64(values[0]), uint64(values[2])}
	}
	var out []uint64
	for i := 0; i < 2; i++ {
		reset()
		out = append(out, defaults()...)
	}
	for i := 0; i < 2; i++ {
		reset()
		type entry struct {
			id  uint64
			key enumU8
		}
		var values []entry
		for i := uint64(0); i < 3; i++ {
			values = append(values, entry{i, step(uint8(i+1) % 2)})
		}
		sort.SliceStable(values, func(i, j int) bool { return values[i].key < values[j].key })
		out = append(out, trace, calls, values[0].id, values[1].id, values[2].id, 0, calls, trace)
	}
	return out
}

func enumOrderingVectors() (string, string) {
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		x, y := v.x, v.y
		fmt.Fprintln(&input, x, y)
		var observations []uint64
		for _, row := range [][]uint64{enumOrderingReference[enumI8](x, y), enumOrderingReference[enumI16](x, y), enumOrderingReference[enumI32](x, y), enumOrderingReference[enumI64](x, y), enumOrderingReference[enumU8](x, y), enumOrderingReference[enumU16](x, y), enumOrderingReference[enumU32](x, y), enumOrderingReference[enumU64](x, y), enumOrderingEffectReference()} {
			observations = append(observations, row...)
		}
		if len(observations) != 464 {
			panic("enum ordering corpus observation count changed")
		}
		for _, n := range observations {
			fmt.Fprint(&want, n, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
