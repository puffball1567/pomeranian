package main

func result() int64 { return 42 }
func Fail(mode uint32) int64 {
	rows := [2][1]int64{{1}, {2}}
	var zero int64
	if mode == 0 {
		return int64(len(rows[min(1/zero, int64(1))]))
	}
	if mode == 1 {
		return int64(cap(rows[max(1/zero, int64(0))]))
	}
	var sum int64
	for i := range rows[min(1/zero, int64(1))] {
		sum += int64(i)
	}
	return sum
}
