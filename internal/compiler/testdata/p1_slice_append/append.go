package sliceappend

type Bytes []byte

var appendTrace uint32 = uint32(0)
var appendFailure uint32 = uint32(0)

func WithinCapacity() uint32 {
	values := make([]byte, 2, 4)
	values[0] = byte(1)
	values[1] = byte(2)
	alias := values
	result := append(values, byte(3))
	visible := alias[:3]
	if len(values) != 2 || len(result) != 3 || cap(result) != 4 ||
		result[0] != byte(1) || result[1] != byte(2) || result[2] != byte(3) ||
		visible[2] != byte(3) || appendFailure == uint32(1) {
		return uint32(0)
	}
	result[0] = byte(9)
	if values[0] != byte(9) || alias[0] != byte(9) || appendFailure == uint32(6) {
		return uint32(0)
	}
	return uint32(1)
}

func Growth() uint32 {
	values := make([]byte, 2, 2)
	values[0] = byte(1)
	values[1] = byte(2)
	alias := values
	result := append(values, byte(3), byte(4))
	if len(values) != 2 || len(result) != 4 || cap(result) < 4 ||
		result[0] != byte(1) || result[1] != byte(2) ||
		result[2] != byte(3) || result[3] != byte(4) || appendFailure == uint32(2) {
		return uint32(0)
	}
	result[0] = byte(9)
	if values[0] != byte(1) || alias[0] != byte(1) || appendFailure == uint32(7) {
		return uint32(0)
	}
	return uint32(1)
}

func NilAppend() uint32 {
	var values []byte
	result := append(values, byte(7))
	if values != nil || result == nil || len(values) != 0 ||
		len(result) != 1 || result[0] != byte(7) || appendFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedSlice() uint32 {
	values := make(Bytes, 1, 2)
	values[0] = byte(4)
	result := append(values, byte(5))
	if len(result) != 2 || result[0] != byte(4) || result[1] != byte(5) || appendFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextSlice(marker byte) []byte {
	appendTrace = appendTrace*uint32(10) + uint32(marker)
	value := make([]byte, 1, 3)
	value[0] = marker
	return value
}

func nextByte(marker byte) byte {
	appendTrace = appendTrace*uint32(10) + uint32(marker)
	return marker
}

func EvaluationOrder() uint32 {
	appendTrace = uint32(0)
	result := append(nextSlice(byte(1)), nextByte(byte(2)), nextByte(byte(3)))
	if appendTrace != uint32(123) || len(result) != 3 ||
		result[0] != byte(1) || result[1] != byte(2) || result[2] != byte(3) ||
		appendFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if WithinCapacity() != uint32(1) {
		return int64(1)
	}
	if Growth() != uint32(1) {
		return int64(2)
	}
	if NilAppend() != uint32(1) {
		return int64(3)
	}
	if DefinedSlice() != uint32(1) {
		return int64(4)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(5)
	}
	return int64(20260909)
}
