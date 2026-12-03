package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32)              { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32  { record(tag, 1); return value }
func makeArray(seed uint32) [2]uint32 { return [2]uint32{probe(1, seed), probe(2, seed+1)} }
func consume(a [2]uint32, v uint32)   { record(a[0], v) }
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		a := makeArray(seed)
		record(a[0], a[1])
	case 1:
		record(makeArray(seed)[probe(3, seed&1)], probe(4, seed))
	case 2:
		a := makeArray(seed)
		a[probe(3, seed&1)] = probe(4, seed)
		record(a[0], a[1])
	case 3:
		consume(makeArray(seed), probe(3, seed))
	case 4:
		_ = len(makeArray(seed))
	case 5:
		if makeArray(seed) == makeArray(seed) {
			record(7, 8)
		}
	}
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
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
