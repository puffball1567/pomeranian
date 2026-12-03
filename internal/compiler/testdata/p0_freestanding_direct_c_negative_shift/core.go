package freestandingdirectcnegativeshift

func shift(value int32, count int16) int32 {
	return value << count
}

func Result() int32 {
	return shift(1, -1)
}
