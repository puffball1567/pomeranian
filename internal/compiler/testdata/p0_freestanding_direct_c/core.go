package freestandingdirectc

type Word uint32

func mix8(value uint8) uint8 {
	return ^(value + 1)
}

func mix16(value uint16) uint16 {
	return (+value - 2) | 3
}

func mix32(left Word, right uint32) Word {
	return Word((uint32(left)*3 + right) & 255)
}

func mix64(value uint64) uint64 {
	return (value * 5) ^ 7
}

func negate8(value uint8) uint8 {
	return -value
}

func Result() Word {
	return Word(uint32(mix8(10)) + uint32(mix16(100)) + uint32(mix32(14, 0)) + uint32(mix64(9)) + uint32(negate8(1)))
}
