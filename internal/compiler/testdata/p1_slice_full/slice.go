package slicefull

type Bytes []byte

var sliceTrace uint32 = uint32(0)
var sliceFailure uint32 = uint32(0)

func FullCapacity() uint32 {
	data := make([]byte, 3, 5)
	data[0] = byte(1)
	data[1] = byte(2)
	data[2] = byte(3)
	view := data[1:3:4]
	view[0] = byte(7)
	extended := view[:3]
	extended[2] = byte(8)
	if len(data) != 3 || cap(data) != 5 || len(view) != 2 || cap(view) != 3 ||
		len(extended) != 3 || cap(extended) != 3 || data[1] != byte(7) ||
		extended[0] != byte(7) || extended[1] != byte(3) || extended[2] != byte(8) ||
		sliceFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func LimitedCapacityGrowth() uint32 {
	data := make([]byte, 2, 4)
	data[0] = byte(1)
	data[1] = byte(2)
	view := data[0:2:2]
	result := append(view, byte(3))
	result[0] = byte(9)
	if cap(view) != 2 || len(result) != 3 || result[1] != byte(2) ||
		result[2] != byte(3) || data[0] != byte(1) || sliceFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func NilFullSlice() uint32 {
	var data []byte
	view := data[0:0:0]
	if view != nil || len(view) != 0 || cap(view) != 0 || sliceFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func DefinedSlice() uint32 {
	data := make(Bytes, 2, 4)
	data[0] = byte(4)
	data[1] = byte(5)
	low := int32(1)
	high := int32(2)
	maximum := int32(3)
	view := data[low:high:maximum]
	if len(view) != 1 || cap(view) != 2 || view[0] != byte(5) ||
		sliceFailure == uint32(4) {
		return uint32(0)
	}
	return uint32(1)
}

func nextSlice() []byte {
	sliceTrace = sliceTrace*uint32(10) + uint32(1)
	return make([]byte, 3, 4)
}

func nextIndex(marker uint32) int32 {
	sliceTrace = sliceTrace*uint32(10) + marker
	return int32(marker - uint32(1))
}

func EvaluationOrder() uint32 {
	sliceTrace = uint32(0)
	view := nextSlice()[nextIndex(uint32(2)):nextIndex(uint32(3)):nextIndex(uint32(4))]
	if sliceTrace != uint32(1234) || len(view) != 1 || cap(view) != 2 ||
		sliceFailure == uint32(5) {
		return uint32(0)
	}
	return uint32(1)
}

func DefaultBounds() uint32 {
	data := make([]byte, 3, 4)
	full := data[:2:4]
	sliceTrace = uint32(0)
	tail := nextSlice()[nextIndex(uint32(2)):]
	if len(full) != 2 || cap(full) != 4 || sliceTrace != uint32(12) ||
		len(tail) != 2 || cap(tail) != 3 || sliceFailure == uint32(6) {
		return uint32(0)
	}
	return uint32(1)
}

func InvalidLowHigh(low int32, high int32, maximum int32) uint32 {
	data := make([]byte, 2, 3)
	return uint32(len(data[low:high:maximum]))
}

func InvalidHighMax(low int32, high int32, maximum int32) uint32 {
	data := make([]byte, 2, 3)
	return uint32(len(data[low:high:maximum]))
}

func InvalidMaxCapacity(low int32, high int32, maximum int32) uint32 {
	data := make([]byte, 2, 3)
	return uint32(len(data[low:high:maximum]))
}

func Result() int64 {
	if FullCapacity() != uint32(1) {
		return int64(1)
	}
	if LimitedCapacityGrowth() != uint32(1) {
		return int64(2)
	}
	if NilFullSlice() != uint32(1) {
		return int64(3)
	}
	if DefinedSlice() != uint32(1) {
		return int64(4)
	}
	if EvaluationOrder() != uint32(1) {
		return int64(5)
	}
	if DefaultBounds() != uint32(1) {
		return int64(6)
	}
	return int64(20260912)
}
