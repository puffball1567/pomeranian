package main

func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return x + 2
	case 1:
		return x + 1
	default:
		return x + 3
	}
}
func result() int64 { return Evaluate(39, 2) }
