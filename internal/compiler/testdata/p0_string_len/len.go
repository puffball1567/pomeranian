package stringlen

type Text string

var lenTrace uint32 = uint32(0)
var lenFailure uint32 = uint32(0)

func ByteLengths() uint32 {
	if uint32(len("")) != uint32(0) || uint32(len("abc")) != uint32(3) ||
		uint32(len("é")) != uint32(2) || uint32(len("界")) != uint32(3) ||
		uint32(len("\xff\xc3")) != uint32(2) || lenFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedString() uint32 {
	value := Text("Aé")
	if uint32(len(value)) != uint32(3) || lenFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func nextString() string {
	lenTrace = lenTrace*uint32(10) + uint32(1)
	return "A\xffé"
}

func EvaluationOnce() uint32 {
	lenTrace = uint32(0)
	length := uint32(len(nextString()))
	if lenTrace != uint32(1) || length != uint32(4) || lenFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if ByteLengths() != uint32(1) {
		return int64(1)
	}
	if DefinedString() != uint32(1) {
		return int64(2)
	}
	if EvaluationOnce() != uint32(1) {
		return int64(3)
	}
	return int64(20260916)
}
