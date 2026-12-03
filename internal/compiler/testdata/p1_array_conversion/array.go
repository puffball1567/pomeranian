package arrayconversion

type Bytes []byte
type Pair [2]byte

func CopyTwo(values []byte) [2]byte {
	return [2]byte(values)
}

func CopyNamed(values Bytes) Pair {
	return Pair(values)
}

func ViewTwo(values []byte) *[2]byte {
	return (*[2]byte)(values)
}

func ViewNamed(values Bytes) *Pair {
	return (*Pair)(values)
}

func Zero(values []byte) [0]byte {
	return [0]byte(values)
}

func ZeroView(values []byte) *[0]byte {
	return (*[0]byte)(values)
}

func ShortCopy(values []byte) [3]byte {
	return [3]byte(values)
}

func ShortView(values []byte) *[3]byte {
	return (*[3]byte)(values)
}

func Result() int64 {
	values := make([]byte, 3)
	values[0] = byte(1)
	values[1] = byte(2)
	values[2] = byte(3)
	copied := CopyTwo(values)
	copied[0] = byte(9)
	if values[0] != byte(1) || copied[0] != byte(9) || copied[1] != byte(2) {
		return int64(1)
	}
	viewed := ViewTwo(values)
	viewed[0] = byte(7)
	if values[0] != byte(7) || viewed[1] != byte(2) || copied[0] != byte(9) {
		return int64(2)
	}

	named := make(Bytes, 2)
	named[0] = byte(4)
	named[1] = byte(5)
	namedCopy := CopyNamed(named)
	namedCopy[1] = byte(8)
	if named[1] != byte(5) || namedCopy[0] != byte(4) || namedCopy[1] != byte(8) {
		return int64(3)
	}
	namedView := ViewNamed(named)
	namedView[0] = byte(6)
	if named[0] != byte(6) || namedView[1] != byte(5) || namedCopy[0] != byte(4) {
		return int64(4)
	}

	var empty []byte
	_ = Zero(empty)
	if ZeroView(empty) != nil {
		return int64(5)
	}
	nonNilEmpty := make([]byte, 0)
	if ZeroView(nonNilEmpty) == nil {
		return int64(6)
	}
	return int64(20260903)
}
