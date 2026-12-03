package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
)

// The reference uses Go maps with explicit copies for the source value semantics.
func integerMapGenericReference[T enumInteger](x, y uint64) []uint64 {
	a, b := T(x), T(y)
	c := a + T(1)
	if c == b {
		c += T(1)
	}
	text := "\x00owned-012345678901234567890" + fmt.Sprint(x)
	other := "second" + fmt.Sprint(y)
	clone := func(m map[T]string) map[T]string {
		out := make(map[T]string)
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	first := map[T]string{a: text}
	table := clone(first)
	table[b] = other
	saved := clone(table)
	got, ok := table[a]
	missing, missingOK := table[c]
	changed := clone(table)
	changed[a] = "changed"
	removed := clone(changed)
	delete(removed, b)
	_, has := removed[b]
	var keys []T
	for k := range table {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	fixed := []T{c, b, a}
	sort.Slice(fixed, func(i, j int) bool { return fixed[i] < fixed[j] })
	restored := clone(table)
	bulk := make(map[T]string)
	for i, k := range []T{a, b, a} {
		bulk[k] = []string{"one", "two", "three"}[i]
	}
	merged := clone(table)
	for k, v := range bulk {
		merged[k] = v
	}
	iteration := clone(table)
	var visited, bytes uint64
	for k, v := range table {
		visited++
		bytes += uint64(len(v))
		delete(iteration, k)
	}
	nested := map[T]map[T]string{a: {a: text}}
	local := clone(nested[a])
	delete(local, a)
	lists := []map[T]string{clone(table)}
	picked := clone(lists[0])
	delete(picked, a)
	forwarded := clone(table)
	forwarded[a] = "forward"
	narrowed := clone(table)
	narrowed[b] = "forward"
	bools := map[T]bool{a: true}
	pairs := map[T][2]string{a: {text, other}}
	expected := text
	if a == b {
		expected = other
	}
	bulkB := "two"
	if a == b {
		bulkB = "three"
	}
	out := []uint64{uint64(len(table)), uint64(len(first)), enumFlag(first[a] == text), enumFlag(ok), enumFlag(got == expected), enumFlag(missingOK), uint64(len(missing)), enumFlag(changed[a] == "changed"), uint64(len(removed)), enumFlag(has),
		uint64(len(keys)), uint64(keys[0]), uint64(keys[len(keys)-1]), uint64(fixed[0]), uint64(fixed[1]), uint64(fixed[2]), uint64(len(table)), enumFlag(restored[a] == got),
		1, enumFlag(bulk[a] == "three"), enumFlag(bulk[b] == bulkB), 0, 0, enumFlag(merged[a] == "three"), visited, bytes, uint64(len(iteration)), enumFlag(saved[a] == got),
		enumFlag(nested[a][a] == text), uint64(len(local)), uint64(len(lists[0])), uint64(len(picked)), enumFlag(forwarded[a] == "forward"), enumFlag(narrowed[b] == "forward"), enumFlag(bools[a]), enumFlag(pairs[a][0] == text), 0, 0, 0, 0}
	if len(out) != 40 {
		panic("integer Map oracle observation count changed")
	}
	return out
}
func integerMapGenericVectors() (string, string) {
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x, v.y)
		all := [][]uint64{integerMapGenericReference[int8](v.x, v.y), integerMapGenericReference[int16](v.x, v.y), integerMapGenericReference[int32](v.x, v.y), integerMapGenericReference[int64](v.x, v.y), integerMapGenericReference[uint8](v.x, v.y), integerMapGenericReference[uint16](v.x, v.y), integerMapGenericReference[uint32](v.x, v.y), integerMapGenericReference[uint64](v.x, v.y)}
		for _, row := range all {
			for _, x := range row {
				fmt.Fprint(&want, x, " ")
			}
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
