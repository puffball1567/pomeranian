package iotaconst

type State uint16

const (
	Zero uint32 = iota
	One
	Two
)

const (
	Skipped uint32 = iota
	_              = iota
	Shifted        = uint32(1) << iota
)

const (
	First, FirstCopy uint16 = iota, iota
	Second, SecondCopy
)

const (
	Pending State = State(iota + 10)
	Running
	Done
)

const Reset uint32 = iota

var iotaFailure uint32 = uint32(0)

func SequentialAndReset() uint32 {
	if Zero != uint32(0) || One != uint32(1) || Two != uint32(2) ||
		Skipped != uint32(0) || Shifted != uint32(4) || Reset != uint32(0) ||
		iotaFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func RepeatedAndDefined() uint32 {
	if First != uint16(0) || FirstCopy != uint16(0) ||
		Second != uint16(1) || SecondCopy != uint16(1) ||
		Pending != State(10) || Running != State(11) || Done != State(12) ||
		iotaFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if SequentialAndReset() != uint32(1) {
		return int64(1)
	}
	if RepeatedAndDefined() != uint32(1) {
		return int64(2)
	}
	return int64(20260921)
}
