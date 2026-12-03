package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

func handwrittenGenericSteps[T testNumeric](a T) []T {
	x := a
	x++
	p := x
	x++
	q := x
	x--
	r := x
	x--
	s := x
	y := a
	y--
	d := y
	y--
	e := y
	y++
	f := y
	y++
	g := y
	xs := [2]T{a, a}
	xs[0]++
	xs[0]++
	xs[1]--
	xs[1]--
	grid := [2][2]T{{a, a}, {a, a}}
	grid[0][1]++
	grid[1][0]--
	type cell struct {
		values [2]T
		n      T
	}
	state := struct {
		cell cell
		tail T
	}{cell{[2]T{a, a}, a}, a}
	state.cell.n++
	state.tail--
	state.cell.values[0]++
	state.cell.values[1]--
	before := state
	state.cell.values[0]++
	state.cell.n--
	rows := [2]struct{ value T }{{a}, {a}}
	rows[0].value++
	rows[1].value--
	return []T{p, q, r, s, d, e, f, g, xs[0], xs[1], grid[0][1], grid[1][0], state.cell.n, state.tail, state.cell.values[0], state.cell.values[1], before.cell.n, before.cell.values[0], before.cell.values[1], rows[0].value, rows[1].value, a}
}

func handwrittenGenericStepLoops[T testNumeric](a T) []T {
	forward, count := a, 0
	for ; count < 3; forward++ {
		count++
		if count == 1 {
			continue
		}
	}
	backward := a
	count = 0
	for ; count < 3; backward-- {
		count++
		if count == 2 {
			continue
		}
	}
	xs := [2]T{a, a}
	for i := 0; i < 3; xs[0]++ {
		i++
		if i == 1 {
			continue
		}
	}
	for i := 0; i < 3; xs[1]-- {
		i++
		if i == 2 {
			continue
		}
	}
	state := struct{ value T }{a}
	for i := 0; i < 3; state.value++ {
		i++
		if i == 1 {
			continue
		}
	}
	saved := state.value
	for i := 0; i < 3; state.value-- {
		i++
		if i == 2 {
			break
		}
	}
	return []T{forward, backward, xs[0], xs[1], saved, state.value}
}

func handwrittenSpecificSteps[T testNumeric](a T) []T {
	x := a
	x++
	before := x
	x--
	xs := [1]T{a}
	xs[0]--
	xs[0]++
	return []T{before, x, xs[0], a}
}

func genericStepExpectedType[T testNumeric](out *strings.Builder, a T, integer bool) {
	common := handwrittenGenericSteps(a)
	values := append(common, handwrittenGenericStepLoops(a)...)
	values = append(values, handwrittenSpecificSteps(a)...)
	if integer {
		values = append(values, handwrittenSpecificSteps(a)...)
	}
	// A contextual callback observes a separate invocation with the same input.
	copied := handwrittenGenericSteps(a)
	values = append(values, copied[0], copied[3], a)
	for _, v := range values {
		fmt.Fprint(out, numericConstraintToken(v).token, " ")
	}
}

func genericStepExpected(row floatingClassificationInput) string {
	var out strings.Builder
	genericStepExpectedType(&out, int8(row.wide), true)
	genericStepExpectedType(&out, int16(row.wide), true)
	genericStepExpectedType(&out, int32(row.wide), true)
	genericStepExpectedType(&out, int64(row.wide), true)
	genericStepExpectedType(&out, uint8(row.wide), true)
	genericStepExpectedType(&out, uint16(row.wide), true)
	genericStepExpectedType(&out, uint32(row.wide), true)
	genericStepExpectedType(&out, row.wide, true)
	genericStepExpectedType(&out, math.Float32frombits(row.narrow), false)
	genericStepExpectedType(&out, math.Float64frombits(row.wide), false)
	out.WriteString("42\n")
	return out.String()
}
