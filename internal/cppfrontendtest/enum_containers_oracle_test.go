package cppfrontendtest

import (
	"fmt"
	"strings"
)

type enumContainerPacket[T enumInteger] struct {
	items []T
	pair  [2]T
	run   func(T) T
	value T
}

func cloneEnumSlice[T enumInteger](v []T) []T { return append([]T(nil), v...) }
func cloneEnumPacket[T enumInteger](p enumContainerPacket[T]) enumContainerPacket[T] {
	p.items = cloneEnumSlice(p.items)
	return p
}
func cloneEnumMap[T enumInteger](m map[string]T) map[string]T {
	out := map[string]T{}
	for k, v := range m {
		out[k] = v
	}
	return out
}
func enumFlag(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}
func enumRead[T enumInteger](v []T, index int) (T, bool) {
	if index < 0 || index >= len(v) {
		return T(0), false
	}
	return v[index], true
}

func enumContainerReference[T enumInteger](x, y uint64) []uint64 {
	a, b, zero := T(x), T(y), T(0)
	xs := []T{a, b}
	saved := cloneEnumSlice(xs)
	xs = append(cloneEnumSlice(xs), a, zero)
	appended := cloneEnumSlice(xs)
	xs = cloneEnumSlice(xs)
	xs[0] = b
	missing, missingOK := enumRead(xs, -1)
	huge, hugeOK := enumRead(xs, len(xs))
	badWrite := cloneEnumSlice(xs)
	reversed := cloneEnumSlice(xs)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	clipped := cloneEnumSlice(xs[1:])
	joined := append(cloneEnumSlice(saved), b)
	var total, count uint64
	for _, v := range cloneEnumSlice(xs) {
		count++
		if count > 4 {
			break
		}
		total += uint64(v)
		xs[int(count)] = zero
		xs = append(xs, zero)
	}

	index, last := int64(-1), int64(-1)
	for i, v := range saved {
		if v == a && index < 0 {
			index = int64(i)
		}
	}
	for i, v := range append(cloneEnumSlice(saved), a) {
		if v == a {
			last = int64(i)
		}
	}
	included := false
	for _, v := range saved {
		included = included || v == b
	}
	table := map[string]T{"a\x00b": a}
	frozen := cloneEnumMap(table)
	table["second"] = b
	got, gotOK := table["a\x00b"]
	absent, absentOK := table["missing"]
	replaced := cloneEnumMap(table)
	replaced["a\x00b"] = b
	deleted := cloneEnumMap(replaced)
	delete(deleted, "second")
	_, deletedOK := deleted["second"]
	round := cloneEnumMap(table)
	var valueSum uint64
	for _, v := range table {
		valueSum += uint64(v)
	}
	bulk := map[string]T{}
	for i, key := range []string{"a\x00b", "other", "a\x00b"} {
		bulk[key] = []T{a, b, b}[i]
	}
	merged := cloneEnumMap(frozen)
	for key, value := range bulk {
		merged[key] = value
	}
	identity := func(v T) T { return v }
	packet := enumContainerPacket[T]{cloneEnumSlice(saved), [2]T{a, b}, identity, a}
	packets := map[int64]enumContainerPacket[T]{-1: cloneEnumPacket(packet)}
	fetched := cloneEnumPacket(packets[-1])
	local := cloneEnumPacket(fetched)
	local.items[0] = b
	local.pair[0] = b
	local.run = nil
	local.value = b
	original := cloneEnumPacket(packets[-1])
	packetArray := []enumContainerPacket[T]{cloneEnumPacket(packet)}
	picked := cloneEnumPacket(packetArray[0])
	picked.items = append(picked.items, b)
	picked.pair[1] = a
	again := cloneEnumPacket(packetArray[0])
	functions := map[bool]func(T) T{true: identity}
	called := functions[true](b)
	rows := [][]T{cloneEnumSlice(saved), {b}}
	changedRows := [][]T{cloneEnumSlice(rows[0]), cloneEnumSlice(rows[1])}
	changedRows[0] = append(changedRows[0], b)
	rowMap := map[uint8][]T{1: cloneEnumSlice(saved)}
	localRow := cloneEnumSlice(rowMap[1])
	localRow[1] = a
	actions := []func(T) T{identity}
	invoked := actions[0](a)
	noPacket := packets[99]
	return []uint64{
		uint64(len(xs)), uint64(len(saved)), uint64(saved[0]), uint64(saved[1]), uint64(appended[0]), 1, uint64(xs[0]), uint64(reversed[0]), uint64(reversed[3]), uint64(len(clipped)), uint64(clipped[0]), uint64(clipped[1]),
		uint64(len(joined)), uint64(joined[2]), enumFlag(missingOK), uint64(missing), enumFlag(hugeOK), uint64(huge), 0, uint64(len(badWrite)), uint64(index), uint64(last), enumFlag(included), total, uint64(xs[4]), count,
		uint64(len(frozen)), uint64(frozen["a\x00b"]), uint64(len(table)), enumFlag(gotOK), uint64(got), enumFlag(absentOK), uint64(absent), uint64(replaced["a\x00b"]), uint64(len(deleted)), enumFlag(deletedOK),
		uint64(round["a\x00b"]), uint64(round["second"]), uint64(len(table)), uint64(len(table)), valueSum, uint64(len(table)), 1, uint64(bulk["a\x00b"]), uint64(len(bulk)), 0, 0, uint64(merged["a\x00b"]),
		uint64(original.items[0]), uint64(original.pair[0]), uint64(original.value), enumFlag(original.run != nil), uint64(local.items[0]), enumFlag(local.run == nil), uint64(len(again.items)), uint64(again.pair[1]), 1, uint64(called),
		uint64(len(rows[0])), uint64(len(changedRows[0])), uint64(rowMap[1][1]), uint64(invoked), uint64(len(noPacket.items)), enumFlag(noPacket.run == nil),
	}
}

func enumContainerEffectsReference() []uint64 {
	var trace, calls uint64
	step := func(v uint8) enumU8 { trace = trace*10 + uint64(v); calls++; return enumU8(v) }
	initial := []enumU8{step(1), step(2)}
	saved := cloneEnumSlice(initial)
	values := append(cloneEnumSlice(initial), step(3), step(4))
	table := map[string]enumU8{"mode": step(5)}
	_, ok := table["absent"]
	return []uint64{uint64(saved[0]), uint64(saved[1]), uint64(len(values)), uint64(values[3]), uint64(table["mode"]), trace, calls, enumFlag(ok)}
}

func enumContainerVectors() (string, string) {
	var input, want strings.Builder
	for _, row := range taskDataInputs() {
		fmt.Fprintln(&input, row.x, row.y)
		rows := [][]uint64{enumContainerReference[enumI8](row.x, row.y), enumContainerReference[enumI16](row.x, row.y), enumContainerReference[enumI32](row.x, row.y), enumContainerReference[enumI64](row.x, row.y), enumContainerReference[enumU8](row.x, row.y), enumContainerReference[enumU16](row.x, row.y), enumContainerReference[enumU32](row.x, row.y), enumContainerReference[enumU64](row.x, row.y), enumContainerEffectsReference()}
		count := 0
		for _, values := range rows {
			count += len(values)
			for _, v := range values {
				fmt.Fprint(&want, v, " ")
			}
		}
		if count != 520 {
			panic("enum collection observation count changed")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
