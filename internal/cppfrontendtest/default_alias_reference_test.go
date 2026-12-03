package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenDefaultAliases[T comparable](a, b T) string {
	var out strings.Builder
	for _, values := range [][]T{{a, b, a, b}, {a, b}, {a, b, a, b}, {a, b}, {b, b}} {
		writeGenericCollectionValues(&out, values)
	}
	rows := [][3]T{{a, a, a}, {a, b, b}, {a, b, a}, {a, a, a}, {a, b, b}, {a, a, a}, {a, b, b}, {a, a, a}, {b, b, b}, {a, a, a}, {b, b, b}, {a, a, a}}
	for _, row := range rows {
		for _, value := range row {
			fmt.Fprint(&out, collectionToken(value).token, " ")
		}
	}
	for _, value := range []T{a, b, a, b} {
		fmt.Fprint(&out, collectionToken(value).token, " ")
	}
	return out.String()
}

func defaultAliasExpected(f collectionFixture, x, y uint64) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenDefaultAliases(v, b.(int8))
	case int16:
		return handwrittenDefaultAliases(v, b.(int16))
	case int32:
		return handwrittenDefaultAliases(v, b.(int32))
	case int64:
		return handwrittenDefaultAliases(v, b.(int64))
	case uint8:
		return handwrittenDefaultAliases(v, b.(uint8))
	case uint16:
		return handwrittenDefaultAliases(v, b.(uint16))
	case uint32:
		return handwrittenDefaultAliases(v, b.(uint32))
	case uint64:
		return handwrittenDefaultAliases(v, b.(uint64))
	case float32:
		return handwrittenDefaultAliases(v, b.(float32))
	case float64:
		return handwrittenDefaultAliases(v, b.(float64))
	case bool:
		return handwrittenDefaultAliases(v, b.(bool))
	case string:
		return handwrittenDefaultAliases(v, b.(string))
	}
	panic("unsupported default-alias reference type")
}
