package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

func nativeScalarVectors() (string, string) {
	var input, want strings.Builder
	for _, c := range taskDataInputs() {
		fmt.Fprintln(&input, c.x, c.y, c.a, c.b)
		input32 := math.Float32frombits(c.a)
		input64 := math.Float64frombits(c.x)
		cell32, cell64 := input32, input64
		first32, first64 := cell32, cell64
		input32, input64 = math.Float32frombits(c.b), math.Float64frombits(c.y)
		retained32, retained64 := cell32, cell64
		cell32, cell64 = input32, input64
		input32, input64 = 0, 0
		saved32, saved64 := cell32, cell64
		old32, old64 := cell32, cell64
		cell32, cell64 = math.Float32frombits(c.a), math.Float64frombits(c.x)
		echo32 := func(v float32) float32 { return v }
		echo64 := func(v float64) float64 { return v }
		flag := uint64(0)
		if c.x&1 != 0 {
			flag = 1
		}
		row := []uint64{1, 1, 1, uint64(math.Float32bits(first32)), math.Float64bits(first64), uint64(math.Float32bits(retained32)), math.Float64bits(retained64), uint64(math.Float32bits(saved32)), math.Float64bits(saved64), uint64(math.Float32bits(old32)), uint64(math.Float32bits(cell32)), math.Float64bits(old64), math.Float64bits(cell64), uint64(int8(c.x)), uint64(int16(c.x)), uint64(int32(c.x)), uint64(int64(c.x)), uint64(uint8(c.x)), uint64(uint16(c.x)), uint64(uint32(c.x)), c.x, flag, uint64(math.Float32bits(echo32(math.Float32frombits(c.a)))), math.Float64bits(echo64(math.Float64frombits(c.y))), 0, 3, 3}
		if len(row) != 27 {
			panic("native scalar observation count")
		}
		for _, v := range row {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
