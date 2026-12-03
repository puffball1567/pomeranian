package runeliteral

type Code int32

const world int32 = '界'
const maximum Code = '\U0010FFFF'

var runeFailure uint32 = uint32(0)

func PlainAndEscaped() uint32 {
	if int32('A') != int32(65) || int32('\n') != int32(10) ||
		int32('\x7f') != int32(127) || int32('\u00e9') != int32(233) ||
		runeFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func UnicodeAndMaximum() uint32 {
	value := '界'
	if value != world {
		return uint32(0)
	}
	if value != int32(30028) {
		return uint32(0)
	}
	if maximum != Code(1114111) || runeFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedAndArithmetic() uint32 {
	var value Code = 'λ'
	if value != Code(955) || Code('A'+1) != Code(66) || runeFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if PlainAndEscaped() != uint32(1) {
		return int64(1)
	}
	if UnicodeAndMaximum() != uint32(1) {
		return int64(2)
	}
	if DefinedAndArithmetic() != uint32(1) {
		return int64(3)
	}
	return int64(20260917)
}
