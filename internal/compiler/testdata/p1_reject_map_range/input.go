package invalidrange

func Mutate(values map[int32]uint32) {
	for key := range values {
		values[key] = uint32(1)
	}
}

func Touch(values map[int32]uint32) {
}

func Call(values map[int32]uint32) {
	for range values {
		Touch(values)
	}
}
