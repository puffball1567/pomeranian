package cppfrontendtest

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

func handwrittenGenericExtrema[T testNumeric](a, b T) []collectionValue {
	var values []collectionValue
	for _, v := range []T{min(a), max(a), min(a, b), max(a, b), min(b, a), max(b, a), min(a, b, a), max(a, b, a)} {
		values = append(values, numericConstraintToken(v))
	}
	return values
}

func writeGenericIntegerBuiltins[T fixedInteger](out *strings.Builder, a, b T) {
	group := handwrittenGenericExtrema(a, b)
	values := append(append([]collectionValue{}, group...), collectionToken(a))
	values = append(values, group...)
	values = append(values, group...)
	writeCollection(out, values)
}

func writeGenericBitCounts(out *strings.Builder, a, b uint64, width int) {
	pop := func(x uint64) int { return bits.OnesCount64(x) }
	leading := func(x uint64) int { return bits.LeadingZeros64(x) - (64 - width) }
	trailing := func(x uint64) int {
		if x == 0 {
			return width
		}
		return bits.TrailingZeros64(x)
	}
	for _, v := range []int{pop(a), leading(a), trailing(a), pop(b), leading(b), trailing(b), pop(a ^ b), leading(a | b), trailing(a & b), pop(a)} {
		fmt.Fprint(out, v, " ")
	}
}

func writeGenericFloatingBuiltins[T float32 | float64](out *strings.Builder, a, b T) {
	group := handwrittenGenericExtrema(a, b)
	values := append(append([]collectionValue{}, group...), numericConstraintToken(a))
	values = append(values, group...)
	abs := func(x T) T { return T(math.Abs(float64(x))) }
	floor := func(x T) T { return T(math.Floor(float64(x))) }
	ceil := func(x T) T { return T(math.Ceil(float64(x))) }
	trunc := func(x T) T { return T(math.Trunc(float64(x))) }
	round := func(x T) T { return T(math.Round(float64(x))) }
	for _, v := range []T{abs(a), floor(a), ceil(a), trunc(a), round(a), min(abs(a), abs(b)), max(floor(a), ceil(b)), round(min(a, b)), abs(max(a, b)), round(a)} {
		values = append(values, numericConstraintToken(v))
	}
	writeCollection(out, values)
	x := float64(a)
	for _, flag := range []bool{!math.IsNaN(x) && !math.IsInf(x, 0), math.IsNaN(x), math.IsInf(x, 0), math.Signbit(x)} {
		fmt.Fprint(out, collectionToken(flag).token, " ")
	}
}

func genericBuiltinExpected(out *strings.Builder, row floatingMathInput) {
	a, b := row.a, row.b
	writeGenericIntegerBuiltins(out, int8(a), int8(b))
	writeGenericIntegerBuiltins(out, int16(a), int16(b))
	writeGenericIntegerBuiltins(out, int32(a), int32(b))
	writeGenericIntegerBuiltins(out, int64(a), int64(b))
	writeGenericIntegerBuiltins(out, uint8(a), uint8(b))
	writeGenericBitCounts(out, uint64(uint8(a)), uint64(uint8(b)), 8)
	writeGenericIntegerBuiltins(out, uint16(a), uint16(b))
	writeGenericBitCounts(out, uint64(uint16(a)), uint64(uint16(b)), 16)
	writeGenericIntegerBuiltins(out, uint32(a), uint32(b))
	writeGenericBitCounts(out, uint64(uint32(a)), uint64(uint32(b)), 32)
	writeGenericIntegerBuiltins(out, a, b)
	writeGenericBitCounts(out, a, b, 64)
	writeGenericFloatingBuiltins(out, math.Float32frombits(row.c), math.Float32frombits(row.d))
	writeGenericFloatingBuiltins(out, math.Float64frombits(a), math.Float64frombits(b))
	fmt.Fprintln(out, 42)
}
