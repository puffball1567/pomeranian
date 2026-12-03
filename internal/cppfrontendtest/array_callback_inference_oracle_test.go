package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenCallbackMap[A, B any](values []A, fn func(A, int) B) []B {
	out := make([]B, 0, len(values))
	for i, v := range values {
		out = append(out, fn(v, i))
	}
	return out
}
func handwrittenCallbackFold[A, T any](values []T, seed A, right bool, fn func(A, T, int) A) A {
	if right {
		for i := len(values) - 1; i >= 0; i-- {
			seed = fn(seed, values[i], i)
		}
	} else {
		for i, v := range values {
			seed = fn(seed, v, i)
		}
	}
	return seed
}
func arrayCallbackInferenceExpected(out *strings.Builder, values []collectionValue, fallback collectionValue, fixed bool) {
	copy := handwrittenCallbackMap(values, func(v collectionValue, _ int) collectionValue { return v })
	reversed := handwrittenCallbackMap(values, func(_ collectionValue, i int) collectionValue { return values[len(values)-1-i] })
	var odd, doubled []collectionValue
	first, last, count := int64(-1), int64(-1), int64(0)
	for i, v := range values {
		doubled = append(doubled, v, v)
		if i%2 != 0 {
			odd = append(odd, v)
			if first < 0 {
				first = int64(i)
			}
			last = int64(i)
			count++
		}
	}
	if fixed {
		for _, a := range [][]collectionValue{copy, copy, reversed} {
			for _, v := range a {
				fmt.Fprint(out, v.token, " ")
			}
		}
	} else {
		for _, a := range [][]collectionValue{copy, copy, copy, copy, odd, doubled, doubled, copy, reversed} {
			writeCollection(out, a)
		}
	}
	keep := func(_ collectionValue, v collectionValue, _ int) collectionValue { return v }
	for _, v := range []collectionValue{handwrittenCallbackFold(values, fallback, false, keep), handwrittenCallbackFold(values, fallback, true, keep)} {
		fmt.Fprint(out, v.token, " ")
	}
	if fixed {
		fmt.Fprint(out, count, " ", len(values), " ", len(values), " ")
		return
	}
	for _, i := range []int64{first, last} {
		v := fallback
		if i >= 0 {
			v = values[i]
		}
		fmt.Fprint(out, v.token, " ")
	}
	all, any := 0, 0
	if len(values) == 0 {
		all = 1
	}
	if count > 0 {
		any = 1
	}
	counter := func(a int64, _ collectionValue, _ int) int64 { return a + 1 }
	seed := handwrittenCallbackFold(values, uint8(255), false, func(a uint8, _ collectionValue, _ int) uint8 { return a })
	fmt.Fprint(out, all, " ", any, " ", uint64(first), " ", uint64(last), " ", count, " ", handwrittenCallbackFold(values, int64(0), false, counter), " ", handwrittenCallbackFold(values, int64(0), true, counter), " ", seed, " ")
}
