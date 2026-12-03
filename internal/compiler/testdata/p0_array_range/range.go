package arrayrange

type Triple [3]byte

var arrayCalls int32 = int32(0)

func nextArray() [3]byte {
	arrayCalls++
	return [3]byte{1, 2, 3}
}

func ValueSnapshot() uint32 {
	values := [3]byte{1, 2, 3}
	var total uint32
	for _, item := range values {
		total = total*uint32(10) + uint32(item)
		values[1] = byte(9)
	}
	return total*uint32(10) + uint32(values[1])
}

func ArrayEvaluatedOnce() uint32 {
	arrayCalls = int32(0)
	var total uint32
	for _, item := range nextArray() {
		total = total*uint32(10) + uint32(item)
	}
	return total*uint32(10) + uint32(arrayCalls)
}

func ContinueBreak() uint32 {
	values := [5]byte{1, 2, 3, 4, 5}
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

func NoVariables() uint32 {
	var count uint32
	for range [2]byte{7, 8} {
		count++
	}
	return count
}

func ZeroLength() uint32 {
	for range [0]byte{} {
		return uint32(1)
	}
	return uint32(0)
}

func NamedArray() uint32 {
	values := Triple{4, 5, 6}
	var total uint32
	for _, item := range values {
		total = total*uint32(10) + uint32(item)
	}
	return total
}

func StringSnapshot() uint32 {
	values := [2]string{"a", "bb"}
	var total uint32
	for _, item := range values {
		if item == "a" {
			total = total*uint32(10) + uint32(1)
		} else if item == "bb" {
			total = total*uint32(10) + uint32(2)
		}
		values[1] = "changed"
	}
	if values[1] != "changed" {
		return uint32(0)
	}
	return total
}

func AssignmentForm() uint32 {
	values := [3]byte{1, 2, 3}
	var item byte
	var total uint32
	for _, item = range values {
		total = total*uint32(10) + uint32(item)
	}
	return total*uint32(10) + uint32(item)
}

func Result() int64 {
	if ValueSnapshot() != uint32(1239) {
		return int64(1)
	}
	if ArrayEvaluatedOnce() != uint32(1231) {
		return int64(2)
	}
	if ContinueBreak() != uint32(13) {
		return int64(3)
	}
	if NoVariables() != uint32(2) || ZeroLength() != uint32(0) {
		return int64(4)
	}
	if NamedArray() != uint32(456) {
		return int64(5)
	}
	if StringSnapshot() != uint32(12) {
		return int64(6)
	}
	if AssignmentForm() != uint32(1233) {
		return int64(7)
	}
	return int64(20260904)
}
