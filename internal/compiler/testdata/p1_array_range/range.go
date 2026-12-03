package pointerarrayrange

var viewCalls int32 = int32(0)

func nextView(values []byte) *[3]byte {
	viewCalls++
	return (*[3]byte)(values)
}

func PointerLive() uint32 {
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	viewCalls = int32(0)
	var total uint32
	for _, item := range nextView(values) {
		total = total*uint32(10) + uint32(item)
		values[1] = byte(9)
	}
	return total*uint32(100) + uint32(viewCalls)*uint32(10) + uint32(values[1])
}

func ZeroPointer() uint32 {
	var empty []byte
	view := (*[0]byte)(empty)
	var count uint32
	for range view {
		count++
	}
	return count
}

func Result() int64 {
	if PointerLive() != uint32(19319) {
		return int64(1)
	}
	if ZeroPointer() != uint32(0) {
		return int64(2)
	}
	return int64(20260905)
}
