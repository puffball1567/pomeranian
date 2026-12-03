package rejectarrayrangeindex

func Bad(values [2]byte) {
	for index := range values {
		_ = index
	}
}
