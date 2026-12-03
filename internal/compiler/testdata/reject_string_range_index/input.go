package rejectstringrangeindex

func Bad(value string) {
	for index := range value {
		_ = index
	}
}
