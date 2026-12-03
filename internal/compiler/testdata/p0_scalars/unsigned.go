package scalars

func maximum16() uint16 { return 65535 }
func maximum32() uint32 { return 4294967295 }
func maximum64() uint64 { return 18446744073709551615 }

func add16(value uint16, delta uint16) uint16 {
	return value + delta
}

func wrap32(value uint32) uint32 {
	return value + uint32(1)
}

func arithmetic64(value uint64, divisor uint64) uint64 {
	return (value*uint64(3) + uint64(7)) / divisor
}

func bitwise64(value uint64, mask uint64) uint64 {
	return (^value & mask) | (value &^ mask)
}

func shifts64(value uint64, amount uint32) uint64 {
	return value << amount >> amount
}

func convertUnsigned(value uint64) uint16 {
	return uint16(value)
}

func updateUnsigned(value uint64) uint64 {
	value += uint64(2)
	value--
	value <<= uint8(1)
	return value
}

func orderedUnsigned(left uint32, right uint32) bool {
	return left < right
}

func UnsignedDivide(divisor uint64) uint64 {
	return uint64(12) / divisor
}

func unsignedMatrix() bool {
	maximums := maximum16() == uint16(65535) && maximum32() == uint32(4294967295) && maximum64() == uint64(18446744073709551615)
	adds := add16(uint16(0), uint16(0)) == uint16(0) && add16(uint16(1), uint16(2)) == uint16(3) && add16(uint16(65535), uint16(1)) == uint16(0) && add16(uint16(65000), uint16(1000)) == uint16(464)
	wraps := wrap32(uint32(0)) == uint32(1) && wrap32(uint32(4294967294)) == uint32(4294967295) && wrap32(uint32(4294967295)) == uint32(0)
	arithmetic := arithmetic64(uint64(0), uint64(1)) == uint64(7) && arithmetic64(uint64(1), uint64(1)) == uint64(10) && arithmetic64(uint64(42), uint64(7)) == uint64(19) && arithmetic64(uint64(9223372036854775808), uint64(3)) == uint64(3074457345618258605) && arithmetic64(uint64(18446744073709551615), uint64(5)) == uint64(0)
	bitwise := bitwise64(uint64(0), uint64(0)) == uint64(0) && bitwise64(uint64(1), uint64(3)) == uint64(2) && bitwise64(uint64(65280), uint64(65535)) == uint64(255) && bitwise64(uint64(18446744073709551615), uint64(12297829382473034410)) == uint64(6148914691236517205)
	shifts := shifts64(uint64(18446744073709551615), uint32(0)) == uint64(18446744073709551615) && shifts64(uint64(18446744073709551615), uint32(1)) == uint64(9223372036854775807) && shifts64(uint64(18446744073709551615), uint32(31)) == uint64(8589934591) && shifts64(uint64(18446744073709551615), uint32(63)) == uint64(1) && shifts64(uint64(18446744073709551615), uint32(64)) == uint64(0) && shifts64(uint64(18446744073709551615), uint32(127)) == uint64(0)
	conversions := convertUnsigned(uint64(0)) == uint16(0) && convertUnsigned(uint64(65535)) == uint16(65535) && convertUnsigned(uint64(65536)) == uint16(0) && convertUnsigned(uint64(18446744073709551615)) == uint16(65535)
	updates := updateUnsigned(uint64(0)) == uint64(2) && updateUnsigned(uint64(1)) == uint64(4) && updateUnsigned(uint64(65535)) == uint64(131072) && updateUnsigned(uint64(65536)) == uint64(131074) && updateUnsigned(uint64(18446744073709551615)) == uint64(0)
	ordering := !orderedUnsigned(uint32(0), uint32(0)) && orderedUnsigned(uint32(0), uint32(1)) && !orderedUnsigned(uint32(1), uint32(0)) && !orderedUnsigned(uint32(4294967295), uint32(4294967295))
	division := UnsignedDivide(uint64(3)) == uint64(4)
	return maximums && adds && wraps && arithmetic && bitwise && shifts && conversions && updates && ordering && division
}
