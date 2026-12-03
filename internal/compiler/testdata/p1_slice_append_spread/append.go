package sliceappendspread

type Bytes []byte

var spreadTrace uint32 = uint32(0)

func DistinctWithinCapacity() uint32 {
	destination := make([]byte, 1, 4)
	destination[0] = byte(1)
	source := make([]byte, 2)
	source[0] = byte(2)
	source[1] = byte(3)
	result := append(destination, source...)
	if len(destination) != 1 || len(result) != 3 || result[0] != byte(1) ||
		result[1] != byte(2) || result[2] != byte(3) {
		return uint32(0)
	}
	source[0] = byte(9)
	if result[1] != byte(2) {
		return uint32(0)
	}
	return uint32(1)
}

func DistinctGrowth() uint32 {
	destination := make([]byte, 2, 2)
	destination[0] = byte(1)
	destination[1] = byte(2)
	alias := destination
	source := make([]byte, 2)
	source[0] = byte(3)
	source[1] = byte(4)
	result := append(destination, source...)
	if len(result) != 4 || cap(result) < 4 || result[0] != byte(1) ||
		result[1] != byte(2) || result[2] != byte(3) || result[3] != byte(4) {
		return uint32(0)
	}
	result[0] = byte(9)
	if destination[0] != byte(1) || alias[0] != byte(1) || source[0] != byte(3) {
		return uint32(0)
	}
	return uint32(1)
}

func OverlapBackward() uint32 {
	values := make([]byte, 5, 5)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	values[3] = byte(4)
	values[4] = byte(5)
	result := append(values[0:2], values[1:4]...)
	if len(result) != 5 || result[0] != byte(1) || result[1] != byte(2) ||
		result[2] != byte(2) || result[3] != byte(3) || result[4] != byte(4) {
		return uint32(0)
	}
	return uint32(1)
}

func OverlapForward() uint32 {
	values := make([]byte, 5, 5)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	values[3] = byte(4)
	values[4] = byte(5)
	result := append(values[0:1], values[2:5]...)
	if len(result) != 4 || result[0] != byte(1) || result[1] != byte(3) ||
		result[2] != byte(4) || result[3] != byte(5) {
		return uint32(0)
	}
	return uint32(1)
}

func NilAndEmpty() uint32 {
	var destination []byte
	source := make([]byte, 2)
	source[0] = byte(6)
	source[1] = byte(7)
	result := append(destination, source...)
	var empty []byte
	unchanged := append(result, empty...)
	if destination != nil || len(result) != 2 || result[0] != byte(6) ||
		result[1] != byte(7) || len(unchanged) != 2 {
		return uint32(0)
	}
	unchanged[0] = byte(9)
	if result[0] != byte(9) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedSlices() uint32 {
	destination := make(Bytes, 1, 3)
	destination[0] = byte(4)
	source := make(Bytes, 1)
	source[0] = byte(5)
	result := append(destination, source...)
	if len(result) != 2 || result[0] != byte(4) || result[1] != byte(5) {
		return uint32(0)
	}
	return uint32(1)
}

func nextSlice(marker byte) []byte {
	spreadTrace = spreadTrace*uint32(10) + uint32(marker)
	value := make([]byte, 1, 2)
	value[0] = marker
	return value
}

func EvaluationOrder() uint32 {
	spreadTrace = uint32(0)
	result := append(nextSlice(byte(1)), nextSlice(byte(2))...)
	if spreadTrace != uint32(12) || len(result) != 2 ||
		result[0] != byte(1) || result[1] != byte(2) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if DistinctWithinCapacity() != uint32(1) {
		return int64(1)
	}
	if DistinctGrowth() != uint32(1) {
		return int64(2)
	}
	if OverlapBackward() != uint32(1) {
		return int64(3)
	}
	if OverlapForward() != uint32(1) {
		return int64(4)
	}
	if NilAndEmpty() != uint32(1) {
		return int64(5)
	}
	if DefinedSlices() != uint32(1) {
		return int64(6)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(7)
	}
	return int64(20260910)
}
