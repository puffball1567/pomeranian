package cppfrontendtest

import (
	"fmt"
	"strings"
)

// The explicit first Go argument fixes the prefix; Go infers the value type.
func handwrittenPartialPick[P, V any](head P, value V) V      { return value }
func handwrittenPartialCopy[P, V any](head P, values []V) []V { return append([]V(nil), values...) }

func partialTypesExpected(out *strings.Builder, f collectionFixture, x, y uint64) {
	a, b := f.values(x)[0], f.values(y)[0]
	xs := []collectionValue{a, b, a}
	for i := 0; i < 6; i++ {
		writeCollection(out, handwrittenPartialCopy[int8](7, xs))
	}
	for _, v := range []collectionValue{a, b, a, b, a, b, a, b} {
		fmt.Fprint(out, handwrittenPartialPick[int8](7, v).token, " ")
	}
	out.WriteString("255 0 ")
}

func handwrittenPartialPrefix[A, B, C any](first A, second B, value C) C { return value }
