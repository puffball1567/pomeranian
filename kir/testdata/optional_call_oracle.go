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
func maybe(value uint32) func(uint32, uint32) uint32 {
	probe(1, 0)
	if value&1 == 0 {
		return nil
	}
	return callback
}
func evaluate(seed uint32) uint32 {
	state, trace, count = seed, 0, 0
	f := maybe(seed)
	if f != nil {
		f(probe(2, seed), probe(3, 7))
	}
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
func main() {
	report(evaluate(7))
	in := bufio.NewReader(os.Stdin)
	for {
		var s, m uint32
		if _, err := fmt.Fscan(in, &s, &m); err != nil {
			return
		}
		report(evaluate(s))
	}
}
