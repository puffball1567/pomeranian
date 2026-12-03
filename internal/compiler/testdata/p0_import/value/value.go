package value

type Pair struct {
	Left  int32
	Right int32
}

const Base int32 = 11

var Offset int32 = 1

func init() {
	Offset = Offset + int32(2)
}

func (p Pair) Sum() int32 {
	return p.Left + p.Right
}

func Double(value int32) int32 {
	return value*int32(2) + Offset
}
