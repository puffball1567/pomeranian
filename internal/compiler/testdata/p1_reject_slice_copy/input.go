package rejectcopy

func Bad(destination []byte, source []uint16) uint32 {
	return uint32(copy(destination, source))
}
