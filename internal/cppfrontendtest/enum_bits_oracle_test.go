package cppfrontendtest

import "math/bits"

// The oracle uses Go's width-specific math/bits functions and explicit typed
// reconstruction, independently of the unsigned C++ kernels and enum adapter.
func enumBitOracle[T enumFlagInteger](width int) func(uint64, uint64) []uint64 {
	return func(x, y uint64) []uint64 {
		mask := ^uint64(0)
		if width < 64 {
			mask = (uint64(1) << width) - 1
		}
		v := uint64(T(x)) & mask
		rotate := func(n int64, right bool) uint64 {
			k := int(n % int64(width))
			if right {
				k = -k
			}
			switch width {
			case 8:
				return uint64(bits.RotateLeft8(uint8(v), k))
			case 16:
				return uint64(bits.RotateLeft16(uint16(v), k))
			case 32:
				return uint64(bits.RotateLeft32(uint32(v), k))
			default:
				return bits.RotateLeft64(v, k)
			}
		}
		var reversed, bytes uint64
		switch width {
		case 8:
			reversed = uint64(bits.Reverse8(uint8(v)))
			bytes = v
		case 16:
			reversed = uint64(bits.Reverse16(uint16(v)))
			bytes = uint64(bits.ReverseBytes16(uint16(v)))
		case 32:
			reversed = uint64(bits.Reverse32(uint32(v)))
			bytes = uint64(bits.ReverseBytes32(uint32(v)))
		default:
			reversed = bits.Reverse64(v)
			bytes = bits.ReverseBytes64(v)
		}
		leading := bits.LeadingZeros64(v) - (64 - width)
		trailing := bits.TrailingZeros64(v)
		if trailing > width {
			trailing = width
		}
		length := bits.Len64(v)
		floor := uint64(0)
		if length > 0 {
			floor = uint64(1) << (length - 1)
		}
		ceil, ok := uint64(1), uint64(1)
		if v > 1 {
			shift := bits.Len64(v - 1)
			if shift >= width {
				ceil = 0
				ok = 0
			} else {
				ceil = uint64(1) << shift
			}
		}
		one := uint64(0)
		if bits.OnesCount64(v) == 1 {
			one = 1
		}
		reconstruct := func(value uint64) uint64 { return uint64(T(value)) }
		return []uint64{uint64(bits.OnesCount64(v)), uint64(leading), uint64(trailing), uint64(length), reconstruct(floor), one,
			reconstruct(rotate(int64(y), false)), reconstruct(rotate(int64(y), true)), reconstruct(reversed), reconstruct(bytes), ok, reconstruct(ceil),
			reconstruct(v), reconstruct(v), reconstruct(v),
			reconstruct(rotate(int64(int8(y)), false)), reconstruct(rotate(int64(int16(y)), true)), reconstruct(rotate(int64(int32(y)), false)), reconstruct(rotate(int64(y), true)),
			reconstruct(rotate(int64(uint8(y)), false)), reconstruct(rotate(int64(uint16(y)), true)), reconstruct(rotate(int64(uint32(y)), false)), reconstruct(rotate(int64(y%uint64(width)), true)), uint64(bits.OnesCount64(v))}
	}
}

var enumBitOracles = []func(uint64, uint64) []uint64{
	enumBitOracle[int8](8), enumBitOracle[int16](16), enumBitOracle[int32](32), enumBitOracle[int64](64),
	enumBitOracle[uint8](8), enumBitOracle[uint16](16), enumBitOracle[uint32](32), enumBitOracle[uint64](64),
}
