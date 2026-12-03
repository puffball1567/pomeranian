package rejectmapkey

func Bad(values map[float64]uint32) uint32 {
	return values[float64(1)]
}
