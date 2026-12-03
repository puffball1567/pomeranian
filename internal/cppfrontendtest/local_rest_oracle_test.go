package cppfrontendtest

import "strings"

// Independent Go slices model defaults explicitly and clone every owning pack.
func localRestExpected(w *strings.Builder, f collectionFixture, x, y uint64) {
	a, b := f.values(x)[0], f.values(y)[0]
	original := []collectionValue{a, b, a}
	clone := func(xs ...collectionValue) []collectionValue { return append([]collectionValue(nil), xs...) }
	captured := func(copy collectionValue, tail ...collectionValue) []collectionValue {
		return append([]collectionValue{a, copy}, tail...)
	}
	defaultHead := func(value collectionValue, tail ...collectionValue) []collectionValue {
		return append([]collectionValue{value}, tail...)
	}
	both := func(head collectionValue, tail ...collectionValue) []collectionValue {
		return append(append(clone(original...), head), tail...)
	}
	changed := clone(original...)
	changed[0] = b
	changed = append(changed, b)
	for _, v := range [][]collectionValue{original, clone(a, b), captured(a), captured(b, original...), defaultHead(a), defaultHead(b, original...), {a, a, b}, both(a), both(b, original...), captured(b, original...), captured(a), changed} {
		writeCollection(w, v)
	}
	w.WriteString("0 2 3 ")
}
