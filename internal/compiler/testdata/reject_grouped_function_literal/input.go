package rejectgroupedfunctionliteral

func Bad() int32 {
	call, extra := func(value int32) int32 { return value }, int32(1)
	return call(extra)
}
