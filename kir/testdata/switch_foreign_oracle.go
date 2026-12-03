package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32) {
	state = (state*33 + a) ^ b
	trace = (trace*17+a)*17 + b
	count++
}

func probe(tag, value uint32) uint32 {
	record(tag, 1)
	return value
}

func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		switch probe(1, seed&3) {
		default:
			record(20, 1)
			fallthrough
		case probe(2, 0), probe(3, 1):
			record(30, 1)
			fallthrough
		case probe(4, 2):
			record(40, 1)
		}
	case 1:
		switch probe(1, seed) {
		case probe(2, seed), probe(3, seed):
			record(30, 1)
		default:
			record(40, 1)
		}
	case 2:
		switch probe(1, seed) {
		}
	case 3:
		switch probe(1, seed) {
		default:
			record(40, 1)
		}
	case 4:
		for i := uint32(1); i <= 4; i++ {
			switch probe(1, i) {
			case probe(2, 1):
				continue
			case probe(3, 2):
				break
			default:
				record(40, 1)
			}
			record(50, 1)
		}
	case 5:
		record(probe(1, 7), probe(2, 8))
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
