package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

type floatingConcurrencyInput struct {
	wide, other     uint64
	narrow, other32 uint32
	n               int64
	flag            bool
}

func floatingConcurrencyInputs() []floatingConcurrencyInput {
	v := floatingClassificationInputs()[:80]
	var out []floatingConcurrencyInput
	for i, p := range v {
		out = append(out, floatingConcurrencyInput{p.wide, ^p.wide, p.narrow, ^p.narrow, int64(i) - 48, i%2 == 0})
	}
	for i := uint64(1); i <= 16; i++ {
		out = append(out, floatingConcurrencyInput{0x7ff0000000000000 | i, 0xfff8000000000000 | i<<8, 0x7f800000 | uint32(i), 0xffc00000 | uint32(i)<<4, int64(i), i%2 == 0})
	}
	return out
}

// A completed publication channel makes repeated joins independent of scheduling.
type floatingFuture[T any] struct {
	done  chan struct{}
	value T
}

func floatingStart[A, T any](work func(A) T, arg A) *floatingFuture[T] {
	f := &floatingFuture[T]{done: make(chan struct{})}
	go func() { f.value = work(arg); close(f.done) }()
	return f
}
func floatingJoin[T any](f *floatingFuture[T]) T {
	if f == nil {
		var zero T
		return zero
	}
	<-f.done
	return f.value
}
func floatingConcurrencyModel[T any, B ~uint32 | ~uint64](a, b T, ab B, n int64, flag bool, from func(B) T, bits func(T) B, numeric func(int64) T, neighbor func(int64) T, classify func(T) uint64) []uint64 {
	identity := func(v T) T { return v }
	input := a
	job := floatingStart(identity, input)
	alias := job
	input = b
	first := floatingJoin(job)
	job = nil
	repeat := floatingJoin(alias)
	replacement := floatingStart(identity, b)
	isolated := floatingJoin(alias)
	replaced := floatingJoin(replacement)
	selected := replacement
	if flag {
		selected = alias
	}
	encoded := floatingJoin(floatingStart(from, ab))
	decoded := floatingJoin(floatingStart(bits, a))
	number := floatingJoin(floatingStart(numeric, n))
	near := floatingJoin(floatingStart(neighbor, n))
	classified := floatingJoin(floatingStart(classify, a))
	var empty *floatingFuture[T]
	zero := floatingJoin(empty)
	out := []uint64{uint64(bits(first)), uint64(bits(repeat)), uint64(bits(isolated)), uint64(bits(replaced)), uint64(bits(floatingJoin(selected))), uint64(bits(encoded)), uint64(decoded), uint64(bits(number)), uint64(bits(near)), classified, 0, uint64(bits(zero)), 31}
	if uint64(bits(input)) != uint64(bits(b)) || job != nil {
		panic("caller snapshot/handle model")
	}
	pipe := make(chan T, 1+(n%3+3)%3)
	retained := pipe
	receiver := floatingStart(func(c chan T) T { v := <-c; return v }, pipe)
	pipe <- a
	retained <- b
	pipe = nil
	close(retained)
	received := floatingJoin(receiver)
	receivedAgain := floatingJoin(receiver)
	remaining, ok := <-retained
	drained, more := <-retained
	if !ok || more || pipe != nil {
		panic("FIFO/drain model")
	}
	// The source's closed/nil checked operations return failure rather than
	// executing Go's blocking nil operations or panicking send-on-closed path.
	after := floatingJoin(floatingStart(func(c chan T) T { v := <-c; return v }, retained))
	return append(out, 1, 1, 1, 0, 0, 1, uint64(bits(received)), uint64(bits(receivedAgain)), 1, uint64(bits(remaining)), 0, uint64(bits(drained)), uint64(bits(zero)), 63, 1, uint64(bits(after)), 7)
}
func floatingConcurrencyOracle(c floatingConcurrencyInput) ([]uint64, []uint64) {
	classify := func(v float64) uint64 { return uint64(handwrittenFloatingClassification(v)) }
	wide := floatingConcurrencyModel(math.Float64frombits(c.wide), math.Float64frombits(c.other), c.wide, c.n, c.flag, math.Float64frombits, math.Float64bits,
		func(n int64) float64 { x := float64(n%31) / 4; return x*1.5 + 0.25 },
		func(n int64) float64 { x := float64(n%31) / 4; return math.Copysign(math.Nextafter(x, math.Inf(1)), x) }, classify)
	narrow := floatingConcurrencyModel(math.Float32frombits(c.narrow), math.Float32frombits(c.other32), c.narrow, c.n, c.flag, math.Float32frombits, math.Float32bits,
		func(n int64) float32 { x := float32(n%31) / 4; return x*1.5 + 0.25 },
		func(n int64) float32 {
			x := float32(n%31) / 4
			v := math.Nextafter32(x, float32(math.Inf(1)))
			return math.Float32frombits(math.Float32bits(v)&0x7fffffff | math.Float32bits(x)&0x80000000)
		},
		func(v float32) uint64 { return classify(float64(v)) })
	return wide, narrow
}
func floatingConcurrencyVectors(library bool) (string, string) {
	var input, want strings.Builder
	for _, c := range floatingConcurrencyInputs() {
		flag := 0
		if c.flag {
			flag = 1
		}
		fmt.Fprintln(&input, c.wide, c.other, c.narrow, c.other32, c.n, flag)
		a, b := floatingConcurrencyOracle(c)
		for _, row := range [][]uint64{a, b} {
			for _, v := range row {
				fmt.Fprint(&want, v, " ")
			}
		}
		if library {
			fmt.Fprintln(&want, c.wide, uint64(c.narrow))
		} else {
			fmt.Fprintln(&want, 0)
		}
	}
	return input.String(), want.String()
}
