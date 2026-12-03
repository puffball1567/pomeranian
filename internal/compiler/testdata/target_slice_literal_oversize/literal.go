package targetsliceliteraloversize

func LiteralLength() uint32 {
	return uint32(len([]byte{byte(1), byte(2), byte(3), byte(4), byte(5), byte(6)}))
}
