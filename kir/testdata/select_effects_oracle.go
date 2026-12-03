package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32)             { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32 { record(tag, 1); return value }
func callback(a, b uint32) uint32    { probe(4, a); return a ^ b }
func choice(seed uint32) uint32 {
	if probe(1, seed)&1 == 0 {
		return probe(2, seed)
	}
	return probe(3, 7)
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		record(choice(seed), seed)
	case 1:
		record(callback(choice(seed), probe(5, seed)), seed)
	case 2:
		record(choice(seed)+probe(6, seed), seed)
	case 3:
		var v uint32
		if probe(1, seed)&1 == 0 {
			v = probe(8, seed)
		} else {
			v = probe(9, seed)
		}
		record(v, seed)
	}
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
func main() {
	report(evaluate(7, 2))
	in := bufio.NewReader(os.Stdin)
	for {
		var s, m uint32
		if _, err := fmt.Fscan(in, &s, &m); err != nil {
			return
		}
		report(evaluate(s, m))
	}
}
