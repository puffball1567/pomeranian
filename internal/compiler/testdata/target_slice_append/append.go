package targetsliceappend

func AppendLength(values []byte, item byte) uint32 {
	return uint32(len(append(values, item)))
}
