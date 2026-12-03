package byteslicestring

type Bytes []byte
type Text string

var conversionTrace uint32 = uint32(0)
var conversionFailure uint32 = uint32(0)

func RawBytesAndCopy() uint32 {
	source := make([]byte, 4)
	source[0] = byte(0x41)
	source[1] = byte(0xc3)
	source[2] = byte(0xa9)
	source[3] = byte(0xff)
	value := string(source)
	source[0] = byte(0x5a)
	if value != "\x41\xc3\xa9\xff" || source[0] != byte(0x5a) || conversionFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func VisibleRange() uint32 {
	source := make([]byte, 5)
	source[0] = byte(9)
	source[1] = byte(1)
	source[2] = byte(2)
	source[3] = byte(3)
	source[4] = byte(8)
	value := string(source[1:4])
	if value != "\x01\x02\x03" || conversionFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func NilAndEmpty() uint32 {
	var nilBytes []byte
	empty := make([]byte, 0)
	if string(nilBytes) != "" || string(empty) != "" || conversionFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedTypes() uint32 {
	source := make(Bytes, 3)
	source[0] = byte(0xe7)
	source[1] = byte(0x95)
	source[2] = byte(0x8c)
	value := Text(source)
	if value != Text("界") || conversionFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextBytes() []byte {
	conversionTrace = conversionTrace*uint32(10) + uint32(1)
	value := make([]byte, 1)
	value[0] = byte(0x78)
	return value
}

func EvaluationOnce() uint32 {
	conversionTrace = uint32(0)
	value := string(nextBytes())
	if conversionTrace != uint32(1) || value != "x" || conversionFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if RawBytesAndCopy() != uint32(1) {
		return int64(1)
	}
	if VisibleRange() != uint32(1) {
		return int64(2)
	}
	if NilAndEmpty() != uint32(1) {
		return int64(3)
	}
	if DefinedTypes() != uint32(1) {
		return int64(4)
	}
	if EvaluationOnce() != uint32(1) {
		return int64(5)
	}
	return int64(20260919)
}
