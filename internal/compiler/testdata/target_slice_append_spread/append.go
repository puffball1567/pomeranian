package targetsliceappendspread

func AppendLength(destination, source []byte) uint32 {
	return uint32(len(append(destination, source...)))
}
