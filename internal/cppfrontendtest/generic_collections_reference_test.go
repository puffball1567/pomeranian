package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
)

func writeGenericCollectionValues[T any](out *strings.Builder, values []T) {
	fmt.Fprint(out, len(values), " ")
	for _, v := range values {
		fmt.Fprint(out, collectionToken(v).token, " ")
	}
}
func genericCollectionPredicate(i int) bool { return i%3 != 1 }
func handwrittenGenericCollection[T comparable](a, b T, n int, flag bool) string {
	xs := make([]T, 0, n)
	for i := 0; i < n; i++ {
		v := a
		if i%2 != 0 {
			v = b
		}
		xs = append(xs, v)
	}
	copied := append([]T{}, xs...)
	var filtered, fixed, expanded, empty []T
	left, right, optional, record := a, b, a, a
	pair := [2]T{a, b}
	accumulated := []T{a, b}
	all, any, first, last, count := true, false, int64(-1), int64(-1), int64(0)
	var found, foundLast T
	for i, v := range xs {
		hit := genericCollectionPredicate(i)
		all = all && hit
		any = any || hit
		if hit {
			filtered = append(filtered, v)
			if first < 0 {
				first = int64(i)
				found = v
			}
			last = int64(i)
			count++
			foundLast = v
		}
		fixed = append(fixed, v, v)
		chunk := []T{v, v}
		expanded = append(expanded, chunk...)
		left = v
		record = v
		if flag {
			optional = v
		}
		pair = [2]T{pair[1], v}
		accumulated = append(append([]T{}, accumulated...), v)
	}
	for i := len(xs) - 1; i >= 0; i-- {
		right = xs[i]
	}
	or, orLast := b, a
	if any {
		or, orLast = found, foundLast
	}
	fn := handwrittenReferenceIdentity[T]
	for range xs {
		keep := func(callback func(T) T, _ T) func(T) T { return callback }
		fn = keep(fn, a)
	}
	var out strings.Builder
	for _, values := range [][]T{xs, copied, filtered, fixed, expanded, empty, accumulated} {
		writeGenericCollectionValues(&out, values)
	}
	for _, v := range []T{left, right, optional, record, or, orLast, fn(b), a, pair[0], pair[1]} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	bits := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	for _, v := range []int64{bits(all), bits(any), first, last, count, int64(n), bits(any), bits(any)} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for _, v := range []T{found, foundLast} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
func genericCollectionExpected(f collectionFixture, x, y uint64, n int, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenGenericCollection(v, b.(int8), n, flag)
	case int16:
		return handwrittenGenericCollection(v, b.(int16), n, flag)
	case int32:
		return handwrittenGenericCollection(v, b.(int32), n, flag)
	case int64:
		return handwrittenGenericCollection(v, b.(int64), n, flag)
	case uint8:
		return handwrittenGenericCollection(v, b.(uint8), n, flag)
	case uint16:
		return handwrittenGenericCollection(v, b.(uint16), n, flag)
	case uint32:
		return handwrittenGenericCollection(v, b.(uint32), n, flag)
	case uint64:
		return handwrittenGenericCollection(v, b.(uint64), n, flag)
	case float32:
		return handwrittenGenericCollection(v, b.(float32), n, flag)
	case float64:
		return handwrittenGenericCollection(v, b.(float64), n, flag)
	case bool:
		return handwrittenGenericCollection(v, b.(bool), n, flag)
	case string:
		return handwrittenGenericCollection(v, b.(string), n, flag)
	}
	panic("unsupported generic collection type")
}
func handwrittenGenericCollectionSort[T handwrittenReferenceInteger](a, b T, n int, compare bool) string {
	values := make([]T, 0, n)
	for i := 0; i < n; i++ {
		v := a
		if i%2 != 0 {
			v = b
		}
		values = append(values, v)
	}
	fixed := []T{a, b, a, b}
	sort.SliceStable(values, func(i, j int) bool { return values[i] < values[j] })
	sort.SliceStable(fixed, func(i, j int) bool { return fixed[i] < fixed[j] })
	var out strings.Builder
	writeGenericCollectionValues(&out, values)
	for _, v := range fixed {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	if compare {
		writeGenericCollectionValues(&out, values)
		for _, v := range fixed {
			fmt.Fprint(&out, collectionToken(v).token, " ")
		}
	}
	return out.String()
}
func genericCollectionSortExpected(f collectionFixture, x, y uint64, n int) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenGenericCollectionSort(v, b.(int8), n, true)
	case int16:
		return handwrittenGenericCollectionSort(v, b.(int16), n, true)
	case int32:
		return handwrittenGenericCollectionSort(v, b.(int32), n, true)
	case int64:
		return handwrittenGenericCollectionSort(v, b.(int64), n, true)
	case uint8:
		return handwrittenGenericCollectionSort(v, b.(uint8), n, false)
	case uint16:
		return handwrittenGenericCollectionSort(v, b.(uint16), n, false)
	case uint32:
		return handwrittenGenericCollectionSort(v, b.(uint32), n, false)
	case uint64:
		return handwrittenGenericCollectionSort(v, b.(uint64), n, false)
	}
	panic("unsupported generic key type")
}
