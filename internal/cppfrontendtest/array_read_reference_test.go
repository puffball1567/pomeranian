package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenArrayReads[T comparable](a, b T, n uint32, flag bool) string {
	rows := [2][2]T{{a, b}, {b, a}}
	var flat [4]T
	position := 0
	for _, row := range rows {
		for _, v := range row {
			flat[position] = v
			position++
		}
	}
	fixed := [][4]T{flat, flat, flat, flat, {a, a, a, a}, {a, a, a, a}, {a, b, b, a}, {a, b, b, a}}
	dynamic := [][]T{{a, b, b}, {a, b, b}, {a, b, b}, {}, {a, b, b}, {}}
	if flag {
		dynamic[3] = []T{a, b, b}
	}
	for i := uint32(0); i < n; i++ {
		dynamic[5] = append(dynamic[5], a, b, b)
	}
	var out strings.Builder
	for _, values := range fixed {
		for _, v := range values {
			fmt.Fprint(&out, collectionToken(v).token, " ")
		}
	}
	for _, values := range dynamic {
		writeGenericCollectionValues(&out, values)
	}
	return out.String()
}
func arrayReadExpected(f collectionFixture, x, y uint64, n uint32, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenArrayReads(v, b.(int8), n, flag)
	case int16:
		return handwrittenArrayReads(v, b.(int16), n, flag)
	case int32:
		return handwrittenArrayReads(v, b.(int32), n, flag)
	case int64:
		return handwrittenArrayReads(v, b.(int64), n, flag)
	case uint8:
		return handwrittenArrayReads(v, b.(uint8), n, flag)
	case uint16:
		return handwrittenArrayReads(v, b.(uint16), n, flag)
	case uint32:
		return handwrittenArrayReads(v, b.(uint32), n, flag)
	case uint64:
		return handwrittenArrayReads(v, b.(uint64), n, flag)
	case float32:
		return handwrittenArrayReads(v, b.(float32), n, flag)
	case float64:
		return handwrittenArrayReads(v, b.(float64), n, flag)
	case bool:
		return handwrittenArrayReads(v, b.(bool), n, flag)
	case string:
		return handwrittenArrayReads(v, b.(string), n, flag)
	}
	panic("unsupported read borrowing reference type")
}
