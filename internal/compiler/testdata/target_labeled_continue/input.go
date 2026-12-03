package targetlabeledcontinue

func Result() uint32 {
	var total uint32
Outer:
	for outer := int32(0); outer < int32(3); outer = outer + int32(1) {
		for inner := int32(0); inner < int32(3); inner = inner + int32(1) {
			total++
			if inner == int32(1) {
				continue Outer
			}
		}
	}
	return total
}
