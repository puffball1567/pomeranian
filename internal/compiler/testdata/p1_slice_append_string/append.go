package sliceappendstring

type Bytes []byte
type Text string

var stringAppendTrace uint32 = uint32(0)
var stringAppendFailure uint32 = uint32(0)

func WithinCapacity() uint32 {
	destination := make([]byte, 1, 5)
	destination[0] = byte(9)
	result := append(destination, "\x41\xc3\xa9\xff"...)
	if len(destination) != 1 || len(result) != 5 || cap(result) != 5 ||
		result[0] != byte(9) || result[1] != byte(0x41) ||
		result[2] != byte(0xc3) || result[3] != byte(0xa9) ||
		result[4] != byte(0xff) || stringAppendFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func Growth() uint32 {
	destination := make([]byte, 1, 1)
	destination[0] = byte(1)
	alias := destination
	result := append(destination, "23"...)
	if len(result) != 3 || cap(result) < 3 || result[0] != byte(1) ||
		result[1] != byte(0x32) || result[2] != byte(0x33) ||
		stringAppendFailure == uint32(2) {
		return uint32(0)
	}
	result[0] = byte(9)
	if destination[0] != byte(1) || alias[0] != byte(1) || stringAppendFailure == uint32(6) {
		return uint32(0)
	}
	return uint32(1)
}

func NilAndEmpty() uint32 {
	var destination []byte
	empty := append(destination, ""...)
	result := append(destination, "xy"...)
	if empty != nil || destination != nil || len(result) != 2 ||
		result[0] != byte(0x78) || result[1] != byte(0x79) ||
		stringAppendFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedTypes() uint32 {
	destination := make(Bytes, 1, 3)
	destination[0] = byte(4)
	source := Text("56")
	result := append(destination, source...)
	if len(result) != 3 || result[0] != byte(4) ||
		result[1] != byte(0x35) || result[2] != byte(0x36) ||
		stringAppendFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextDestination() []byte {
	stringAppendTrace = stringAppendTrace*uint32(10) + uint32(1)
	return make([]byte, 0, 1)
}

func nextString() string {
	stringAppendTrace = stringAppendTrace*uint32(10) + uint32(2)
	return "z"
}

func EvaluationOrder() uint32 {
	stringAppendTrace = uint32(0)
	result := append(nextDestination(), nextString()...)
	if stringAppendTrace != uint32(12) || len(result) != 1 || result[0] != byte(0x7a) ||
		stringAppendFailure == uint32(5) {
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
	if NilAndEmpty() != uint32(1) {
		return int64(3)
	}
	if DefinedTypes() != uint32(1) {
		return int64(4)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(5)
	}
	return int64(20260911)
}
