package main

// Independently handwritten Go: the oracle executes Go's native compound
// operators, not KIR operations or a frontend-generated program. Generics here
// instantiate each concrete width; they are not input to the KIR adapter.
func signed[T ~int8 | ~int16 | ~int32 | ~int64](value int64, op uint32) int64 {
	x, rhs := T(value), T(value>>8)
	switch op {
	case 0:
		x += rhs
	case 1:
		x -= rhs
	case 2:
		x *= rhs
	case 3:
		x /= -1
	case 4:
		x %= -1
	case 5:
		x &= rhs
	case 6:
		x |= rhs
	case 7:
		x ^= rhs
	case 8:
		x &^= rhs
	case 9:
		x <<= uint32(value) & 127
	case 10:
		x >>= uint32(value) & 127
	case 11:
		x++
	case 12:
		x--
	default:
		panic("invalid operation")
	}
	return int64(x)
}
func unsigned[T ~uint8 | ~uint16 | ~uint32 | ~uint64](value int64, op uint32) int64 {
	x, rhs := T(value), T(value>>8)
	switch op {
	case 0:
		x += rhs
	case 1:
		x -= rhs
	case 2:
		x *= rhs
	case 3:
		x /= rhs | 1
	case 4:
		x %= rhs | 1
	case 5:
		x &= rhs
	case 6:
		x |= rhs
	case 7:
		x ^= rhs
	case 8:
		x &^= rhs
	case 9:
		x <<= uint32(value) & 127
	case 10:
		x >>= uint32(value) & 127
	case 11:
		x++
	case 12:
		x--
	default:
		panic("invalid operation")
	}
	return int64(x)
}
func Evaluate(value int64, mode uint32) int64 {
	op := mode % 13
	switch mode / 13 {
	case 0:
		return signed[int8](value, op)
	case 1:
		return signed[int16](value, op)
	case 2:
		return signed[int32](value, op)
	case 3:
		return signed[int64](value, op)
	case 4:
		return unsigned[uint8](value, op)
	case 5:
		return unsigned[uint16](value, op)
	case 6:
		return unsigned[uint32](value, op)
	case 7:
		return unsigned[uint64](value, op)
	default:
		panic("invalid width")
	}
}
func addOne(x int64) int64 { x++; return x }
func result() int64 {
	x := int64(3)
	x += addOne(x)
	{
		x := int64(100)
		x++
		x -= 2
	}
	x += x
	return x
}
