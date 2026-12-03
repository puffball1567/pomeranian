package cppfrontendtest

import "strings"

// Go slices explicitly copy fixed-array elements into independently owned packs.
func fixedRestExpected(w *strings.Builder, f collectionFixture, x, y uint64) {
	a, b := f.values(x)[0], f.values(y)[0]
	fixed := [3]collectionValue{a, b, a}
	empty := [0]collectionValue{}
	gather := func(values ...collectionValue) []collectionValue { return append([]collectionValue(nil), values...) }
	dynamic := []collectionValue{b, a}
	mixed := gather(fixed[:]...)
	mixed = append(mixed, dynamic...)
	mixed = append(mixed, b)
	changed := gather(fixed[:]...)
	changed[0] = b
	for _, v := range [][]collectionValue{gather(fixed[:]...), gather(empty[:]...), gather(fixed[:]...), mixed, gather(fixed[:]...), gather(fixed[:]...), gather(fixed[:]...), gather(fixed[:]...), gather(fixed[:]...), gather(empty[:]...), gather(fixed[:]...), changed, gather(fixed[:]...)} {
		writeCollection(w, v)
	}
	w.WriteString("3 0 ")
}
