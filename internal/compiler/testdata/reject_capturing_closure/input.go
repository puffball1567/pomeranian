package rejectcapturingclosure

func Bad() int32 {
	offset := int32(2)
	call := func(value int32) int32 {
		return value + offset
	}
	return call(int32(1))
}
