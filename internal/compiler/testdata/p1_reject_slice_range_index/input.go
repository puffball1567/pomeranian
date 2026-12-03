package rejectslicerangeindex

func Bad(values []byte) {
	for index := range values {
		_ = index
	}
}

func BadTarget(values []byte, output []byte) {
	for _, output[0] = range values {
	}
}
