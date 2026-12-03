package sliceliteral

type Bytes []byte

var literalTrace uint32 = uint32(0)
var literalFailure uint32 = uint32(0)

func PositionalAndIndependent() uint32 {
	left := []byte{byte(1), byte(2), byte(3)}
	right := []byte{byte(1), byte(2), byte(3)}
	left[0] = byte(9)
	if len(left) != 3 || cap(left) != 3 || len(right) != 3 || cap(right) != 3 ||
		left[0] != byte(9) || right[0] != byte(1) || right[1] != byte(2) ||
		right[2] != byte(3) || literalFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func EmptyNonNil() uint32 {
	value := []byte{}
	if value == nil || len(value) != 0 || cap(value) != 0 || literalFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func KeyedAndImplicit() uint32 {
	value := []byte{2: byte(7), byte(9), 0: byte(5)}
	if len(value) != 4 || cap(value) != 4 || value[0] != byte(5) ||
		value[1] != byte(0) || value[2] != byte(7) || value[3] != byte(9) ||
		literalFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedSlice() uint32 {
	value := Bytes{byte(4), byte(5)}
	if len(value) != 2 || cap(value) != 2 || value[0] != byte(4) ||
		value[1] != byte(5) || literalFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextValue(marker uint32) byte {
	literalTrace = literalTrace*uint32(10) + marker
	return byte(marker)
}

func EvaluationOrder() uint32 {
	literalTrace = uint32(0)
	value := []byte{2: nextValue(uint32(1)), nextValue(uint32(2)), 0: nextValue(uint32(3))}
	if literalTrace != uint32(123) || len(value) != 4 || value[0] != byte(3) ||
		value[1] != byte(0) || value[2] != byte(1) || value[3] != byte(2) ||
		literalFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if PositionalAndIndependent() != uint32(1) {
		return int64(1)
	}
	if EmptyNonNil() != uint32(1) {
		return int64(2)
	}
	if KeyedAndImplicit() != uint32(1) {
		return int64(3)
	}
	if DefinedSlice() != uint32(1) {
		return int64(4)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(5)
	}
	return int64(20260913)
}
