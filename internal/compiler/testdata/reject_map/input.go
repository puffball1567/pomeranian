package rejectmap

func Bad(value map[int32]int32) int32 {
	return value[int32(0)]
}
