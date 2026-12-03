package bytesfixture

func Fill(data []byte, value byte) {
	for index := int32(0); index < int32(len(data)); index = index + int32(1) {
		data[index] = value
	}
}

func Sum(data []byte) uint32 {
	total := uint32(0)
	for index := int32(0); index < int32(len(data)); index = index + int32(1) {
		total = total + uint32(data[index])
	}
	return total
}

func Clone(data []byte) []byte {
	result := make([]byte, len(data))
	for index := int32(0); index < int32(len(data)); index = index + int32(1) {
		result[index] = data[index]
	}
	return result
}

func FirstCopy(data []byte) byte {
	return data[0]
}

func Consume(data []byte) uint32 {
	return Sum(data)
}

func NilSwitch() uint32 {
	var data []byte
	switch data {
	case nil:
		return uint32(1)
	default:
		return uint32(0)
	}
}

func ClearChecksum() uint32 {
	data := make([]byte, 3, 5)
	data[0] = byte(4)
	data[1] = byte(5)
	data[2] = byte(6)
	alias := data
	clear(alias)
	if len(data) != 3 || cap(data) != 5 || data[0] != byte(0) || data[1] != byte(0) || data[2] != byte(0) {
		return uint32(0)
	}
	var empty []byte
	clear(empty)
	if empty != nil || len(empty) != 0 || cap(empty) != 0 {
		return uint32(0)
	}
	return uint32(1)
}

func Result() uint32 {
	var empty []byte
	if empty != nil {
		return uint32(0)
	}
	data := make([]byte, 3, 5)
	Fill(data, byte(4))
	alias := data
	alias[1] = byte(6)
	cloned := Clone(data)
	cloned[0] = byte(9)
	view := data[1:3]
	view[0] = byte(7)
	if len(data) != 3 || cap(data) != 5 || len(view) != 2 || cap(view) != 4 {
		return uint32(0)
	}
	transferred := Clone(view)
	return Sum(data) + Sum(cloned) + uint32(FirstCopy(view)) + Consume(transferred) + NilSwitch() + ClearChecksum()
}
