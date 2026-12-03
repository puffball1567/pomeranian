package main

type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func clamp[T integer](value, low, high T) T { return min(max(value, low), high) }
func copyValue(x int64) int64               { return x }
func pair(x int64) [2]int64                 { return [2]int64{x, x + 1} }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return int64(min(int8(x), int8(x+1), int8(7)))
	case 1:
		return int64(min(int16(x), int16(x+1), int16(7)))
	case 2:
		return int64(min(int32(x), int32(x+1), int32(7)))
	case 3:
		return min(x, x+1, int64(7))
	case 4:
		return int64(min(uint8(x), uint8(x+1), uint8(7)))
	case 5:
		return int64(min(uint16(x), uint16(x+1), uint16(7)))
	case 6:
		return int64(min(uint32(x), uint32(x+1), uint32(7)))
	case 7:
		return int64(min(uint64(x), uint64(x+1), uint64(7)))
	case 8:
		return int64(max(int8(x), int8(x+1), int8(7)))
	case 9:
		return int64(max(int16(x), int16(x+1), int16(7)))
	case 10:
		return int64(max(int32(x), int32(x+1), int32(7)))
	case 11:
		return max(x, x+1, int64(7))
	case 12:
		return int64(max(uint8(x), uint8(x+1), uint8(7)))
	case 13:
		return int64(max(uint16(x), uint16(x+1), uint16(7)))
	case 14:
		return int64(max(uint32(x), uint32(x+1), uint32(7)))
	case 15:
		return int64(max(uint64(x), uint64(x+1), uint64(7)))
	case 16:
		return int64(clamp(int8(x), int8(-7), int8(11)))
	case 17:
		return int64(clamp(int16(x), int16(-7), int16(11)))
	case 18:
		return int64(clamp(int32(x), int32(-7), int32(11)))
	case 19:
		return clamp(x, int64(-7), int64(11))
	case 20:
		return int64(clamp(uint8(x), uint8(3), uint8(11)))
	case 21:
		return int64(clamp(uint16(x), uint16(3), uint16(11)))
	case 22:
		return int64(clamp(uint32(x), uint32(3), uint32(11)))
	case 23:
		return int64(clamp(uint64(x), uint64(3), uint64(11)))
	case 24:
		return min(copyValue(x))
	case 25:
		return max(copyValue(x))
	case 26:
		return min(3, x, 7, -8)
	case 27:
		return max(3, x, 7, -8)
	case 28:
		const folded int64 = min(9, -4, 7)
		return folded + x
	case 29:
		const folded uint8 = max(2, 5, 7)
		return int64(folded) + x
	case 30:
		const folded int64 = min(1<<100, 7)
		return folded + x
	case 31:
		return min(copyValue(x), max(copyValue(x+1), copyValue(x-1)))
	case 32:
		p := struct{ low, high int64 }{-7, 11}
		return max(p.low, min(x, p.high))
	case 33:
		a := pair(x)
		return min(a[0], a[1])
	case 34:
		f := func(a, b int64) int64 { return max(a, b) }
		return f(x, x+1)
	case 35:
		value := x
		for n := int64(0); n < 3; n++ {
			value = min(value+1, int64(10))
		}
		return value
	case 36:
		return int64(min(uint64(x), uint64(18446744073709551615)))
	case 37:
		return max(x, int64(-9223372036854775808))
	case 38:
		return int64(min(uint8(1)<<uint32(x), uint8(7)))
	default:
		return max(x, x)
	}
}
func result() int64   { return clamp[int64](50, 0, 42) }
func zero() int64     { return 0 }
func negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return min(int64(0), 1/zero())
	}
	if mode == 1 {
		return max(int64(99), 1<<negative())
	}
	values := [1]int64{1}
	if mode == 2 {
		return min(int64(0), values[negative()])
	}
	return max(int64(99), values[-negative()])
}
