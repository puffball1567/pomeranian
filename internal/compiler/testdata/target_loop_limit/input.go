package targetlooplimit

func Result() int32 {
	total := int32(0)
	for index := int32(0); index < int32(11); index = index + int32(1) {
		total = total + index
	}
	return total
}
