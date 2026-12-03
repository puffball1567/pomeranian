package targetnestedwork

func Result() int32 {
	total := int32(0)
	for outer := int32(0); outer < int32(2); outer = outer + int32(1) {
		for inner := int32(0); inner < int32(3); inner = inner + int32(1) {
			total = total + outer + inner
		}
	}
	return total
}
