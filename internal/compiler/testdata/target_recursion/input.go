package targetrecursion

func Countdown(value int32) int32 {
	if value == int32(0) {
		return int32(0)
	}
	return Countdown(value-int32(1)) + int32(1)
}
