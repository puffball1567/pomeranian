package main

func edit0(a [3]int8) [3]int8 { a[1] = a[0] + 1; return a }
func run0(x int64) int64 {
	a := [3]int8{int8(x), int8(x >> 8), int8(x >> 16)}
	b := a
	b[0] = 9
	c := edit0(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit1(a [3]uint8) [3]uint8 { a[1] = a[0] + 1; return a }
func run1(x int64) int64 {
	a := [3]uint8{uint8(x), uint8(x >> 8), uint8(x >> 16)}
	b := a
	b[0] = 9
	c := edit1(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit2(a [3]int16) [3]int16 { a[1] = a[0] + 1; return a }
func run2(x int64) int64 {
	a := [3]int16{int16(x), int16(x >> 8), int16(x >> 16)}
	b := a
	b[0] = 9
	c := edit2(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit3(a [3]uint16) [3]uint16 { a[1] = a[0] + 1; return a }
func run3(x int64) int64 {
	a := [3]uint16{uint16(x), uint16(x >> 8), uint16(x >> 16)}
	b := a
	b[0] = 9
	c := edit3(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit4(a [3]int32) [3]int32 { a[1] = a[0] + 1; return a }
func run4(x int64) int64 {
	a := [3]int32{int32(x), int32(x >> 8), int32(x >> 16)}
	b := a
	b[0] = 9
	c := edit4(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit5(a [3]uint32) [3]uint32 { a[1] = a[0] + 1; return a }
func run5(x int64) int64 {
	a := [3]uint32{uint32(x), uint32(x >> 8), uint32(x >> 16)}
	b := a
	b[0] = 9
	c := edit5(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit6(a [3]int64) [3]int64 { a[1] = a[0] + 1; return a }
func run6(x int64) int64 {
	a := [3]int64{int64(x), int64(x >> 8), int64(x >> 16)}
	b := a
	b[0] = 9
	c := edit6(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func edit7(a [3]uint64) [3]uint64 { a[1] = a[0] + 1; return a }
func run7(x int64) int64 {
	a := [3]uint64{uint64(x), uint64(x >> 8), uint64(x >> 16)}
	b := a
	b[0] = 9
	c := edit7(a)
	if a == b {
		return -1
	}
	return int64(a[0]) ^ (int64(b[0]) << 8) ^ (int64(c[1]) << 16) ^ int64(a[uint8(x)&1])
}
func makeArray(x int64) [3]int64  { return [3]int64{x, x + 1, x + 2} }
func guardArray(x int64) [1]int64 { return [1]int64{1 / x} }
func emptyArray() [0]uint8        { return [0]uint8{} }
func Evaluate(x int64, mode uint32) int64 {
	if mode == 0 {
		return run0(x)
	}
	if mode == 1 {
		return run1(x)
	}
	if mode == 2 {
		return run2(x)
	}
	if mode == 3 {
		return run3(x)
	}
	if mode == 4 {
		return run4(x)
	}
	if mode == 5 {
		return run5(x)
	}
	if mode == 6 {
		return run6(x)
	}
	if mode == 7 {
		return run7(x)
	}
	if mode == 8 {
		a := [3]bool{x&1 == 0, true, false}
		b := a
		b[1] = false
		var n int64
		for _, value := range b {
			if value {
				n++
			}
		}
		if a != b {
			n += 8
		}
		return n
	}
	if mode == 9 {
		var a [4]int64
		a[uint8(2)] = x
		return a[2] + a[0]
	}
	if mode == 10 {
		a := [0]uint8{}
		if a == emptyArray() {
			return int64(len(a)) + int64(cap(a))
		}
		return -1
	}
	if mode == 11 {
		a := makeArray(x)
		var total int64
		for _, value := range a {
			a[2] = 99
			total += value
		}
		return total
	}
	if mode == 12 {
		a := makeArray(x)
		var total int64
		for _, value := range a {
			value += 7
			total += value
		}
		return total ^ a[0]
	}
	if mode == 13 {
		return makeArray(x)[uint64(x)&1]
	}
	if mode == 14 {
		a := [3]int64{x, 1, 2}
		return int64(len(a)) + int64(cap(a))
	}
	if mode == 15 {
		return int64(len(guardArray(x|1))) + int64(cap(guardArray(x|1)))
	}
	if mode == 16 {
		var a [3]int64
		for i := int64(0); i < 3; i++ {
			a[i] = x + i
		}
		return a[0] ^ a[1] ^ a[2]
	}
	if mode == 17 {
		a := makeArray(x)
		b := makeArray(7)
		a = b
		b[0] = x
		return a[0] ^ b[0]
	}
	if mode == 18 {
		a := makeArray(x)
		var total int64
		for _, value := range a {
			if value == x {
				continue
			}
			total += value
		}
		return total
	}
	if mode == 19 {
		var total int64
		for range guardArray(x | 1) {
			total++
		}
		for range emptyArray() {
			total++
		}
		return total
	}
	if mode == 20 {
		switch x & 1 {
		case 0:
			a := makeArray(x)
			return a[1]
		default:
			a := [2]int64{x, 9}
			return a[1]
		}
	}
	a := [1]int64{0}
	i := int64(0)
	for ; i < 4; a[0] = a[0] + 3 {
		i++
		if i == 2 {
			continue
		}
		if i == 4 {
			break
		}
	}
	return a[0]
}
func Fail(mode uint32) int64 {
	a := [2]int64{4, 5}
	upper := uint64(2)
	negative := int64(-1)
	if mode == 0 {
		return a[upper]
	}
	if mode == 1 {
		a[negative] = 7
		return 0
	}
	if mode == 2 {
		return int64(len(guardArray(0)))
	}
	for range guardArray(0) {
	}
	return 0
}
func result() int64 { return Evaluate(7, 11) }
