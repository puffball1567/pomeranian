package slicerange

var sliceCalls int32 = int32(0)

func nextSlice() []byte {
	sliceCalls++
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	return values
}

func LiveElements() uint32 {
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	var total uint32
	for _, item := range values {
		total = total*uint32(10) + uint32(item)
		values[1] = byte(9)
	}
	return total
}

func EvaluatedOnce() uint32 {
	sliceCalls = int32(0)
	var total uint32
	for _, item := range nextSlice() {
		total = total*uint32(10) + uint32(item)
	}
	return total*uint32(10) + uint32(sliceCalls)
}

func HeaderSnapshot() uint32 {
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	var total uint32
	for _, item := range values {
		total = total*uint32(10) + uint32(item)
		values = values[:1]
	}
	return total*uint32(10) + uint32(len(values))
}

func ContinueBreak(values []byte) uint32 {
	var total uint32
	for _, item := range values {
		if item == byte(2) {
			continue
		}
		if item == byte(4) {
			break
		}
		total = total*uint32(10) + uint32(item)
	}
	return total
}

func NilRange() uint32 {
	var values []byte
	var count uint32
	for range values {
		count++
	}
	return count
}

func AssignmentForm() uint32 {
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	var item byte
	var total uint32
	for _, item = range values {
		total = total*uint32(10) + uint32(item)
	}
	return total*uint32(10) + uint32(item)
}

func Result() int64 {
	if LiveElements() != uint32(193) {
		return int64(1)
	}
	if EvaluatedOnce() != uint32(1231) {
		return int64(2)
	}
	if HeaderSnapshot() != uint32(1231) {
		return int64(3)
	}
	values := make([]byte, 5)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	values[3] = byte(4)
	values[4] = byte(5)
	if ContinueBreak(values) != uint32(13) {
		return int64(4)
	}
	if NilRange() != uint32(0) {
		return int64(5)
	}
	if AssignmentForm() != uint32(1233) {
		return int64(6)
	}
	return int64(20260906)
}
