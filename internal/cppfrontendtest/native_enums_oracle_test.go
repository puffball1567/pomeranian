package cppfrontendtest

import (
	"fmt"
	"strings"
)

type enumI8 int8
type enumI16 int16
type enumI32 int32
type enumI64 int64
type enumU8 uint8
type enumU16 uint16
type enumU32 uint32
type enumU64 uint64
type enumInteger interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func enumReference[T enumInteger](x, y, high, size uint64) []uint64 {
	a := T(x)
	copy := a
	a = T(y)
	echo := func(v T) T { return v }
	choose := func(_, b T) T { return b }
	echoed := echo(copy)
	values := [2]T{copy, a}
	saved := values
	values[0] = T(high)
	record := struct{ mode T }{copy}
	original := record
	record.mode = T(1)
	sum := uint64(0)
	for _, v := range saved {
		sum += uint64(v)
	}
	flag := func(v bool) uint64 {
		if v {
			return 1
		}
		return 0
	}
	return []uint64{uint64(T(x)), uint64(a), uint64(copy), uint64(echoed), uint64(saved[0]), uint64(values[0]), uint64(saved[1]), uint64(original.mode), uint64(record.mode), 0, 1, high, flag(copy == a), flag(copy != a), flag(copy < a), flag(copy <= a), flag(copy > a), flag(copy >= a), uint64(choose(a, copy)), size, sum, 1}
}
func nativeEnumVectors() (string, string) {
	var input, want strings.Builder
	for _, r := range taskDataInputs() {
		fmt.Fprintln(&input, r.x, r.y)
		rows := [][]uint64{enumReference[enumI8](r.x, r.y, 127, 1), enumReference[enumI16](r.x, r.y, 32767, 2), enumReference[enumI32](r.x, r.y, 2147483647, 4), enumReference[enumI64](r.x, r.y, 9223372036854775807, 8), enumReference[enumU8](r.x, r.y, 255, 1), enumReference[enumU16](r.x, r.y, 65535, 2), enumReference[enumU32](r.x, r.y, 4294967295, 4), enumReference[enumU64](r.x, r.y, ^uint64(0), 8)}
		for _, row := range rows {
			for _, v := range row {
				fmt.Fprint(&want, v, " ")
			}
		}
		trace, calls := uint64(0), uint64(0)
		step := func(v uint8) enumU8 { trace = trace*10 + uint64(v); calls++; return enumU8(v) }
		a := step(1)
		b := step(2)
		fmt.Fprintln(&want, uint64(a)<<8|uint64(b), trace, calls, 0)
	}
	return input.String(), want.String()
}
