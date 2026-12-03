package rejectpointer

func Bad(value *int32) int32 {
	return *value
}
