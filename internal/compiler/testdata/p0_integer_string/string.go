package integerstring

type Signed int32
type Unsigned uint64
type Text string

const constantASCII Text = Text(65)
const constantInvalid string = string(0x110000)

var conversionTrace uint32 = uint32(0)
var conversionFailure uint32 = uint32(0)

func ASCIIAndZero() uint32 {
	if string(int32(65)) != "A" || string(uint8(0)) != "\x00" ||
		constantASCII != Text("A") || conversionFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func Multibyte() uint32 {
	if string(uint16(233)) != "\xc3\xa9" || string(int32(30028)) != "\xe7\x95\x8c" ||
		string(uint32(0x10ffff)) != "\xf4\x8f\xbf\xbf" || conversionFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func Replacement() uint32 {
	replacement := "\xef\xbf\xbd"
	if string(int32(-1)) != replacement || string(uint32(0xd800)) != replacement ||
		string(uint64(0xffffffffffffffff)) != replacement || constantInvalid != replacement ||
		conversionFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedTypes() uint32 {
	signed := Signed(955)
	unsigned := Unsigned(128514)
	if Text(signed) != Text("\xce\xbb") || Text(unsigned) != Text("\xf0\x9f\x98\x82") ||
		conversionFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextInteger() int32 {
	conversionTrace = conversionTrace*uint32(10) + uint32(1)
	return int32(30028)
}

func EvaluationOnce() uint32 {
	conversionTrace = uint32(0)
	value := string(nextInteger())
	if conversionTrace != uint32(1) || value != "\xe7\x95\x8c" || conversionFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if ASCIIAndZero() != uint32(1) {
		return int64(1)
	}
	if Multibyte() != uint32(1) {
		return int64(2)
	}
	if Replacement() != uint32(1) {
		return int64(3)
	}
	if DefinedTypes() != uint32(1) {
		return int64(4)
	}
	if EvaluationOnce() != uint32(1) {
		return int64(5)
	}
	return int64(20260918)
}
