package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenDynamicFlat[T comparable](a, b, z T, n uint32, flag bool) string {
	// Each shape is traversed in row-major order, preserving its exact leaves.
	flatten := func(rows [][]T) []T {
		var out []T
		for _, row := range rows {
			out = append(out, row...)
		}
		return out
	}
	rows := [][]T{{a, b}, {}, {b}, {a}}
	dd := flatten(rows)
	changed := append([]T(nil), dd...)
	changed[0] = b
	df := flatten([][]T{{a, b}, {b, a}})
	fd := flatten([][]T{{a, b}, {b}})
	cube := [][][]T{rows, {{}, {a}}}
	var deep []T
	for _, layer := range cube {
		deep = append(deep, flatten(layer)...)
	}
	mixed := [][][][]T{{{{a, b}}, {{}}}, {{{b}}, {{a}}}}
	var mixedFlat []T
	for _, group := range mixed {
		for _, fixedRow := range group {
			mixedFlat = append(mixedFlat, flatten(fixedRow)...)
		}
	}
	fixedFirst := [][][]T{{{a, b}}, {{b}}}
	var fixedFlat []T
	for _, layer := range fixedFirst {
		fixedFlat = append(fixedFlat, flatten(layer)...)
	}
	selected := append([]T(nil), dd...)
	if !flag {
		selected = flatten([][]T{{a}, {b}, {}, {a, b}})
	}
	var repeated []T
	for i := uint32(0); i < n; i++ {
		repeated = append(repeated, fd...)
	}
	values := [][]T{dd, changed, df, fd, deep, mixedFlat, fixedFlat, {a, b}, {}, {}, {}, {a, a, b, b}, {a, b}, selected, repeated, flatten(rows[1:])}
	identity := func(v T) T { return v }
	callback := identity
	if flag {
		callback = func(T) T { return z }
	}
	packet := handwrittenCopyPacket[T]{[]T{a, b}, callback, a}
	empty := handwrittenCopyPacket[T]{items: []T{}, value: b}
	original := []handwrittenCopyPacket[T]{handwrittenCopyPacketValue(packet), empty, handwrittenCopyPacketValue(packet)}
	replacement := handwrittenCopyPacketValue(packet)
	replacement.items[0] = b
	replacement.value = b
	replacement.run = identity
	changedPackets := []handwrittenCopyPacket[T]{replacement, empty, handwrittenCopyPacketValue(packet)}
	packets := [][]handwrittenCopyPacket[T]{original, changedPackets}
	var out strings.Builder
	for _, value := range values {
		writeGenericCollectionValues(&out, value)
	}
	for _, list := range packets {
		fmt.Fprint(&out, len(list), " ")
		for _, p := range list {
			writeGenericCollectionValues(&out, p.items)
			fmt.Fprint(&out, collectionToken(p.value).token, " ")
		}
	}
	for _, list := range packets {
		values := make([]T, len(list))
		for i, p := range list {
			values[i] = handwrittenCopyPacketProject(p)
		}
		writeGenericCollectionValues(&out, values)
	}
	for _, list := range packets {
		values := make([]bool, len(list))
		for i, p := range list {
			values[i] = p.run != nil
		}
		writeGenericCollectionValues(&out, values)
	}
	result := a
	if n == 0 {
		result = callback(a)
	}
	fmt.Fprint(&out, collectionToken(result).token, " ")
	writeGenericCollectionValues(&out, []bool{true, false, true})
	return out.String()
}
func dynamicFlatExpected(f collectionFixture, x, y uint64, n uint32, flag bool) string {
	a, b, z := f.values(x)[0].value, f.values(y)[0].value, f.values(x)[1].value
	switch v := a.(type) {
	case int8:
		return handwrittenDynamicFlat(v, b.(int8), z.(int8), n, flag)
	case int16:
		return handwrittenDynamicFlat(v, b.(int16), z.(int16), n, flag)
	case int32:
		return handwrittenDynamicFlat(v, b.(int32), z.(int32), n, flag)
	case int64:
		return handwrittenDynamicFlat(v, b.(int64), z.(int64), n, flag)
	case uint8:
		return handwrittenDynamicFlat(v, b.(uint8), z.(uint8), n, flag)
	case uint16:
		return handwrittenDynamicFlat(v, b.(uint16), z.(uint16), n, flag)
	case uint32:
		return handwrittenDynamicFlat(v, b.(uint32), z.(uint32), n, flag)
	case uint64:
		return handwrittenDynamicFlat(v, b.(uint64), z.(uint64), n, flag)
	case float32:
		return handwrittenDynamicFlat(v, b.(float32), z.(float32), n, flag)
	case float64:
		return handwrittenDynamicFlat(v, b.(float64), z.(float64), n, flag)
	case bool:
		return handwrittenDynamicFlat(v, b.(bool), z.(bool), n, flag)
	case string:
		return handwrittenDynamicFlat(v, b.(string), z.(string), n, flag)
	}
	panic("unsupported flat reference type")
}
