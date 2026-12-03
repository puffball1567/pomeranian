package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32)             { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32 { record(tag, 1); return value }
func makeArray(seed uint32) [2][3]uint32 {
	record(1, 1)
	return [2][3]uint32{{seed, seed + 1, seed + 2}, {seed + 3, seed + 4, seed + 5}}
}
func change(a [2][3]uint32, bias uint32) [2][3]uint32 {
	record(2, 1)
	a[0][1] += bias
	a[1][2] ^= bias
	return a
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		a := makeArray(seed)
		b := change(a, probe(3, seed))
		record(a[0][1], b[0][1])
		record(a[1][2], b[1][2])
	case 1:
		record(makeArray(seed)[probe(3, seed&1)][probe(4, seed%3)], probe(5, seed))
	case 2:
		a := makeArray(seed)
		a[probe(3, seed&1)][probe(4, seed%3)] = probe(5, seed)
		record(a[0][0], a[1][2])
	case 3:
		a := makeArray(seed)
		a[probe(3, seed&1)][probe(4, seed%3)] += probe(5, seed)
		record(a[0][0], a[1][2])
	case 4:
		a := makeArray(seed)
		a[probe(3, 1)] = change(a, probe(5, seed))[0]
		record(a[0][1], a[1][1])
	case 5:
		if makeArray(seed) == makeArray(seed) {
			record(7, 8)
		}
	}
	return state
}
func report(value uint32) { fmt.Println(value, trace, count) }
func main() {
	report(evaluate(7, 2))
	in := bufio.NewReader(os.Stdin)
	for {
		var seed, mode uint32
		if _, err := fmt.Fscan(in, &seed, &mode); err != nil {
			return
		}
		report(evaluate(seed, mode))
	}
}
