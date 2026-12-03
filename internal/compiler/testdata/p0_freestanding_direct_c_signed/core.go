package freestandingdirectcsigned

type Signed int32

func add8(left, right int8) int8 {
	return left + right
}

func subtract16(left, right int16) int16 {
	return left - right
}

func multiply32(left, right Signed) Signed {
	return left * right
}

func negate8(value int8) int8 {
	return -value
}

func complement16(value int16) int16 {
	return ^value
}

func fromUnsigned(value uint32) int32 {
	return int32(value)
}

func toUnsigned(value int16) uint16 {
	return uint16(value)
}

func divideSigned(left, right Signed) Signed {
	return left / right
}

func remainderSigned(left, right int16) int16 {
	return left % right
}

func divideMinimum8(left, right int8) int8 {
	return left / right
}

func remainderMinimum8(left, right int8) int8 {
	return left % right
}

func divideUnsigned(left, right uint32) uint32 {
	return left / right
}

func remainderUnsigned(left, right uint64) uint64 {
	return left % right
}

func shiftLeft8(value int8, count uint8) int8 {
	return value << count
}

func shiftRight16(value int16, count int8) int16 {
	return value >> count
}

func shiftLeftWide(value uint32, count uint64) uint32 {
	return value << count
}

func shiftRightWide(value int32, count uint8) int32 {
	return value >> count
}

func shiftNamed(value Signed, count uint16) Signed {
	return value >> count
}

func shiftRightUnsigned(value uint64, count uint8) uint64 {
	return value >> count
}

func Result() int64 {
	return int64(add8(120, 20)) + int64(subtract16(-32760, 20)) +
		int64(multiply32(Signed(1073741824), 4)) + int64(negate8(-128)) +
		int64(complement16(0x00ff)) + int64(fromUnsigned(^uint32(0))) +
		int64(toUnsigned(-2)) + int64(divideSigned(-17, 5)) +
		int64(remainderSigned(-17, 5)) + int64(divideMinimum8(-128, -1)) +
		int64(remainderMinimum8(-128, -1)) + int64(divideUnsigned(100, 7)) +
		int64(remainderUnsigned(100, 9)) + int64(shiftLeft8(65, 1)) +
		int64(shiftRight16(-8, 2)) + int64(shiftLeftWide(1, 40)) +
		int64(shiftRightWide(-1, 40)) + int64(shiftNamed(-8, 1)) +
		int64(shiftRightUnsigned(240, 4))
}
