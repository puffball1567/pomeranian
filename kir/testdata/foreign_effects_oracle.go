package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, calls uint32

func step(tag uint32) uint32 {
	state = state*1664525 + 1013904223 + tag
	trace = trace*33 + tag
	calls++
	return state
}
func predicate(tag uint32) bool  { return step(tag)&1 != 0 }
func combine(a, b uint32) uint32 { return a*33 ^ b }
func helper(tag uint32) uint32   { return step(tag) }
func recursive(depth uint32) uint32 {
	if depth == 0 {
		return helper(9)
	}
	return combine(helper(depth), recursive(depth-1))
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, calls = seed, 0, 0
	switch mode {
	case 0:
		return combine(step(1), step(2))
	case 1:
		return step(3) - step(4)
	case 2:
		if step(1) < step(2) {
			return 1
		}
		return 0
	case 3:
		if predicate(1) && predicate(2) {
			return 1
		}
		return 0
	case 4:
		if predicate(1) || predicate(2) {
			return 1
		}
		return 0
	case 5:
		return combine(combine(step(1), step(2)), step(3))
	case 6:
		return combine(helper(4), helper(5))
	case 7:
		return combine(recursive(2), recursive(3))
	case 8:
		var i, sum uint32
		for i < 6 && step(1)&7 < 3 {
			i++
			if i == 2 {
				continue
			}
			sum += step(7)
		}
		return sum
	case 9:
		x := step(1) + step(2)
		x = combine(x, step(x))
		return x
	case 10:
		_ = combine(step(1), step(2))
		return state
	case 11:
		return uint32(uint8(step(1) - step(2)))
	case 12:
		if false && predicate(1) {
			return 1
		}
		return 0
	case 13:
		if true || predicate(1) {
			return 1
		}
		return 0
	case 14:
		return -step(1)
	case 15:
		return step(1) << (step(2) & 31)
	default:
		panic("invalid mode")
	}
}
func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	value := evaluate(1, 0)
	fmt.Fprintln(w, value, state, trace, calls)
	for {
		var seed, mode uint32
		if _, err := fmt.Fscan(r, &seed, &mode); err != nil {
			return
		}
		value := evaluate(seed, mode)
		fmt.Fprintln(w, value, state, trace, calls)
	}
}
