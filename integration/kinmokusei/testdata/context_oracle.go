package main

// Handwritten Go oracle. Each concrete generic instantiation lets Go itself
// determine the type of nonconstant shifts; no KIR expression is interpreted.
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func receive[T integer](x T) T { return x }
func evaluateWidth[T integer](value int64, op uint32) T {
	n := uint32(value)
	switch op {
	case 0:
		var x T = 1 << n
		return x
	case 1:
		var x T = 0
		x = (1 << n) + 1
		return x
	case 2:
		var x T = 3
		x ^= 1 << n
		return x
	case 3:
		return T(1 << n)
	case 4:
		return receive[T](1 << n)
	case 5:
		var x T = 5
		return x + (1 << n)
	case 6:
		var x T = 5
		return (1 << n) + x
	case 7:
		return T(^(1 << n))
	case 8:
		if (1 << n) == T(0) {
			return 1
		}
		return 0
	case 9:
		var x T = 1
		x <<= uint64(n) + 256
		return x
	case 10:
		return (1 << n) >> (n & 7)
	default:
		panic("invalid context")
	}
}
func Evaluate(value int64, mode uint32) int64 {
	op := mode % 11
	switch mode / 11 {
	case 0:
		return int64(evaluateWidth[int8](value, op))
	case 1:
		return int64(evaluateWidth[int16](value, op))
	case 2:
		return int64(evaluateWidth[int32](value, op))
	case 3:
		return evaluateWidth[int64](value, op)
	case 4:
		return int64(evaluateWidth[uint8](value, op))
	case 5:
		return int64(evaluateWidth[uint16](value, op))
	case 6:
		return int64(evaluateWidth[uint32](value, op))
	case 7:
		return int64(evaluateWidth[uint64](value, op))
	default:
		panic("invalid width")
	}
}
func result() int64 { return Evaluate(7, 0) }
