package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

func handwrittenNumericTargetRow[T fixedInteger](a T) []collectionValue {
	return []collectionValue{collectionToken(int8(a)), collectionToken(int16(a)), collectionToken(int32(a)), collectionToken(int64(a)), collectionToken(uint8(a)), collectionToken(uint16(a)), collectionToken(uint32(a)), collectionToken(uint64(a)), numericConstraintToken(float32(a)), numericConstraintToken(float64(a))}
}

func numericTargetExpected(row floatingClassificationInput) string {
	var out strings.Builder
	integers := [][]collectionValue{
		handwrittenNumericTargetRow(int8(row.wide)), handwrittenNumericTargetRow(int16(row.wide)), handwrittenNumericTargetRow(int32(row.wide)), handwrittenNumericTargetRow(int64(row.wide)),
		handwrittenNumericTargetRow(uint8(row.wide)), handwrittenNumericTargetRow(uint16(row.wide)), handwrittenNumericTargetRow(uint32(row.wide)), handwrittenNumericTargetRow(row.wide),
	}
	narrow, wide := math.Float32frombits(row.narrow), math.Float64frombits(row.wide)
	floats := [][]collectionValue{{numericConstraintToken(narrow), numericConstraintToken(float64(narrow))}, {numericConstraintToken(float32(wide)), numericConstraintToken(wide)}}
	for to := 8; to < 10; to++ {
		for from := 0; from < 8; from++ {
			fmt.Fprint(&out, integers[from][to].token, " ")
		}
		for from := 0; from < 2; from++ {
			fmt.Fprint(&out, floats[from][to-8].token, " ")
		}
	}
	for to := 0; to < 10; to++ {
		for from := 0; from < 8; from++ {
			fmt.Fprint(&out, integers[from][to].token, " ")
		}
	}
	for i := 0; i < 8; i++ {
		fmt.Fprint(&out, integers[i][i].token, " ", 1, " ")
	}
	fmt.Fprint(&out, numericConstraintToken(narrow).token, " ", float32Bits(1), " ", numericConstraintToken(wide).token, " ", float64Bits(1), " ")
	fmt.Fprint(&out, numericConstraintToken(float32(narrow+1)).token, " ", float32Bits(1), " ", numericConstraintToken(float32(float64(narrow))).token, " ")
	fmt.Fprint(&out, numericConstraintToken(wide+1).token, " ", float64Bits(1), " ", numericConstraintToken(wide).token, " ", 42, "\n")
	return out.String()
}
