package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func reset(seed uint32)      { state = seed; trace = 0; count = 0 }
func record(a, b uint32)     { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func mark(tag uint32) uint32 { record(tag, 1); return state }
func worker(a, b uint32, early bool) {
	record(a, b)
	if early {
		return
	}
	record(b, a)
}
func countdown(n uint32) {
	if n == 0 {
		return
	}
	record(n, 9)
	countdown(n - 1)
}
func evaluate(seed, mode uint32) uint32 {
	reset(seed)
	switch mode {
	case 0:
		record(seed, 1)
	case 1:
		record(mark(1), mark(2))
	case 2:
		worker(mark(1), mark(2), true)
	case 3:
		worker(mark(1), mark(2), false)
	case 4:
		for i := uint32(0); i < 4; {
			i++
			record(i, seed)
			continue
		}
	case 5:
		countdown(seed & 3)
	case 6:
		mark(mark(1))
	case 7:
		worker(7, 8, true)
		worker(9, 10, false)
	}
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
func main() {
	report(evaluate(7, 2))
	in := bufio.NewReader(os.Stdin)
	for {
		var s, m uint32
		if _, e := fmt.Fscan(in, &s, &m); e != nil {
			return
		}
		report(evaluate(s, m))
	}
}
