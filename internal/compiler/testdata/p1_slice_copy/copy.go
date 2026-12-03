package slicecopy

type Bytes []byte
type Text string

var copyTrace uint32 = uint32(0)

func nextCopySlice(marker byte) []byte {
	copyTrace = copyTrace*uint32(10) + uint32(marker)
	value := make([]byte, 1)
	value[0] = marker
	return value
}

func DistinctBacking() uint32 {
	source := make([]byte, 3)
	source[0] = byte(1)
	source[1] = byte(2)
	source[2] = byte(3)
	destination := make([]byte, 5)
	destination[0] = byte(9)
	destination[1] = byte(9)
	destination[2] = byte(9)
	destination[3] = byte(9)
	destination[4] = byte(9)
	copied := uint32(copy(destination, source))
	return copied*uint32(100000) + uint32(destination[0])*uint32(10000) +
		uint32(destination[1])*uint32(1000) + uint32(destination[2])*uint32(100) +
		uint32(destination[3])*uint32(10) + uint32(destination[4])
}

func BackwardOverlap() uint32 {
	values := make([]byte, 5)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	values[3] = byte(4)
	values[4] = byte(5)
	copied := uint32(copy(values[1:5], values[0:4]))
	return copied*uint32(100000) + uint32(values[0])*uint32(10000) +
		uint32(values[1])*uint32(1000) + uint32(values[2])*uint32(100) +
		uint32(values[3])*uint32(10) + uint32(values[4])
}

func ForwardOverlap() uint32 {
	values := make([]byte, 5)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	values[3] = byte(4)
	values[4] = byte(5)
	copied := uint32(copy(values[0:4], values[1:5]))
	return copied*uint32(100000) + uint32(values[0])*uint32(10000) +
		uint32(values[1])*uint32(1000) + uint32(values[2])*uint32(100) +
		uint32(values[3])*uint32(10) + uint32(values[4])
}

func ShortDestination() uint32 {
	source := make([]byte, 4)
	source[0] = byte(7)
	source[1] = byte(8)
	source[2] = byte(9)
	source[3] = byte(6)
	destination := make([]byte, 2)
	copied := uint32(copy(destination, source))
	return copied*uint32(100) + uint32(destination[0])*uint32(10) + uint32(destination[1])
}

func NilCopies() uint32 {
	var empty []byte
	values := make([]byte, 2)
	values[0] = byte(4)
	values[1] = byte(5)
	toNil := uint32(copy(empty, values))
	fromNil := uint32(copy(values, empty))
	bothNil := uint32(copy(empty, empty))
	return toNil*uint32(10000) + fromNil*uint32(1000) + bothNil*uint32(100) +
		uint32(values[0])*uint32(10) + uint32(values[1])
}

func DefinedAndDiscarded() uint32 {
	source := make(Bytes, 3)
	source[0] = byte(5)
	source[1] = byte(6)
	source[2] = byte(7)
	destination := make(Bytes, 3)
	copy(destination, source)
	copy(destination[0:1], source[2:3])
	return uint32(destination[0])*uint32(100) + uint32(destination[1])*uint32(10) + uint32(destination[2])
}

func EvaluationOrder() uint32 {
	copyTrace = uint32(0)
	copied := uint32(copy(nextCopySlice(byte(1)), nextCopySlice(byte(2))))
	return copyTrace*uint32(10) + copied
}

func StringSource() uint32 {
	source := Text("\x41\xc3\xa9\xff")
	destination := make([]byte, 6)
	destination[0] = byte(9)
	destination[1] = byte(9)
	destination[2] = byte(9)
	destination[3] = byte(9)
	destination[4] = byte(9)
	destination[5] = byte(9)
	copied := uint32(copy(destination, source))
	if copied != uint32(4) || destination[0] != byte(0x41) ||
		destination[1] != byte(0xc3) || destination[2] != byte(0xa9) ||
		destination[3] != byte(0xff) || destination[4] != byte(9) ||
		destination[5] != byte(9) {
		return uint32(0)
	}
	short := make([]byte, 2)
	if copy(short, source) != 2 || short[0] != byte(0x41) || short[1] != byte(0xc3) {
		return uint32(0)
	}
	var empty []byte
	if copy(empty, source) != 0 {
		return uint32(0)
	}
	return uint32(1)
}

func nextCopyString() string {
	copyTrace = copyTrace*uint32(10) + uint32(2)
	return "z"
}

func StringEvaluationOrder() uint32 {
	copyTrace = uint32(0)
	copied := uint32(copy(nextCopySlice(byte(1)), nextCopyString()))
	return copyTrace*uint32(10) + copied
}

func Result() int64 {
	if DistinctBacking() != uint32(312399) {
		return int64(1)
	}
	if BackwardOverlap() != uint32(411234) {
		return int64(2)
	}
	if ForwardOverlap() != uint32(423455) {
		return int64(3)
	}
	if ShortDestination() != uint32(278) {
		return int64(4)
	}
	if NilCopies() != uint32(45) {
		return int64(5)
	}
	if DefinedAndDiscarded() != uint32(767) {
		return int64(6)
	}
	if EvaluationOrder() != uint32(121) {
		return int64(7)
	}
	if StringSource() != uint32(1) {
		return int64(8)
	}
	if StringEvaluationOrder() != uint32(121) {
		return int64(9)
	}
	return int64(20260908)
}
