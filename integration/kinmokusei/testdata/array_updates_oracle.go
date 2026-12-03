package main

// These concrete generic instantiations use Go's native indexed compound
// operators. No source adapter or KIR arithmetic is used by the oracle.
func signedArray[T ~int8 | ~int16 | ~int32 | ~int64](value int64, op uint32) int64 {
	a := [2]T{T(value), T(value ^ 85)}
	i := uint64(value) & 1
	rhs := T(value >> 8)
	switch op {
	case 0:
		a[Index(i)] += rhs
	case 1:
		a[Index(i)] -= rhs
	case 2:
		a[Index(i)] *= rhs
	case 3:
		a[Index(i)] /= -1
	case 4:
		a[Index(i)] %= -1
	case 5:
		a[Index(i)] &= rhs
	case 6:
		a[Index(i)] |= rhs
	case 7:
		a[Index(i)] ^= rhs
	case 8:
		a[Index(i)] &^= rhs
	case 9:
		a[Index(i)] <<= uint32(value) & 127
	case 10:
		a[Index(i)] >>= uint32(value) & 127
	case 11:
		a[Index(i)]++
	case 12:
		a[Index(i)]--
	}
	return int64(a[0]) ^ (int64(a[1]) << 1)
}
func unsignedArray[T ~uint8 | ~uint16 | ~uint32 | ~uint64](value int64, op uint32) int64 {
	a := [2]T{T(value), T(value ^ 85)}
	i := uint64(value) & 1
	rhs := T(value >> 8)
	switch op {
	case 0:
		a[Index(i)] += rhs
	case 1:
		a[Index(i)] -= rhs
	case 2:
		a[Index(i)] *= rhs
	case 3:
		a[Index(i)] /= rhs | 1
	case 4:
		a[Index(i)] %= rhs | 1
	case 5:
		a[Index(i)] &= rhs
	case 6:
		a[Index(i)] |= rhs
	case 7:
		a[Index(i)] ^= rhs
	case 8:
		a[Index(i)] &^= rhs
	case 9:
		a[Index(i)] <<= uint32(value) & 127
	case 10:
		a[Index(i)] >>= uint32(value) & 127
	case 11:
		a[Index(i)]++
	case 12:
		a[Index(i)]--
	}
	return int64(a[0]) ^ (int64(a[1]) << 1)
}
func Index(i uint64) uint64      { return i }
func Guard(x int64) int64        { return 1 / x }
func Change(a [2]int64) [2]int64 { a[0]++; a[1] *= 3; return a }
func Evaluate(value int64, mode uint32) int64 {
	if mode < 104 {
		op := mode % 13
		switch mode / 13 {
		case 0:
			return signedArray[int8](value, op)
		case 1:
			return signedArray[int16](value, op)
		case 2:
			return signedArray[int32](value, op)
		case 3:
			return signedArray[int64](value, op)
		case 4:
			return unsignedArray[uint8](value, op)
		case 5:
			return unsignedArray[uint16](value, op)
		case 6:
			return unsignedArray[uint32](value, op)
		case 7:
			return unsignedArray[uint64](value, op)
		}
	}
	a := [2]int64{value, value ^ 85}
	switch mode {
	case 104:
		i := uint32(0)
		for a[0]++; i < 4; a[1]++ {
			i++
			if i == 2 {
				continue
			}
			if i == 4 {
				break
			}
		}
	case 105:
		b := Change(a)
		return a[0] ^ b[0] ^ b[1]
	case 106:
		a[0] += a[1]
		a[1] ^= a[0]
	case 107:
		a[1-1]++
		a[1] <<= 8
	case 108:
		n := uint64(18446744073709551615)
		a[0] <<= n
		a[1] >>= n
	case 109:
		a[Index(uint64(value)&1)] += Guard(value | 1)
	case 110:
		b := [2]int64{value, 7}
		b[0]++
		return b[0] ^ b[1]
	default:
		for i := uint64(0); i < 2; i++ {
			for j := uint8(0); j < 3; j++ {
				a[i] += int64(j)
				if j == 1 {
					continue
				}
				a[i]--
			}
		}
	}
	return a[0] ^ (a[1] << 1)
}
func Fail(mode uint32) int64 {
	a := [2]int64{7, 9}
	upper := uint64(2)
	negative := int64(-1)
	zero := int64(0)
	switch mode {
	case 0:
		a[upper]++
	case 1:
		a[negative]--
	case 2:
		a[0] /= zero
	case 3:
		a[0] <<= negative
	default:
		a[upper] += Guard(zero)
	}
	return a[0]
}
func result() int64 { return Evaluate(7, 104) }
