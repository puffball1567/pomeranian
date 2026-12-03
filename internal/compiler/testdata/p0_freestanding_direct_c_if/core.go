package freestandingdirectcif

type Score int32

func adjust(value Score, increase bool) Score {
	result := value
	if increase {
		result = result + 7
	} else {
		result = result - 3
	}
	return result
}

func clampPositive(value Score) Score {
	result := value
	if result < 0 {
		result = 0
	}
	return result
}

func Result() int32 {
	high := adjust(10, true)
	low := adjust(10, false)
	clipped := clampPositive(-5)
	return int32(high*10 + low + clipped)
}
