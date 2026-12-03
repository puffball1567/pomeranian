package cppupdates

// Handwritten Go oracle. Each width executes its own native Go updates; the
// translator and expected results do not select behavior from fixture names.
type Small int8

func UpdateI8(value uint64, operation uint32) uint64 {
	x := Small(value)
	rhs := Small(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= -1
	} else if operation == 4 {
		x %= -1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateI16(value uint64, operation uint32) uint64 {
	x := int16(value)
	rhs := int16(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= -1
	} else if operation == 4 {
		x %= -1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateI32(value uint64, operation uint32) uint64 {
	x := int32(value)
	rhs := int32(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= -1
	} else if operation == 4 {
		x %= -1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateI64(value uint64, operation uint32) uint64 {
	x := int64(value)
	rhs := int64(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= -1
	} else if operation == 4 {
		x %= -1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateU8(value uint64, operation uint32) uint64 {
	x := uint8(value)
	rhs := uint8(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= rhs | 1
	} else if operation == 4 {
		x %= rhs | 1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateU16(value uint64, operation uint32) uint64 {
	x := uint16(value)
	rhs := uint16(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= rhs | 1
	} else if operation == 4 {
		x %= rhs | 1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateU32(value uint64, operation uint32) uint64 {
	x := uint32(value)
	rhs := uint32(value >> 8)
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= rhs | 1
	} else if operation == 4 {
		x %= rhs | 1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return uint64(x)
}

func UpdateU64(value uint64, operation uint32) uint64 {
	x := value
	rhs := value >> 8
	if operation == 0 {
		x += rhs
	} else if operation == 1 {
		x -= rhs
	} else if operation == 2 {
		x *= rhs
	} else if operation == 3 {
		x /= rhs | 1
	} else if operation == 4 {
		x %= rhs | 1
	} else if operation == 5 {
		x &= rhs
	} else if operation == 6 {
		x |= rhs
	} else if operation == 7 {
		x ^= rhs
	} else if operation == 8 {
		x &^= rhs
	} else if operation == 9 {
		x <<= uint32(value >> 56)
	} else if operation == 10 {
		x >>= uint32(value >> 56)
	} else if operation == 11 {
		x++
	} else {
		x--
	}
	return x
}

func Evaluate(value uint64, path uint32) uint64 {
	operation := path % 13
	kind := path / 13
	if kind == 0 {
		return UpdateI8(value, operation)
	} else if kind == 1 {
		return UpdateI16(value, operation)
	} else if kind == 2 {
		return UpdateI32(value, operation)
	} else if kind == 3 {
		return UpdateI64(value, operation)
	} else if kind == 4 {
		return UpdateU8(value, operation)
	} else if kind == 5 {
		return UpdateU16(value, operation)
	} else if kind == 6 {
		return UpdateU32(value, operation)
	} else {
		return UpdateU64(value, operation)
	}
}

func Result() uint64 { return Evaluate(255, 11) }

// Failure-path probes are invoked separately, never folded into success data.
func FailDiv(value, divisor int32) int32 { value /= divisor; return value }
func FailRem(value, divisor int32) int32 { value %= divisor; return value }
func FailLeft(value, count int32) int32  { value <<= count; return value }
func FailRight(value, count int32) int32 { value >>= count; return value }
