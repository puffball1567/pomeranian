package cppassignment

// This handwritten source is executed by Go as the independent runtime oracle.
func Evaluate(x uint64, path uint32) uint64 {
	if path == 0 {
		a, b, c := x, x+1, x+2
		a, b, c = c, a, b
		return a ^ (b << 7) ^ (c >> 3)
	} else if path == 1 {
		a, b := x, x+1
		a, b = b, a
		a, a = a+2, b+3
		return a ^ b
	} else if path == 2 {
		a := x
		a, b := a+1, a
		return a ^ (b << 1)
	} else if path == 3 {
		a := x
		if a, b := a+2, a+3; a > b {
			return a ^ b
		} else {
			a, b = b, a
			if b == 0 {
				return a
			}
		}
		return a
	} else if path == 4 {
		a, b := x, x+1
		if a, b = b, a; a > b {
			return a
		}
		return b
	} else if path == 5 {
		a, _, b := x, Probe(x), x+1
		_, a, b, _ = Probe(a), b, a, Probe(b)
		_ = Probe(a)
		return a ^ (b << 2)
	} else if path == 6 {
		a, b := x == 0, x > 127
		a, b = b, a
		_, a = b, !a
		if a {
			return 11
		}
		if b {
			return 19
		}
		return 23
	} else if path == 7 {
		a, b := int8(x), int8(x>>8)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 8)
	} else if path == 8 {
		a, b := uint8(x), uint8(x>>8)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 8)
	} else if path == 9 {
		a, b := int16(x), int16(x>>16)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 16)
	} else if path == 10 {
		a, b := uint16(x), uint16(x>>16)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 16)
	} else if path == 11 {
		a, b := int32(x), int32(x>>32)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 32)
	} else if path == 12 {
		a, b := uint32(x), uint32(x>>32)
		a, b = b, a
		return uint64(a) ^ (uint64(b) << 32)
	} else if path == 13 {
		a, b := int64(x), int64(^x)
		a, b = b, a
		return uint64(a) ^ (uint64(b) >> 1)
	} else if path == 14 {
		a := x
		{
			a, b := a+1, a
			a, b = b, a
			if a == 0 {
				return b
			}
		}
		a, b := a+2, a+3
		return a ^ b
	}
	// Literal RHSs need the checked destination type, not an untyped temp.
	a, b := x, uint64(1)
	a, b = 0, a
	return a ^ b
}

func Probe(x uint64) uint64 { return x + 1 }

func FailDiscard(x int32, y int32) int32         { _ = x / y; return x }
func FailParallelDiscard(x int32, y int32) int32 { x, _ = x+1, x/y; return x }
func FailDiscardShift(x int32, y int32) int32    { _, x = x<<y, x+1; return x }

func Result() uint64 { return Evaluate(19, 0) }
