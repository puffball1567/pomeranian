package cppfrontendtest

import (
	"fmt"
	"reflect"
	"strings"
)

func handwrittenCheckedFixedRead[T any](values []T, index uint64) (bool, T) {
	var zero T
	if index >= uint64(len(values)) {
		return false, zero
	}
	return true, values[int(index)]
}
func handwrittenCheckedFixedWrite[T any](values []T, index uint64, replacement T) (bool, []T) {
	copy := append([]T(nil), values...)
	if index >= uint64(len(copy)) {
		return false, copy
	}
	copy[int(index)] = replacement
	return true, copy
}
func checkedFixedIndices(i int64) []uint64 {
	return []uint64{uint64(int8(i)), uint64(int16(i)), uint64(int32(i)), uint64(i), uint64(uint8(i)), uint64(uint16(i)), uint64(uint32(i)), uint64(i)}
}
func checkedFixedDefault(v collectionValue) collectionValue {
	return collectionToken(reflect.Zero(reflect.TypeOf(v.value)).Interface())
}
func checkedFixedExpected(f collectionFixture, x, y uint64, index int64, flag bool) string {
	a, b := f.values(x)[0], f.values(y)[0]
	zero := checkedFixedDefault(a)
	original := []collectionValue{a, b, a}
	var arrays [][]collectionValue
	var values []collectionValue
	var flags []bool
	for _, at := range checkedFixedIndices(index) {
		ok, v := handwrittenCheckedFixedRead(original, at)
		if !ok {
			v = zero
		}
		written, copy := handwrittenCheckedFixedWrite(original, at, b)
		arrays = append(arrays, copy)
		values = append(values, v)
		flags = append(flags, ok, written)
	}
	changed := append([]collectionValue(nil), arrays[0]...)
	changed[0] = b
	arrays = append(arrays, original, changed)
	values = append(values, zero)
	flags = append(flags, false, false)
	var out strings.Builder
	for _, v := range arrays {
		writeCollection(&out, v)
	}
	for _, v := range values {
		out.WriteString(v.token)
		out.WriteByte(' ')
	}
	for _, v := range flags {
		fmt.Fprint(&out, boolDigit(v), " ")
	}
	type packet struct {
		items   []collectionValue
		value   collectionValue
		present bool
	}
	base := packet{[]collectionValue{a, b}, a, flag}
	missing := packet{nil, zero, false}
	read := missing
	written := base
	ok := index == 0
	if ok {
		read = base
		written = packet{nil, b, false}
	}
	modified := packet{append([]collectionValue(nil), read.items...), b, true}
	if len(modified.items) > 0 {
		modified.items[0] = b
	}
	for _, p := range []packet{base, read, missing, written, modified} {
		writeCollection(&out, p.items)
		out.WriteString(p.value.token)
		fmt.Fprint(&out, " ", boolDigit(p.present), " ")
	}
	for _, v := range []bool{ok, ok, flag, read.present} {
		fmt.Fprint(&out, boolDigit(v), " ")
	}
	return out.String()
}
