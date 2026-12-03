package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenCallbackProofs[T comparable](a, b T, flag bool) string {
	xs := []T{a, b, a, b}
	even, odd, expanded := []T{}, []T{}, []T{}
	for i, v := range xs {
		if i%2 == 0 {
			even = append(even, v)
		} else {
			odd = append(odd, v)
		}
		expanded = append(expanded, v, v)
	}
	selected := odd
	if flag {
		selected = even
	}
	reversed := []T{xs[3], xs[2], xs[1], xs[0]}
	var out strings.Builder
	for _, values := range [][]T{even, selected, selected, xs, expanded, reversed, xs, even, even, selected, {}} {
		writeGenericCollectionValues(&out, values)
	}
	for _, v := range []T{b, a, a, a, b, b} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	fmt.Fprint(&out, "0 1 0 2 2 ")
	return out.String()
}

func callbackProofExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenCallbackProofs(v, b.(int8), flag)
	case int16:
		return handwrittenCallbackProofs(v, b.(int16), flag)
	case int32:
		return handwrittenCallbackProofs(v, b.(int32), flag)
	case int64:
		return handwrittenCallbackProofs(v, b.(int64), flag)
	case uint8:
		return handwrittenCallbackProofs(v, b.(uint8), flag)
	case uint16:
		return handwrittenCallbackProofs(v, b.(uint16), flag)
	case uint32:
		return handwrittenCallbackProofs(v, b.(uint32), flag)
	case uint64:
		return handwrittenCallbackProofs(v, b.(uint64), flag)
	case float32:
		return handwrittenCallbackProofs(v, b.(float32), flag)
	case float64:
		return handwrittenCallbackProofs(v, b.(float64), flag)
	case bool:
		return handwrittenCallbackProofs(v, b.(bool), flag)
	case string:
		return handwrittenCallbackProofs(v, b.(string), flag)
	}
	panic("unsupported callback-proof reference type")
}
