package targetslicerange

func Sum(values []byte) uint32 {
	var total uint32
	for _, item := range values {
		total = total + uint32(item)
	}
	return total
}
