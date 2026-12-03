package stringindex

type Text string

var indexTrace uint32 = uint32(0)
var indexFailure uint32 = uint32(0)

func RawBytes() uint32 {
	value := "A\xc3\xa9\xff"
	if value[int32(0)] != byte(0x41) || value[int32(1)] != byte(0xc3) ||
		value[int32(2)] != byte(0xa9) || value[int32(3)] != byte(0xff) ||
		indexFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedString() uint32 {
	value := Text("xy")
	if value[int32(1)] != byte(0x79) || indexFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func nextString() string {
	indexTrace = indexTrace*uint32(10) + uint32(1)
	return "A\xc3\xa9"
}

func nextIndex() int32 {
	indexTrace = indexTrace*uint32(10) + uint32(2)
	return int32(2)
}

func EvaluationOrder() uint32 {
	indexTrace = uint32(0)
	value := nextString()[nextIndex()]
	if indexTrace != uint32(12) || value != byte(0xa9) || indexFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func InvalidNegative(value string, index int32) byte {
	return value[index]
}

func InvalidLength(value string, index int32) byte {
	return value[index]
}

func Result() int64 {
	if RawBytes() != uint32(1) {
		return int64(1)
	}
	if DefinedString() != uint32(1) {
		return int64(2)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(3)
	}
	return int64(20260915)
}
