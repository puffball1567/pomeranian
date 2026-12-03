package rejectlabeledblock

func Invalid() uint32 {
	var value uint32
Block:
	{
		value++
		if value == uint32(0) {
			goto Block
		}
	}
	return value
}
