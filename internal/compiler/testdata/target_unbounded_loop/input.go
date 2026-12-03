package targetunboundedloop

func Result(limit int32) int32 {
	total := int32(0)
	for index := int32(0); index < limit; index = index + int32(1) {
		total = total + index
	}
	return total
}
