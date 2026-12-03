package rejectfreestandingdirectcifinit

func choose(flag bool) int32 {
	result := int32(0)
	if value := int32(1); flag {
		result = value
	}
	return result
}

func Result() int32 {
	return choose(true)
}
