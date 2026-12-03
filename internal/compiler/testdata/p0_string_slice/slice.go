package stringslice

type Text string

var sliceTrace uint32 = uint32(0)
var sliceFailure uint32 = uint32(0)

func RawBytes() uint32 {
	source := "\xffA\xc3\xa9Z"
	invalid := source[0:1]
	middle := source[1:4]
	if invalid != "\xff" || middle != "A\xc3\xa9" || sliceFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedString() uint32 {
	source := Text("hello")
	view := source[int32(1):int32(4)]
	if view != "ell" || sliceFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func EmptyRange() uint32 {
	source := "abc"
	view := source[int32(2):int32(2)]
	if view != "" || sliceFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func nextString() string {
	sliceTrace = sliceTrace*uint32(10) + uint32(1)
	return "A\xc3\xa9\xffZ"
}

func nextIndex(marker uint32, value int32) int32 {
	sliceTrace = sliceTrace*uint32(10) + marker
	return value
}

func EvaluationOrder() uint32 {
	sliceTrace = uint32(0)
	view := nextString()[nextIndex(uint32(2), int32(1)):nextIndex(uint32(3), int32(4))]
	if sliceTrace != uint32(123) || view != "\xc3\xa9\xff" || sliceFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func DefaultBounds() uint32 {
	sliceTrace = uint32(0)
	tail := nextString()[nextIndex(uint32(2), int32(1)):]
	if sliceTrace != uint32(12) || tail != "\xc3\xa9\xffZ" {
		return uint32(0)
	}
	sliceTrace = uint32(0)
	prefix := nextString()[:nextIndex(uint32(2), int32(4))]
	if sliceTrace != uint32(12) || prefix != "A\xc3\xa9\xff" {
		return uint32(0)
	}
	sliceTrace = uint32(0)
	full := nextString()[:]
	if sliceTrace != uint32(1) || full != "A\xc3\xa9\xffZ" || sliceFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func InvalidLowHigh(source string, low int32, high int32) string {
	return source[low:high]
}

func InvalidNegative(source string, low int32, high int32) string {
	return source[low:high]
}

func InvalidHighLength(source string, low int32, high int32) string {
	return source[low:high]
}

func Result() int64 {
	if RawBytes() != uint32(1) {
		return int64(1)
	}
	if DefinedString() != uint32(1) {
		return int64(2)
	}
	if EmptyRange() != uint32(1) {
		return int64(3)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(4)
	}
	if DefaultBounds() != uint32(1) {
		return int64(5)
	}
	return int64(20260914)
}
