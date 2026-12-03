package targetwrappingloop

func Result() uint8 {
	result := uint8(0)
	for index := uint8(0); index <= uint8(255); index = index + uint8(1) {
		result = result + index
	}
	return result
}
