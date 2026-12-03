package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenGenericArrows[T comparable](a, b T, mask uint64, flag bool) string {
	xs := [4]T{a, b, b, a}
	selected, same, expanded := []T{}, []T{}, []T{}
	for i, v := range xs {
		if mask&(1<<uint(i)) != 0 {
			selected = append(selected, v)
		}
		if v == a {
			same = append(same, v)
		}
		expanded = append(expanded, v, a)
	}
	conditional, singleton := []T{}, []T{}
	if flag {
		conditional = append(conditional, xs[:]...)
		singleton = append(singleton, a)
	}
	var out strings.Builder
	for _, values := range [][]T{selected, selected, xs[:], same, xs[:], conditional, {}, singleton, expanded, expanded} {
		writeGenericCollectionValues(&out, values)
	}
	for _, v := range xs {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for i := 0; i < 5; i++ {
		fmt.Fprint(&out, collectionToken(a).token, " ")
	}
	return out.String()
}

func genericArrowsExpected(f collectionFixture, x, y, mask uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenGenericArrows(v, b.(int8), mask, flag)
	case int16:
		return handwrittenGenericArrows(v, b.(int16), mask, flag)
	case int32:
		return handwrittenGenericArrows(v, b.(int32), mask, flag)
	case int64:
		return handwrittenGenericArrows(v, b.(int64), mask, flag)
	case uint8:
		return handwrittenGenericArrows(v, b.(uint8), mask, flag)
	case uint16:
		return handwrittenGenericArrows(v, b.(uint16), mask, flag)
	case uint32:
		return handwrittenGenericArrows(v, b.(uint32), mask, flag)
	case uint64:
		return handwrittenGenericArrows(v, b.(uint64), mask, flag)
	case float32:
		return handwrittenGenericArrows(v, b.(float32), mask, flag)
	case float64:
		return handwrittenGenericArrows(v, b.(float64), mask, flag)
	case bool:
		return handwrittenGenericArrows(v, b.(bool), mask, flag)
	case string:
		return handwrittenGenericArrows(v, b.(string), mask, flag)
	}
	panic("unsupported generic-arrow reference type")
}
