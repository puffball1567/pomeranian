package main

func left(value int64) int64         { return value + 1 }
func right(value int64) int64        { return value - 2 }
func id[T any](value T) T            { return value }
func clamp(value, limit int64) int64 { return min(max(value, int64(0)), limit) }
func double(value int64) int64       { return value * 2 }
func mapped[T any](values [2]T, transform func(T) T) [2]T {
	return [2]T{transform(values[0]), transform(values[1])}
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return left(x)
	case 1:
		return right(x)
	case 2:
		return left(x) + right(x)
	case 3:
		return clamp(x, 21)
	case 4:
		a := mapped([2]int64{x, x + 1}, double)
		return a[0] + a[1]
	case 5:
		f := left
		return f(x)
	case 6:
		return int64(id(int8(x)))
	case 7:
		return int64(id(int16(x)))
	case 8:
		return int64(id(int32(x)))
	case 9:
		return id(x)
	case 10:
		return int64(id(uint8(x)))
	case 11:
		return int64(id(uint16(x)))
	case 12:
		return int64(id(uint32(x)))
	case 13:
		return int64(id(uint64(x)))
	case 14:
		if id(x == 0) {
			return 1
		}
		return 0
	default:
		return clamp(x, 7)
	}
}
func result() int64   { return clamp(50, 21) * 2 }
func zero() int64     { return 0 }
func negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return 1 / zero()
	}
	if mode == 1 {
		return int64(1) << negative()
	}
	a := [2]int64{1, 2}
	if mode == 2 {
		return a[negative()]
	}
	return a[-negative()+1]
}
