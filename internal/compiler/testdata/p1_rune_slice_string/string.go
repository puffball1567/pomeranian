package runeslicestring

type Runes []rune
type Text string

var conversionTrace uint32 = uint32(0)
var conversionFailure uint32 = uint32(0)

func ValidAndReplacement() uint32 {
	values := make([]rune, 6)
	values[0] = rune('A')
	values[1] = rune(0)
	values[2] = rune('é')
	values[3] = rune('界')
	values[4] = rune(-1)
	values[5] = rune(0xd800)
	text := string(values)
	if text != "A\x00é界��" || conversionFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func VisibleRangeAndCopy() uint32 {
	values := make([]rune, 4)
	values[0] = rune('x')
	values[1] = rune('λ')
	values[2] = rune('😂')
	values[3] = rune('y')
	text := string(values[1:3])
	values[1] = rune('z')
	if text != "λ😂" || values[1] != rune('z') || conversionFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func NilAndEmpty() uint32 {
	var nilRunes []rune
	empty := make([]rune, 0)
	if string(nilRunes) != "" || string(empty) != "" || conversionFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedTypes() uint32 {
	values := make(Runes, 2)
	values[0] = rune('G')
	values[1] = rune('o')
	if Text(values) != Text("Go") || conversionFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextRunes() []rune {
	conversionTrace = conversionTrace*uint32(10) + uint32(1)
	values := make([]rune, 1)
	values[0] = rune('界')
	return values
}

func EvaluationOnce() uint32 {
	conversionTrace = uint32(0)
	text := string(nextRunes())
	if conversionTrace != uint32(1) || text != "界" || conversionFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if ValidAndReplacement() != uint32(1) {
		return int64(1)
	}
	if VisibleRangeAndCopy() != uint32(1) {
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
	return int64(20260920)
}
