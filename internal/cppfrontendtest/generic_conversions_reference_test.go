package cppfrontendtest

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func handwrittenGenericIntegerConversions[T fixedInteger](out *strings.Builder, raw uint64) {
	a := T(raw)
	for _, v := range []collectionValue{collectionToken(int8(a)), collectionToken(int16(a)), collectionToken(int32(a)), collectionToken(int64(a)), collectionToken(uint8(a)), collectionToken(uint16(a)), collectionToken(uint32(a)), collectionToken(uint64(a))} {
		fmt.Fprint(out, v.token, " ")
	}
	fmt.Fprint(out, float32Bits(float32(a)), " ", float64Bits(float64(a)), " ")
}

func handwrittenGenericChecked(out *strings.Builder, value float64, width int, signed bool) {
	ok, integer := handwrittenFloatingInteger(value, width, signed)
	var token uint64
	if signed {
		v, err := strconv.ParseInt(integer, 10, 64)
		if err != nil {
			panic(err)
		}
		token = uint64(v)
	} else {
		v, err := strconv.ParseUint(integer, 10, 64)
		if err != nil {
			panic(err)
		}
		token = v
	}
	fallback := uint64(77)
	if ok {
		fallback = token
	}
	fmt.Fprint(out, token, " ", fallback, " ", 1, " ", token, " ", fallback, " ", 1, " ", token, " ", boolDigit(ok), " ")
}

func handwrittenGenericConversions(row floatingClassificationInput) string {
	var out strings.Builder
	for _, value := range []float64{float64(math.Float32frombits(row.narrow)), math.Float64frombits(row.wide)} {
		for _, signed := range []bool{true, false} {
			for _, width := range []int{8, 16, 32, 64} {
				handwrittenGenericChecked(&out, value, width, signed)
			}
		}
	}
	handwrittenGenericIntegerConversions[int8](&out, row.wide)
	handwrittenGenericIntegerConversions[int16](&out, row.wide)
	handwrittenGenericIntegerConversions[int32](&out, row.wide)
	handwrittenGenericIntegerConversions[int64](&out, row.wide)
	handwrittenGenericIntegerConversions[uint8](&out, row.wide)
	handwrittenGenericIntegerConversions[uint16](&out, row.wide)
	handwrittenGenericIntegerConversions[uint32](&out, row.wide)
	handwrittenGenericIntegerConversions[uint64](&out, row.wide)
	narrow, wide := math.Float32frombits(row.narrow), math.Float64frombits(row.wide)
	fmt.Fprint(&out, float32Bits(narrow), " ", float64Bits(float64(narrow)), " ", float32Bits(float32(wide)), " ", float64Bits(wide), " ", 42, "\n")
	return out.String()
}
