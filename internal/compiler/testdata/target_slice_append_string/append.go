package targetsliceappendstring

func AppendLength(destination []byte, source string) uint32 {
	return uint32(len(append(destination, source...)))
}
