package abifixture

var recorded uint32 = uint32(0)

func Mix(left int32, right uint16, scale float64) float64 {
	return float64(left+int32(right)) * scale
}

func Flip(value bool) bool {
	return !value
}

func Record(value uint32) {
	recorded = value
}

func Read() uint32 {
	return recorded
}

func FoldWidths(
	signed8 int8,
	signed16 int16,
	signed32 int32,
	signed64 int64,
	unsigned8 uint8,
	unsigned16 uint16,
	unsigned32 uint32,
	unsigned64 uint64,
	floatValue32 float32,
	floatValue64 float64,
) int64 {
	return int64(signed8) + int64(signed16) + int64(signed32) + signed64 +
		int64(unsigned8) + int64(unsigned16) + int64(unsigned32) + int64(unsigned64) +
		int64(floatValue32) + int64(floatValue64)
}

func Result() int64 {
	flipScore := int64(0)
	if Flip(false) {
		flipScore = flipScore + int64(1)
	}
	if !Flip(true) {
		flipScore = flipScore + int64(2)
	}
	Record(uint32(42))
	return int64(Mix(int32(-3), uint16(7), float64(2.5))) +
		FoldWidths(int8(1), int16(2), int32(3), int64(4), uint8(5), uint16(6), uint32(7), uint64(8), float32(9), float64(10)) +
		int64(Read()) + flipScore
}
