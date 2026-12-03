package targetminmax

func Result(left int32, middle int32, right int32) int32 {
	return min(left, middle, right) + max(left, middle, right)
}

func FloatResult(left float64, middle float64, right float64) float64 {
	return min(left, middle, right)
}
