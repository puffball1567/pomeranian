package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
)

func enumMapKeyReference[T enumInteger](x, y uint64) []uint64 {
	a, b := T(x), T(y)
	absent := a + T(1)
	if absent == b {
		absent += T(1)
	}
	clone := func(m map[T]uint64) map[T]uint64 {
		out := make(map[T]uint64, len(m))
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	table := map[T]uint64{a: x}
	first := clone(table)
	table[b] = y
	saved := clone(table)
	gotA, gotAOK := table[a]
	gotB, gotBOK := table[b]
	missing, missingOK := table[absent]
	replaced := clone(table)
	replaced[a] = 77
	deleted := clone(replaced)
	delete(deleted, b)
	_, deletedB := deleted[b]
	var keys []T
	var sum uint64
	for k, v := range table {
		keys = append(keys, k)
		sum += v
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	round, constructed := clone(table), clone(table)
	bulk := make(map[T]uint64)
	for i, k := range []T{a, b, a} {
		bulk[k] = []uint64{11, 22, 33}[i]
	}
	merged := clone(table)
	for k, v := range bulk {
		merged[k] = v
	}
	iteration := clone(table)
	snapshot := clone(iteration)
	var visited, total uint64
	for k, v := range snapshot {
		visited++
		if visited > 2 {
			break
		}
		total += v
		delete(iteration, k)
	}
	enums := map[T]T{a: b}
	missingEnum, missingEnumOK := enums[absent]
	text := "\x00owned-012345678901234567890"
	words := map[T]string{a: text}
	changed := map[T]string{a: text + "tail"}
	noWord, noWordOK := words[absent]
	type packet struct {
		key    T
		values []string
		run    func(T) T
	}
	identity := func(v T) T { return v }
	original := packet{b, []string{text}, identity}
	local := original
	local.values = append([]string(nil), local.values...)
	local.values[0] = "changed"
	local.key = absent
	local.run = nil
	packets := map[T]packet{a: original}
	noPacket := packets[absent]
	callbacks := map[T]func(T) T{a: identity}
	called := callbacks[a](b)
	inner := map[T]bool{b: true}
	outer := map[T]map[T]bool{a: inner}
	localInner := map[T]bool{}
	for k, v := range inner {
		localInner[k] = v
	}
	delete(localInner, b)
	arrays := []map[T]packet{packets}
	picked := map[T]packet{}
	for k, v := range packets {
		v.values = append([]string(nil), v.values...)
		picked[k] = v
	}
	delete(picked, a)
	copied := clone(saved)
	out := []uint64{uint64(len(table)), uint64(len(first)), first[a], enumFlag(gotAOK), gotA, enumFlag(gotBOK), gotB, enumFlag(missingOK), missing, replaced[a], uint64(len(deleted)), enumFlag(deletedB), uint64(len(keys)), uint64(keys[0]), uint64(keys[len(keys)-1]), sum, uint64(len(table)), round[a], constructed[b], 1, uint64(len(bulk)), bulk[a], bulk[b], merged[a], merged[b], 0, 0, visited, total, uint64(len(iteration)), saved[a], saved[b], uint64(enums[a]), enumFlag(missingEnumOK), uint64(missingEnum), enumFlag(words[a] == text), uint64(len(words[a])), uint64(len(changed[a])), enumFlag(noWordOK), uint64(len(noWord)), uint64(original.key), enumFlag(original.values[0] == text), enumFlag(original.run != nil), enumFlag(local.run == nil), uint64(len(original.values)), uint64(len(noPacket.values)), enumFlag(noPacket.run == nil), uint64(noPacket.key), uint64(called), enumFlag(outer[a][b]), uint64(len(localInner)), uint64(len(outer[absent])), uint64(len(arrays[0])), uint64(len(picked)), uint64(len(copied)), copied[a]}
	if len(out) != 56 {
		panic("enum map-key oracle observation count changed")
	}
	return out
}

func enumMapKeyEffectsReference() []uint64 {
	var trace, calls uint64
	step := func(v uint8) enumU8 { trace = trace*10 + uint64(v); calls++; return enumU8(v) }
	a, v := step(1), step(2)
	m := map[enumU8]uint64{a: uint64(v)}
	b, w := step(3), step(4)
	m[b] = uint64(w)
	beforeTrace, beforeCalls := trace, calls
	got, ok := m[step(1)]
	removed := make(map[enumU8]uint64)
	for k, v := range m {
		removed[k] = v
	}
	delete(removed, step(3))
	_, has := removed[3]
	return []uint64{beforeTrace, beforeCalls, enumFlag(ok), got, uint64(len(removed)), enumFlag(has), trace, calls}
}

func enumMapKeyVectors() (string, string) {
	var input, want strings.Builder
	for _, row := range taskDataInputs() {
		fmt.Fprintln(&input, row.x, row.y)
		var out []uint64
		for _, v := range [][]uint64{enumMapKeyReference[enumI8](row.x, row.y), enumMapKeyReference[enumI16](row.x, row.y), enumMapKeyReference[enumI32](row.x, row.y), enumMapKeyReference[enumI64](row.x, row.y), enumMapKeyReference[enumU8](row.x, row.y), enumMapKeyReference[enumU16](row.x, row.y), enumMapKeyReference[enumU32](row.x, row.y), enumMapKeyReference[enumU64](row.x, row.y), enumMapKeyEffectsReference()} {
			out = append(out, v...)
		}
		if len(out) != 456 {
			panic("enum map-key corpus observation count changed")
		}
		for _, v := range out {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
