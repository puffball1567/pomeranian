package targetslicecopy

func Copy(destination, source []byte) uint32 {
	return uint32(copy(destination, source))
}

func CopyString(destination []byte, source string) uint32 {
	return uint32(copy(destination, source))
}
