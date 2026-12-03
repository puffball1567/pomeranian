package cppfrontendtest

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
)

type numericWorkerInput struct {
	wide        uint64
	narrow      uint32
	left, right uint64
}

func numericWorkerInputs() []numericWorkerInput {
	floats := floatingIntegerInputs()
	integers := integerSafeWideInputs()
	rng := rand.New(rand.NewSource(671902))
	var out []numericWorkerInput
	for i, f := range floats {
		pair := integers[i%len(integers)]
		if i >= len(floats)/2 {
			pair = [2]uint64{rng.Uint64(), rng.Uint64()}
		}
		out = append(out, numericWorkerInput{f.wide, f.narrow, pair[0], pair[1]})
	}
	// Explicit full-width divisors, overflows and alignment limits supplement the
	// randomized rows independently of the floating corpus ordering.
	for _, bits := range []uint{8, 16, 32, 64} {
		high := uint64(1) << (bits - 1)
		max := ^uint64(0)
		if bits < 64 {
			max = uint64(1)<<bits - 1
		}
		for _, p := range [][2]uint64{{high, ^uint64(0)}, {high, 0}, {max, 1}, {max, max}, {max, 2}, {max, 3}, {high, high}, {0, 0}, {0, 1}} {
			out = append(out, numericWorkerInput{math.Float64bits(float64(p[0])), math.Float32bits(float32(p[0])), p[0], p[1]})
		}
	}
	return out
}
func numericWorkerChecked(x, y uint64, bits uint, signed bool) []string {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	limit := new(big.Int).Set(mod)
	low := new(big.Int)
	if signed {
		limit.Rsh(limit, 1)
		low.Neg(limit)
	}
	high := new(big.Int).Sub(limit, big.NewInt(1))
	decode := func(v uint64) *big.Int {
		r := new(big.Int).Mod(new(big.Int).SetUint64(v), mod)
		if signed && r.Cmp(limit) >= 0 {
			r.Sub(r, mod)
		}
		return r
	}
	a, b := decode(x), decode(y)
	var out []string
	for _, op := range []string{"+", "-", "*"} {
		r := new(big.Int)
		switch op {
		case "+":
			r.Add(a, b)
		case "-":
			r.Sub(a, b)
		case "*":
			r.Mul(a, b)
		}
		flag := "0"
		if r.Cmp(low) < 0 || r.Cmp(high) > 0 {
			flag = "1"
		}
		r.Mod(r, mod)
		if signed && r.Cmp(limit) >= 0 {
			r.Sub(r, mod)
		}
		token := r.Uint64()
		if signed {
			token = uint64(r.Int64())
		}
		out = append(out, flag, strconv.FormatUint(token, 10))
	}
	return out
}
func numericWorkerExpected(c numericWorkerInput) []string {
	var out []string
	for width, value := range []float64{math.Float64frombits(c.wide), float64(math.Float32frombits(c.narrow))} {
		values := []float64{math.Abs(value), math.Floor(value), math.Ceil(value), math.Trunc(value), math.Round(value)}
		for _, v := range values {
			bits := floatingMathBits64(v)
			if width == 1 {
				bits = uint64(floatingMathBits32(float32(v)))
			}
			out = append(out, strconv.FormatUint(bits, 10))
		}
		for i := range collectionFixtures()[:8] {
			ok, v := handwrittenFloatingInteger(value, []int{8, 16, 32, 64}[i%4], i < 4)
			flag := "0"
			if ok {
				flag = "1"
			}
			n, valid := new(big.Int).SetString(v, 10)
			if !valid {
				panic(v)
			}
			out = append(out, flag, strconv.FormatUint(n.Mod(n, new(big.Int).Lsh(big.NewInt(1), 64)).Uint64(), 10))
		}
	}
	for index := range collectionFixtures()[:8] {
		bits := []uint{8, 16, 32, 64}[index%4]
		signed := index < 4
		out = append(out, numericWorkerChecked(c.left, c.right, bits, signed)...)
		out = append(out, integerSafeExpected(c.left, c.right, bits, signed)...)
		for to := range collectionFixtures()[:8] {
			r := integerConversionExpected(c.left, index, to)
			out = append(out, r[:3]...)
		}
		out = append(out, integerNumberTheoryExpected(c.left, c.right, bits, signed)...)
		if !signed {
			out = append(out, integerAlignmentExpected(c.left, c.right, bits)...)
		}
	}
	if len(out) != numericWorkerFields {
		panic(fmt.Sprint("numeric oracle size ", len(out)))
	}
	return append(out, "1", fmt.Sprint(numericWorkerFields), "1", "1")
}

// Actual Go goroutines and typed buffered channels publish complete numeric
// results. Exact big integer/rational helpers avoid undefined machine casts or
// copying native overflow guards into the reference implementation.
func numericWorkerVectors(library bool) (string, string) {
	var input, want strings.Builder
	for _, c := range numericWorkerInputs() {
		fmt.Fprintln(&input, c.wide, c.narrow, c.left, c.right)
		results := make(chan []string, 1)
		go func(c numericWorkerInput) { results <- numericWorkerExpected(c); close(results) }(c)
		for _, v := range <-results {
			fmt.Fprint(&want, v, " ")
		}
		if library {
			fmt.Fprintln(&want, numericWorkerFields)
		} else {
			fmt.Fprintln(&want, 0)
		}
	}
	return input.String(), want.String()
}
