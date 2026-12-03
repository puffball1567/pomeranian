package cppfrontendtest

import (
	"fmt"
	"strings"
)

// Clone Go's variadic backing storage to model independent owning arrays.
func restArrowExpected(out *strings.Builder, f collectionFixture, x, y uint64) {
	a, b := f.values(x)[0], f.values(y)[0]
	xs := []collectionValue{a, b, a}
	gather := func(v ...collectionValue) []collectionValue { return append([]collectionValue(nil), v...) }
	head := func(v, copy collectionValue, tail ...collectionValue) []collectionValue {
		return append([]collectionValue{v, copy}, tail...)
	}
	changed := gather(xs...)
	changed[0] = b
	changed = append(changed, b)
	for _, row := range [][]collectionValue{xs, gather(xs...), gather(append([]collectionValue{a, b}, xs...)...), gather(append([]collectionValue{a}, xs...)...), head(a, a), head(b, a, xs...), gather(xs...), gather(xs...), changed, gather(xs...), gather(), gather(append([]collectionValue{b}, xs...)...)} {
		writeCollection(out, row)
	}
	var matches int
	for _, v := range xs {
		if v.value == a.value {
			matches++
		}
	}
	fmt.Fprint(out, matches, " 0 2 1 ")
}
