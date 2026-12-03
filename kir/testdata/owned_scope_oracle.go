// Independent handwritten Go, not an interpretation of KIR.
package main

import (
	"bufio"
	"fmt"
	"os"
)

func scoped[T any](input, other T, branch bool) T {
	x := &input
	first := input
	{
		scratch := new(T)
		*scratch = other
		first = *scratch
	}
	{
		scratch := new(T)
		*scratch = first
		if branch {
			return *scratch
		}
	}
	return *x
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
			if scoped(a != 0, b != 0, c != 0) {
				result = 1
			}
		case "i8":
			result = uint64(scoped(int8(a), int8(b), c != 0))
		case "i16":
			result = uint64(scoped(int16(a), int16(b), c != 0))
		case "i32":
			result = uint64(scoped(int32(a), int32(b), c != 0))
		case "i64":
			result = uint64(scoped(int64(a), int64(b), c != 0))
		case "u8":
			result = uint64(scoped(uint8(a), uint8(b), c != 0))
		case "u16":
			result = uint64(scoped(uint16(a), uint16(b), c != 0))
		case "u32":
			result = uint64(scoped(uint32(a), uint32(b), c != 0))
		case "u64":
			result = scoped(a, b, c != 0)
		default:
			panic("unknown input kind")
		}
		fmt.Println(result)
	}
}
