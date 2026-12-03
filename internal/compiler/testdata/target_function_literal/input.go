package targetfunctionliteral

func Result() int32 {
	call := func(value int32) int32 { return value + int32(1) }
	return call(int32(1))
}
