package cppfrontendtest

import (
	"fmt"
	"strings"
)

// Compute expected values directly with Go slices and typed scalar equality.
func moduleArrowExpected(w *strings.Builder, f collectionFixture, x, y uint64, flag bool) {
	a, b := f.values(x)[0], f.values(y)[0]
	original := []collectionValue{a, b, a}
	copied := append([]collectionValue(nil), original...)
	copied[0] = b
	selected := []collectionValue{}
	for _, v := range original {
		if v.value == a.value {
			selected = append(selected, v)
		}
	}
	for _, row := range [][]collectionValue{original, copied, selected, nil} {
		writeCollection(w, row)
	}
	choice := b
	if flag {
		choice = a
	}
	for _, v := range []collectionValue{a, b, a, b, a, b, a, choice, b, a, a, a} {
		fmt.Fprint(w, v.token, " ")
	}
	fmt.Fprint(w, boolDigit(a.value == a.value), " ")
}
