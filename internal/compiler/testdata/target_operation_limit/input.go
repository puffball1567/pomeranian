package targetoperationlimit

func Result() int32 {
	total := int32(0)
	for index := int32(0); index < int32(4); index = index + int32(1) {
		total = total + index
		total = total + int32(1)
	}
	return total
}
