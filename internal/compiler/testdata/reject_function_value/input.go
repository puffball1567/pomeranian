package rejectfunctionvalue

func target(value int32) int32 {
	return value
}

func Bad() int32 {
	call := target
	return call(int32(1))
}
