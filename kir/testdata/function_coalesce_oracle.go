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
func maybe(tag, value uint32) func(uint32, uint32) uint32 {
	probe(tag, 0)
	if value&1 == 0 {
		return nil
	}
	return callback
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	f := maybe(1, seed)
	if mode == 0 {
		if f == nil {
			f = maybe(2, seed+1)
		}
	} else {
		if f == nil {
			f = maybe(2, seed)
		}
		if f == nil {
			f = callback
		}
	}
	record(f(seed, 7), seed)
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
