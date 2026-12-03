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
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		record(min(probe(1, seed), probe(2, 7)), seed)
	case 1:
		record(max(probe(3, seed), probe(4, 9)), seed)
	case 2:
		record(max(min(probe(1, seed), probe(2, 7)), max(probe(3, seed), probe(4, 9))), seed)
	case 3:
		record(callback(min(probe(1, seed), probe(2, 7)), max(probe(3, seed), probe(4, 9))), seed)
	case 4:
		record(min(callback(probe(1, seed), probe(2, 7)), probe(5, seed)), seed)
	case 5:
		record(min(probe(1, seed), probe(2, 7))+max(probe(3, seed), probe(4, 9)), seed)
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
