package targetinterproceduralwork

func Leaf() int32 {
	total := int32(0)
	for index := int32(0); index < int32(3); index = index + int32(1) {
		total = total + index
	}
	return total
}

func Middle() int32 {
	return Leaf() + Leaf()
}

func Result() int32 {
	return Middle()
}
