package freestandingdirectcdivzero

func divide(left, right int32) int32 {
	return left / right
}

func Result() int32 {
	return divide(7, 0)
}
