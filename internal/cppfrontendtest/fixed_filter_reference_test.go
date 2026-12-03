package cppfrontendtest

import "strings"

func handwrittenFixedFilter[T comparable](a, b T, mask uint64, flag bool) string {
	xs := [4]T{a, b, b, a}
	selected, same := []T{}, []T{}
	for i, v := range xs {
		if mask&(1<<uint(i)) != 0 {
			selected = append(selected, v)
		}
		if v == a {
			same = append(same, v)
		}
	}
	singleton := []T{}
	if flag {
		singleton = append(singleton, a)
	}
	changed := append([]T{}, selected...)
	if len(changed) != 0 {
		changed[0] = b
	}
	var out strings.Builder
	for _, values := range [][]T{selected, xs[:], {}, {}, singleton, same, xs[:], xs[:], changed, xs[:2]} {
		writeGenericCollectionValues(&out, values)
	}
	return out.String()
}

func fixedFilterExpected(f collectionFixture, x, y, mask uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenFixedFilter(v, b.(int8), mask, flag)
	case int16:
		return handwrittenFixedFilter(v, b.(int16), mask, flag)
	case int32:
		return handwrittenFixedFilter(v, b.(int32), mask, flag)
	case int64:
		return handwrittenFixedFilter(v, b.(int64), mask, flag)
	case uint8:
		return handwrittenFixedFilter(v, b.(uint8), mask, flag)
	case uint16:
		return handwrittenFixedFilter(v, b.(uint16), mask, flag)
	case uint32:
		return handwrittenFixedFilter(v, b.(uint32), mask, flag)
	case uint64:
		return handwrittenFixedFilter(v, b.(uint64), mask, flag)
	case float32:
		return handwrittenFixedFilter(v, b.(float32), mask, flag)
	case float64:
		return handwrittenFixedFilter(v, b.(float64), mask, flag)
	case bool:
		return handwrittenFixedFilter(v, b.(bool), mask, flag)
	case string:
		return handwrittenFixedFilter(v, b.(string), mask, flag)
	}
	panic("unsupported fixed filter reference type")
}
