package exportinvalid

type Box struct {
	Value int32
}

func Leak(value *Box) *Box {
	return value
}

func Scalar(value int32) int32 {
	return value
}
