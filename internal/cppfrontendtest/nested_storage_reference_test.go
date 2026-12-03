package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenNestedStorage[T comparable](a, b, z T, n uint32, flag bool) string {
	identity := func(v T) T { return v }
	callback := identity
	if flag {
		callback = func(T) T { return z }
	}
	original := []handwrittenCopyPacket[T]{{[]T{a, b}, callback, a}, {[]T{}, nil, b}, {[]T{b}, identity, b}}
	clone := func(values []handwrittenCopyPacket[T]) []handwrittenCopyPacket[T] {
		out := make([]handwrittenCopyPacket[T], len(values))
		for i, v := range values {
			out[i] = handwrittenCopyPacketValue(v)
		}
		return out
	}
	replacement := handwrittenCopyPacketValue(original[0])
	replacement.items[0] = b
	replacement.items = append(replacement.items, a)
	replacement.value = b
	replacement.run = identity
	changed := clone(original)
	changed[0] = handwrittenCopyPacketValue(replacement)
	cloned := clone(original)
	mapped := clone(original)
	filtered := clone([]handwrittenCopyPacket[T]{original[0], original[2]})
	var doubled []handwrittenCopyPacket[T]
	for _, v := range original {
		doubled = append(doubled, handwrittenCopyPacketValue(v), handwrittenCopyPacketValue(v))
	}
	sorted := clone([]handwrittenCopyPacket[T]{changed[1], changed[2], changed[0]})
	joined := clone([]handwrittenCopyPacket[T]{original[0], original[2], original[1], original[0]})
	spliced := clone([]handwrittenCopyPacket[T]{original[0], replacement, original[2]})
	packets := [][]handwrittenCopyPacket[T]{original, changed, cloned, mapped, filtered, doubled, sorted, joined, spliced, clone(original[:2]), clone(original[1:]), clone([]handwrittenCopyPacket[T]{original[0], original[2]})}
	var zero T
	extracted := []handwrittenCopyPacket[T]{handwrittenCopyPacketValue(original[2]), handwrittenCopyPacketValue(original[0]), handwrittenCopyPacketValue(original[1]), {items: []T{}, value: zero}, handwrittenCopyPacketValue(original[2]), handwrittenCopyPacketValue(original[0])}
	rows := [][][]T{{{a, b}, {}, {b}}, {{a, b}, {}, {b}}, {{a}, {b}}, {{b, a, b}, {}, {b}}, {{b}, {}, {a, b}}, {{a, b}, {a}, {}, {b}}, {}, {}}
	for i := uint32(0); i < n; i++ {
		rows[7] = append(rows[7], []T{a, b})
	}
	var out strings.Builder
	writePacket := func(p handwrittenCopyPacket[T]) {
		writeGenericCollectionValues(&out, p.items)
		fmt.Fprint(&out, collectionToken(p.value).token, " ")
	}
	for _, values := range packets {
		fmt.Fprint(&out, len(values), " ")
		for _, p := range values {
			writePacket(p)
		}
	}
	for _, p := range extracted {
		writePacket(p)
	}
	for _, values := range rows {
		fmt.Fprint(&out, len(values), " ")
		for _, row := range values {
			writeGenericCollectionValues(&out, row)
		}
	}
	for _, values := range packets {
		result := make([]T, len(values))
		for i, p := range values {
			result[i] = handwrittenCopyPacketProject(p)
		}
		writeGenericCollectionValues(&out, result)
	}
	for _, p := range extracted {
		fmt.Fprint(&out, collectionToken(handwrittenCopyPacketProject(p)).token, " ")
	}
	for _, values := range packets {
		result := make([]bool, len(values))
		for i, p := range values {
			result[i] = p.run != nil
		}
		writeGenericCollectionValues(&out, result)
	}
	callbackResult := a
	if n == 0 {
		callbackResult = callback(a)
	}
	fmt.Fprint(&out, collectionToken(callbackResult).token, " ")
	first, last, present := int64(-1), int64(-1), int64(0)
	for i, v := range []T{a, b} {
		if first < 0 && v == a {
			first = int64(i)
		}
		if v == b {
			last = int64(i)
		}
	}
	if first >= 0 {
		present = 1
	}
	for _, v := range []int64{0, 2, 2, 3, int64(n), first, last, present} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for _, v := range []bool{true, true, true, false, true, true, n < 3} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
func nestedStorageExpected(f collectionFixture, x, y uint64, n uint32, flag bool) string {
	a, b, z := f.values(x)[0].value, f.values(y)[0].value, f.values(x)[1].value
	switch v := a.(type) {
	case int8:
		return handwrittenNestedStorage(v, b.(int8), z.(int8), n, flag)
	case int16:
		return handwrittenNestedStorage(v, b.(int16), z.(int16), n, flag)
	case int32:
		return handwrittenNestedStorage(v, b.(int32), z.(int32), n, flag)
	case int64:
		return handwrittenNestedStorage(v, b.(int64), z.(int64), n, flag)
	case uint8:
		return handwrittenNestedStorage(v, b.(uint8), z.(uint8), n, flag)
	case uint16:
		return handwrittenNestedStorage(v, b.(uint16), z.(uint16), n, flag)
	case uint32:
		return handwrittenNestedStorage(v, b.(uint32), z.(uint32), n, flag)
	case uint64:
		return handwrittenNestedStorage(v, b.(uint64), z.(uint64), n, flag)
	case float32:
		return handwrittenNestedStorage(v, b.(float32), z.(float32), n, flag)
	case float64:
		return handwrittenNestedStorage(v, b.(float64), z.(float64), n, flag)
	case bool:
		return handwrittenNestedStorage(v, b.(bool), z.(bool), n, flag)
	case string:
		return handwrittenNestedStorage(v, b.(string), z.(string), n, flag)
	}
	panic("unsupported nested-storage type")
}
