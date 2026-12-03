package main

import (
	"bufio"
	"fmt"
	"os"
)

// Independent logical oracle; Go GC timing is not a C++ destruction oracle.
func observe[T any](x *T) { _ = *x; return }
func dispose[T any](x *T, early bool) {
	taken := x
	_ = taken
	if early {
		return
	}
}
func local[T any](input T, early bool) {
	scratch := new(T)
	*scratch = input
	if early {
		return
	}
}
func scenario[T any](input, other T, early bool) T {
	x := new(T)
	*x = input
	observe(x)
	dispose(x, early)
	local(input, early)
	y := new(T)
	*y = other
	return *y
}
func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		var kind string
		var a, b, c uint64
		if _, err := fmt.Fscan(in, &kind, &a, &b, &c); err != nil {
			return
		}
		var result uint64
		switch kind {
		case "bool":
			if scenario(a != 0, b != 0, c != 0) {
				result = 1
			}
		case "i8":
			result = uint64(scenario(int8(a), int8(b), c != 0))
		case "i16":
			result = uint64(scenario(int16(a), int16(b), c != 0))
		case "i32":
			result = uint64(scenario(int32(a), int32(b), c != 0))
		case "i64":
			result = uint64(scenario(int64(a), int64(b), c != 0))
		case "u8":
			result = uint64(scenario(uint8(a), uint8(b), c != 0))
		case "u16":
			result = uint64(scenario(uint16(a), uint16(b), c != 0))
		case "u32":
			result = uint64(scenario(uint32(a), uint32(b), c != 0))
		case "u64":
			result = scenario(a, b, c != 0)
		default:
			panic("unknown input kind")
		}
		fmt.Println(result)
	}
}
