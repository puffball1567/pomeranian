package targetswitch

func Classify(value int32) int32 {
	switch value {
	case 0:
		return 10
	case 1, 2 + 1:
		return 20
	default:
		return 30
	}
}
