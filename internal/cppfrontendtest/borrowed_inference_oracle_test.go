package cppfrontendtest

import "sort"

type inferredCallbackResult[T any] struct {
	arrays  [][]T
	values  []T
	metrics []int64
	steps   int64
}

func inferredCallbacks[T any](xs []T, fallback T, fixed bool) inferredCallbackResult[T] {
	r := inferredCallbackResult[T]{}
	mark := func() { r.steps++ }
	identity := func(v T, _ int) T { mark(); return v }
	odd := func(_ T, i int) bool { mark(); return i%2 != 0 }
	for range xs {
		mark()
	}
	if fixed {
		r.arrays = append(r.arrays, handwrittenCallbackMap(xs, identity), handwrittenCallbackMap(xs, identity))
	} else {
		for i := 0; i < 4; i++ {
			r.arrays = append(r.arrays, handwrittenCallbackMap(xs, identity))
		}
		var selected []T
		for i, v := range xs {
			if odd(v, i) {
				selected = append(selected, v)
			}
		}
		r.arrays = append(r.arrays, selected)
		for i := 0; i < 2; i++ {
			var doubled []T
			for _, v := range xs {
				mark()
				doubled = append(doubled, v, v)
			}
			r.arrays = append(r.arrays, doubled)
		}
		r.arrays = append(r.arrays, borrowedMerge(xs, func(T, T) int64 { mark(); return 0 }))
	}
	keys := make([]int, len(xs))
	indices := make([]int, len(xs))
	for i := range xs {
		mark()
		keys[i] = -i
		indices[i] = i
	}
	sort.SliceStable(indices, func(i, j int) bool { return keys[indices[i]] < keys[indices[j]] })
	var reversed []T
	for _, i := range indices {
		reversed = append(reversed, xs[i])
	}
	r.arrays = append(r.arrays, reversed)
	last := func(_ T, v T, _ int) T { mark(); return v }
	r.values = append(r.values, handwrittenCallbackFold(xs, fallback, false, last), handwrittenCallbackFold(xs, fallback, true, last))
	find := func(right bool, otherwise T) (T, int64) {
		if right {
			for i := len(xs) - 1; i >= 0; i-- {
				if odd(xs[i], i) {
					return xs[i], int64(i)
				}
			}
		} else {
			for i, v := range xs {
				if odd(v, i) {
					return v, int64(i)
				}
			}
		}
		return otherwise, -1
	}
	if !fixed {
		first, _ := find(false, fallback)
		last, _ := find(true, fallback)
		r.values = append(r.values, first, last)
		var zero T
		checked, _ := find(false, zero)
		checkedLast, _ := find(true, zero)
		r.values = append(r.values, checked, checkedLast)
		all := true
		for i, v := range xs {
			if !odd(v, i) {
				all = false
				break
			}
		}
		any := false
		for i, v := range xs {
			if odd(v, i) {
				any = true
				break
			}
		}
		_, index := find(false, fallback)
		_, lastIndex := find(true, fallback)
		r.metrics = append(r.metrics, borrowedArrayBoolInt(all), borrowedArrayBoolInt(any), index, lastIndex)
	}
	count := int64(0)
	for i, v := range xs {
		if odd(v, i) {
			count++
		}
	}
	r.metrics = append(r.metrics, count)
	counter := func(a int64, _ T, _ int) int64 { mark(); return a + 1 }
	r.metrics = append(r.metrics, handwrittenCallbackFold(xs, int64(0), false, counter), handwrittenCallbackFold(xs, int64(0), true, counter))
	if !fixed {
		seed := handwrittenCallbackFold(xs, uint8(255), false, func(a uint8, _ T, _ int) uint8 { mark(); return a })
		r.metrics = append(r.metrics, int64(seed), borrowedArrayBoolInt(len(xs) > 1), borrowedArrayBoolInt(len(xs) > 1))
	}
	return r
}
func inferredCallbackTokens[T any](f collectionFixture, seed uint64, n int) []collectionValue {
	var xs []T
	for _, v := range f.values(seed) {
		xs = append(xs, v.value.(T))
	}
	fallback := xs[4]
	var out []collectionValue
	for _, fixed := range []bool{false, true} {
		values := xs[:n]
		if fixed {
			values = xs[:3]
		}
		r := inferredCallbacks(values, fallback, fixed)
		for _, a := range r.arrays {
			if !fixed {
				out = append(out, collectionToken(uint64(len(a))))
			}
			for _, v := range a {
				out = append(out, collectionToken(v))
			}
		}
		for _, v := range r.values {
			out = append(out, collectionToken(v))
		}
		for _, v := range r.metrics {
			out = append(out, collectionToken(v))
		}
		out = append(out, collectionToken(r.steps), collectionToken(r.steps))
	}
	return out
}
func borrowedInferenceReference(f collectionFixture, seed uint64, n int) []collectionValue {
	switch f.name {
	case "int8":
		return inferredCallbackTokens[int8](f, seed, n)
	case "int16":
		return inferredCallbackTokens[int16](f, seed, n)
	case "int32":
		return inferredCallbackTokens[int32](f, seed, n)
	case "int64":
		return inferredCallbackTokens[int64](f, seed, n)
	case "uint8":
		return inferredCallbackTokens[uint8](f, seed, n)
	case "uint16":
		return inferredCallbackTokens[uint16](f, seed, n)
	case "uint32":
		return inferredCallbackTokens[uint32](f, seed, n)
	case "uint64":
		return inferredCallbackTokens[uint64](f, seed, n)
	case "boolean":
		return inferredCallbackTokens[bool](f, seed, n)
	case "float32":
		return inferredCallbackTokens[float32](f, seed, n)
	case "float64":
		return inferredCallbackTokens[float64](f, seed, n)
	case "string":
		return inferredCallbackTokens[string](f, seed, n)
	}
	panic("unknown inferred callback payload")
}
