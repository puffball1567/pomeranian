package main

import (
	"bufio"
	"fmt"
	"os"
)

// Handwritten Go equivalent of the independently compiled C++ overloads.
func main() {
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintln(w, uint32(7)^uint32(42))
	for {
		var kind string
		var a, b uint64
		if _, err := fmt.Fscan(r, &kind, &a, &b); err != nil {
			return
		}
		var result uint64
		switch kind {
		case "bool":
			if (a != 0) != (b != 0) {
				result = 1
			}
		case "i8":
			result = uint64(int8(a) ^ int8(b))
		case "i16":
			result = uint64(int16(a) ^ int16(b))
		case "i32":
			result = uint64(int32(a) ^ int32(b))
		case "i64":
			result = uint64(int64(a) ^ int64(b))
		case "u8":
			result = uint64(uint8(a) ^ uint8(b))
		case "u16":
			result = uint64(uint16(a) ^ uint16(b))
		case "u32":
			result = uint64(uint32(a) ^ uint32(b))
		case "u64":
			result = a ^ b
		default:
			panic("invalid fixture selector")
		}
		fmt.Fprintln(w, result)
	}
}
